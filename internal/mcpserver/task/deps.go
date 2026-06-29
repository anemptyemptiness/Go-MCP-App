package task

import (
	"context"

	"mcp-task-tracker/internal/domain"
)

type TaskService interface {
	AddTask(ctx context.Context, title string, priority int8) (domain.Task, error)
	ListTasks(ctx context.Context, status domain.TaskStatus) ([]domain.Task, error)
}
