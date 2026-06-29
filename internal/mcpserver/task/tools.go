package task

import (
	"context"
	"fmt"
	"mcp-task-tracker/internal/domain"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"mcp-task-tracker/internal/mcpserver/input"
)

func (s *server) addTaskTool(ctx context.Context, _ *mcp.CallToolRequest, in input.AddTaskReq) (*mcp.CallToolResult, input.AddTaskResp, error) {
	addedTask, err := s.service.AddTask(ctx, in.Title, in.Priority)
	if err != nil {
		return nil, input.AddTaskResp{}, err
	}

	return &mcp.CallToolResult{Content: []mcp.Content{
		&mcp.TextContent{
			Text: fmt.Sprintf("Задача %s заведена в статусе %d", addedTask.Title, addedTask.Priority),
		},
	}}, input.AddTaskResp{}, nil
}

func (s *server) listTaskTool(ctx context.Context, _ *mcp.CallToolRequest, in input.ListTasksReq) (*mcp.CallToolResult, input.ListTasksResp, error) {
	tasks, err := s.service.ListTasks(ctx, domain.TaskStatus(in.Status))
	if err != nil {
		return nil, input.ListTasksResp{}, err
	}

	content := make([]mcp.Content, 0, len(tasks))
	for _, task := range tasks {
		content = append(content, &mcp.TextContent{
			Text: fmt.Sprintf("ID задачи: %d\nНазвание задачи: %s\nПриоритет задачи: %d\nСтатус задачи: %s", task.ID, task.Title, task.Priority, task.Status),
		})
	}

	return &mcp.CallToolResult{
		Content: content,
	}, input.ListTasksResp{}, nil
}
