package worker

import (
    "bytes"
    "errors"
    "fmt"
    "io"
    "os"
    "os/exec"
    "path/filepath"
    "distributed-build-system-project/src/internal/task"
	"distributed-build-system-project/src/internal/shared"
)

type TaskRequest struct {
    ID          string
    JobID       string
    Spec        shared.TaskSpec
}

type TaskExecutor struct {
	WorkDirectory string
}

func (e *TaskExecutor) Execute(taskRequest TaskRequest) (result TaskResult, err error){

	command := taskRequest.Spec.Command
	args := taskRequest.Spec.Args
	taskID := taskRequest.Spec.ID

	// temp working dir
	taskDir := filepath.Join(".dsbuild", e.WorkDirectory, "tmp", taskID)

	mkErr := os.MkdirAll(taskDir, 0o755)	
	if mkErr != nil {
		return result, fmt.Errorf("create working directory %q: %w", taskDir, mkErr)
	}

	// always clean up, regardless of success or failure
	defer func() {
		rmErr := os.RemoveAll(taskDir)
		if rmErr != nil {
			err = errors.Join(err, fmt.Errorf("cleanup working directory %q: %w", taskDir, rmErr))
		}
	}()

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

	outName := taskRequest.Spec.Outputs[0]

	src := filepath.Join(taskDir, outName)
	dst := filepath.Join(".dsbuild/artifacts", taskID, outName)



	if copyErr := copyFile(src, dst); copyErr != nil {
		return result, fmt.Errorf("collect output %q: %w", outName, copyErr)
	}

	result.OutputFile = dst

	return result, nil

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