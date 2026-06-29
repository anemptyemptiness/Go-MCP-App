package task

import "sync"

type taskRepository struct {
	jsonPath string
	mu       sync.Mutex
}

func New(jsonPath string) *taskRepository {
	return &taskRepository{
		jsonPath: jsonPath,
	}
}
