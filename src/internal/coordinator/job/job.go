package job

import (
	"distributed-build-system-project/src/internal/coordinator/dag"
	"distributed-build-system-project/src/internal/task"
	"sync"
	"time"
	"uuid"
)

type TaskState struct {
	Status     task.TaskStatus
	Attempts   int
	StartedAt  time.Time
	FinishedAt time.Time
}

type JobStatus string

const (
	JobPending  JobStatus = "pending"
	JobRunning  JobStatus = "running"
	JobSuccess  JobStatus = "success"
	JobFailed   JobStatus = "failed"
	JobCanceled JobStatus = "canceled"
)

type Job struct {
	mu          sync.Mutex
	ID          string
	DAG         *dag.DAG
	Status      JobStatus
	CreatedAt   time.Time
	state       map[string]TaskState
	pendingDeps map[string]int
}

// NewJob creates a pending job for the given immutable DAG.
// The DAG must not be nil.
func NewJob(d *dag.DAG) *Job {
	taskIDs := d.TaskIDs()

	j := &Job{
		ID:          uuid.NewV4().String(),
		DAG:         d,
		Status:      JobPending,
		CreatedAt:   time.Now(),
		state:       make(map[string]TaskState, len(taskIDs)),
		pendingDeps: make(map[string]int, len(taskIDs)),
	}

	for _, id := range taskIDs {
		j.state[id] = TaskState{Status: task.TaskPending}
		j.pendingDeps[id] = len(d.Parents(id))
	}

	return j
}
