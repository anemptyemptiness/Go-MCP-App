package task

import (
	"context"
	"encoding/json"
	"mcp-task-tracker/internal/domain"
	"os"
	"path/filepath"
)

func (r *taskRepository) ReadAll(_ context.Context) ([]domain.Task, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	data, err := os.ReadFile(r.jsonPath)
	if err != nil {
		return nil, err
	}

	if len(data) == 0 {
		return []domain.Task{}, nil
	}

	var tasks []domain.Task
	if err = json.Unmarshal(data, &tasks); err != nil {
		return nil, err
	}

	return tasks, nil
}

func (r *taskRepository) Save(_ context.Context, tasks []domain.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if err := os.MkdirAll(filepath.Dir(r.jsonPath), 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(tasks, "", "   ")
	if err != nil {
		return err
	}

	return os.WriteFile(r.jsonPath, data, 0644)
}
