package worker

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"distributed-build-system-project/src/internal/shared"
	"distributed-build-system-project/src/internal/task"
)

const (
	cachedDir    = ".dsbuild/cached"
	artifactsDir = ".dsbuild/artifacts"
)

type TaskRequest struct {
	ID    string
	JobID string
	Spec  shared.TaskSpec
}

type TaskExecutor struct {
	WorkDirectory string
}

// Execute coordinates the whole workflow:
// create sandbox -> stage inputs -> run command -> collect outputs -> cleanup.
func (e *TaskExecutor) Execute(taskRequest TaskRequest) (result task.TaskResult, err error) {
	spec := taskRequest.Spec

	// create the sandbox
	taskDir, err := e.CreateTaskDir(spec.ID)
	if err != nil {
		return result, err
	}

	// always clean up, regardless of success or failure
	defer func() {
		rmErr := os.RemoveAll(taskDir)
		if rmErr != nil {
			err = errors.Join(err, fmt.Errorf("cleanup working directory %q: %w", taskDir, rmErr))
		}
	}()

	// stage inputs
	if err = e.StageInputs(spec, taskDir); err != nil {
		return result, err
	}

	// run the command
	result, err = e.RunCommand(spec, taskDir)
	if err != nil {
		return result, err
	}
	if result.ExitCode != 0 {
		// task failure, not an executor error: nothing to collect
		return result, nil
	}

	// collect outputs
	outputs, err := e.CollectOutputs(spec, taskDir)
	if err != nil {
		return result, err
	}
	if len(outputs) > 0 {
		result.OutputFile = outputs[0]
	}

	return result, nil
}

// CreateTaskDir creates a dedicated working directory for the task.
func (e *TaskExecutor) CreateTaskDir(taskID string) (string, error) {
	taskDir := filepath.Join(".dsbuild", e.WorkDirectory, "tmp", taskID)

	if err := os.MkdirAll(taskDir, 0o755); err != nil {
		return "", fmt.Errorf("create working directory %q: %w", taskDir, err)
	}

	return taskDir, nil
}

// StageInputs copies the task's input files into the sandbox.
// For now they are read from the local .dsbuild/cached directory
// (stand-in for the remote cache).
func (e *TaskExecutor) StageInputs(spec shared.TaskSpec, taskDir string) error {
	for _, inName := range spec.Inputs {
		src := filepath.Join(cachedDir, inName)
		dst := filepath.Join(taskDir, inName)

		if err := copyFile(src, dst); err != nil {
			return fmt.Errorf("stage input %q: %w", inName, err)
		}
	}
	return nil
}

// RunCommand executes the command inside the sandbox and captures
// stdout, stderr and the exit code.
func (e *TaskExecutor) RunCommand(spec shared.TaskSpec, taskDir string) (result task.TaskResult, err error) {
	command := spec.Command
	args := spec.Args

	// execute using os/exec
	cmd := exec.Command(command, args...)

	// set the generated directory as the command's working directory
	cmd.Dir = taskDir

	// capture stdout and stderr
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	runErr := cmd.Run()

	result.Stdout = stdout.String()
	result.Stderr = stderr.String()

	result.ExitCode = 0
	if runErr != nil {
		var exitErr *exec.ExitError
		if errors.As(runErr, &exitErr) {
			// The command ran but exited non-zero: a task failure, not an executor error.
			result.ExitCode = exitErr.ExitCode()
			return result, nil
		}
		// The command couldn't start (not found, permission denied, ...)
		return result, fmt.Errorf("run command %q: %w", command, runErr)
	}

	return result, nil
}

// CollectOutputs copies the declared outputs out of the sandbox into the
// artifacts directory and returns their destination paths.
func (e *TaskExecutor) CollectOutputs(spec shared.TaskSpec, taskDir string) ([]string, error) {
	var collected []string

	for _, outName := range spec.Outputs {
		src := filepath.Join(taskDir, outName)
		dst := filepath.Join(artifactsDir, spec.ID, outName)

		if err := copyFile(src, dst); err != nil {
			return collected, fmt.Errorf("collect output %q: %w", outName, err)
		}
		collected = append(collected, dst)
	}

	return collected, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	info, err := in.Stat()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}

	out, err := os.Create(dst)
	if err != nil {
		return err
	}

	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}

	return os.Chmod(dst, info.Mode())
}