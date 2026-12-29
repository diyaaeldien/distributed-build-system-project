package dag

import (
	"distributed-build-system-project/src/internal/task"
)

type DAG struct {
	tasks    map[string]task.Task
	children map[string][]string
	parents  map[string][]string
}

func (d *DAG) GetTask(id string) (task.Task, bool) {
	if id == "" {
		return task.Task{}, false
	}
	t, ok := d.tasks[id]
	return t, ok
}

func (d *DAG) Children(id string) []string {
	if id == "" {
		return nil
	}

	childIDs, ok := d.children[id]
	if !ok {
		return nil
	}

	out := make([]string, len(childIDs))
	copy(out, childIDs)
	return out
}

func (d *DAG) Parents(id string) []string {
	if id == "" {
		return nil
	}

	ps, ok := d.parents[id]
	if !ok {
		return nil
	}

	out := make([]string, len(ps))
	copy(out, ps)
	return out
}

// TaskIDs returns the IDs of all tasks in the DAG, in no particular order.
func (d *DAG) TaskIDs() []string {
	ids := make([]string, 0, len(d.tasks))
	for id := range d.tasks {
		ids = append(ids, id)
	}
	return ids
}
