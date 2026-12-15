package main

import (
	"fmt"
	"distributed-build-system-project/src/internal/task"
)

func main() {
	var t task.Task
	t = task.Task{ID: "1", Status: task.TaskPending}
 
    fmt.Println(t.ID, t.Status)
}