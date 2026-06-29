package task

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	UserRole      string = "user"
	AssistantRole string = "assistant"
)

func (s *server) listTasksPrompt(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	return &mcp.GetPromptResult{
		Description: "Описание форматированного ответа модели пользователю",
		Messages: []*mcp.PromptMessage{
			{
				Content: &mcp.TextContent{
					Text: "Опиши пользователю детально каждую задачу из их списка, укажи у каждой её статус и подсвети, что осталось сделать по задачам, статус которых pending",
				},
				Role: mcp.Role(UserRole),
			},
			{
				Content: &mcp.TextContent{
					Text: "Итак, на данный момент задачи таковы:\n1)...\n2)...\nВ данный момент в процессе находятся следующие:\n1)...\n2)...\n.",
				},
				Role: mcp.Role(AssistantRole),
			},
		},
	}, nil
}
