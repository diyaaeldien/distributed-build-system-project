package task
import (
    "time"
    "distributed-build-system-project/src/internal/shared"
)

type TaskStatus string
const (
    TaskPending TaskStatus = "pending"
    TaskRunning TaskStatus = "running"
    TaskCompleted TaskStatus = "completed"
    TaskFailed TaskStatus = "failed"
    TaskReady TaskStatus = "ready"

)

type TaskResult struct {
    ExitCode    int
    OutputFile string
    Stdout      string
    Stderr      string
}


type Task struct {
    ID          string
    Status      TaskStatus
    Result      TaskResult
    Spec        shared.TaskSpec
    CreatedAt   time.Time
    StartedAt   *time.Time
    CompletedAt *time.Time
}
