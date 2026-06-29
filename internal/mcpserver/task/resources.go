package task

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"mcp-task-tracker/internal/domain"
)

var (
	statuses = map[string]domain.TaskStatus{
		allTasksURI:       "",
		pendingTasksURI:   domain.StatusPending,
		completedTasksURI: domain.StatusCompleted,
	}
)

func (s *server) listTasksResource(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	status, ok := statuses[req.Params.URI]
	if !ok {
		return nil, errors.New("unsupported task status")
	}

	tasks, err := s.service.ListTasks(ctx, status)
	if err != nil {
		return nil, err
	}

	tasksJson, err := json.Marshal(tasks)
	if err != nil {
		return nil, err
	}

	return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{
		{
			URI:      req.Params.URI,
			Text:     string(tasksJson),
			MIMEType: "application/json",
		},
	}}, nil
}
