package task

import (
	"context"

	"mcp-task-tracker/internal/domain"
	errs "mcp-task-tracker/internal/errors"
)

func (s *service) AddTask(ctx context.Context, title string, priority int8) (domain.Task, error) {
	if title == "" || priority < 1 || priority > 3 {
		return domain.Task{}, errs.ErrInvalidInputParameters
	}

	tasks, err := s.repo.ReadAll(ctx)
	if err != nil {
		return domain.Task{}, err
	}

	nextID := int32(1)
	for _, t := range tasks {
		if t.ID >= nextID {
			nextID = t.ID + 1
		}
	}

	task := domain.Task{
		ID:       nextID,
		Title:    title,
		Priority: priority,
		Status:   domain.StatusPending,
	}

	tasks = append(tasks, task)
	if err := s.repo.Save(ctx, tasks); err != nil {
		return domain.Task{}, err
	}

	return task, nil
}

func (s *service) ListTasks(ctx context.Context, status domain.TaskStatus) ([]domain.Task, error) {
	tasks, err := s.repo.ReadAll(ctx)
	if err != nil {
		return nil, err
	}

	if status == "" {
		return tasks, nil
	}

	filtered := make([]domain.Task, 0)
	for _, t := range tasks {
		if t.Status == status {
			filtered = append(filtered, t)
		}
	}
	return filtered, nil
}
