package dag

import(
    "errors"
    "fmt"
    "distributed-build-system-project/src/internal/task"
)

type Dependency struct {
    FromID string
    ToID   string
}


type DAGBuilder struct {
    tasks        map[string]*Task
    dependencies []Dependency
}

func NewDAGBuilder() *DAGBuilder {
    return &DAGBuilder{
        tasks:        make(map[string]*Task),
        dependencies: []Dependency{},
    }
}


func (b *DAGBuilder) AddTask(task *Task) error {
    if b == nil {
        return errors.New("builder is nil")
    }
    if task == nil {
        return errors.New("task is nil")
    }
    if task.ID == "" {
        return errors.New("task ID is empty")
    }
    if _, exists := b.tasks[task.ID]; exists {
        return fmt.Errorf("task %q already exists", task.ID)
    }
    b.tasks[task.ID] = task
    return nil
}


func (b *DAGBuilder) AddDependency(fromID, toID string) error {
    if b == nil {
        return errors.New("builder is nil")
    }
    if fromID == "" {
        return errors.New("fromID is empty")
    }
    if toID == "" {
        return errors.New("toID is empty")
    }
    if _, ok := b.tasks[fromID]; !ok {
        return fmt.Errorf("source task %q does not exist", fromID)
    }
    if _, ok := b.tasks[toID]; !ok {
        return fmt.Errorf("destination task %q does not exist", toID)
    }
    if fromID == toID {
        return errors.New("a task cannot depend on itself")
    }
    for _, d := range b.dependencies {
        if d.FromID == fromID && d.ToID == toID {
            return fmt.Errorf("dependency %q -> %q already exists", fromID, toID)
        }
    }
    b.dependencies = append(b.dependencies, Dependency{FromID: fromID, ToID: toID})
    return nil
}


func (b *DAGBuilder) AddDependency(fromID, toID string) error {
    if b == nil {
        return errors.New("builder is nil")
    }
    if fromID == "" {
        return errors.New("fromID is empty")
    }
    if toID == "" {
        return errors.New("toID is empty")
    }
    if _, ok := b.tasks[fromID]; !ok {
        return fmt.Errorf("source task %q does not exist", fromID)
    }
    if _, ok := b.tasks[toID]; !ok {
        return fmt.Errorf("destination task %q does not exist", toID)
    }
    if fromID == toID {
        return errors.New("a task cannot depend on itself")
    }
    for _, d := range b.dependencies {
        if d.FromID == fromID && d.ToID == toID {
            return fmt.Errorf("dependency %q -> %q already exists", fromID, toID)
        }
    }
    b.dependencies = append(b.dependencies, Dependency{FromID: fromID, ToID: toID})
    return nil
}
