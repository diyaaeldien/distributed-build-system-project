package job

import "sync"

type JobRegistry struct {
	mu   sync.RWMutex
	Jobs map[string]*Job
}
