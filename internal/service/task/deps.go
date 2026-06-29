package task

import (
	"context"
	"mcp-task-tracker/internal/domain"
)

type TaskRepository interface {
	ReadAll(ctx context.Context) ([]domain.Task, error)
	Save(ctx context.Context, tasks []domain.Task) error
}
