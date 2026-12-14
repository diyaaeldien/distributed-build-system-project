package task
import "time"

type TaskStatus string
const (
    TaskPending TaskStatus = "pending"
    TaskRunning TaskStatus = "running"
    TaskCompleted TaskStatus = "completed"
    TaskFailed TaskStatus = "failed"
)


type TaskSpec struct {
Command string
Args    []string
Inputs  []string
Outputs []string
}


type TaskResult struct {
    ExitCode    int
    OutputFiles []string
    Stdout      string
    Stderr      string
}


type Task struct {
    ID          string
    Status      TaskStatus
    Result      TaskResult
    Spec        TaskSpec
    CreatedAt   time.Time
    StartedAt   *time.Time
    CompletedAt *time.Time
}
