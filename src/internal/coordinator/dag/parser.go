package dag

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"distributed-build-system-project/src/internal/shared"
	"distributed-build-system-project/src/internal/task"
)

type Parser struct{}

type configFile struct {
	Tasks []configTask `json:"tasks"`
}

type configTask struct {
	Name    string   `json:"name"`
	Command string   `json:"command"`
	Args    []string `json:"args"`
	Inputs  []string `json:"inputs"`
	Outputs []string `json:"outputs"`
}

func (p *Parser) Parse(path string) (*DAG, error) {
	// Read the configuration file.
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Decode JSON.
	var config configFile

	decoder := json.NewDecoder(bytes.NewReader(data))

	if err := decoder.Decode(&config); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	// Make sure there is no additional JSON value or trailing content.
	var extra interface{}
	if err := decoder.Decode(&extra); err == nil {
		return nil, fmt.Errorf("unexpected extra JSON value")
	} else if err.Error() != "EOF" {
		return nil, fmt.Errorf("invalid trailing content: %w", err)
	}

	// Create a DAG builder.
	builder := NewDAGBuilder()

	// Convert configuration tasks into task.Task objects.
	for _, ct := range config.Tasks {
		t := &task.Task{
			ID:        ct.Name,
			Status:    task.TaskPending,
			CreatedAt: time.Now(),
			Spec: shared.TaskSpec{
				ID:      ct.Name,
				Command: ct.Command,
				Args:    ct.Args,
				Inputs:  ct.Inputs,
				Outputs: ct.Outputs,
			},
		}

		if err := builder.AddTask(t); err != nil {
			return nil, fmt.Errorf("failed to add task %q: %w", ct.Name, err)
		}
	}

	// Build dependencies by matching outputs with inputs.
	for _, producer := range config.Tasks {
		for _, consumer := range config.Tasks {
			// A task cannot depend on itself.
			if producer.Name == consumer.Name {
				continue
			}

			for _, output := range producer.Outputs {
				for _, input := range consumer.Inputs {
					if output == input {
						if err := builder.AddDependency(
							producer.Name,
							consumer.Name,
						); err != nil {
							return nil, fmt.Errorf(
								"failed to add dependency %q -> %q: %w",
								producer.Name,
								consumer.Name,
								err,
							)
						}

						// One dependency per pair of tasks is enough.
						goto nextConsumer
					}
				}
			}

		nextConsumer:
		}
	}

	// Construct and return the DAG.
	result, err := builder.Build()
	if err != nil {
		return nil, fmt.Errorf("failed to build DAG: %w", err)
	}

	return result, nil
}
