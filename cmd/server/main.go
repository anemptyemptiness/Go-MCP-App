package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	taskmcpserver "mcp-task-tracker/internal/mcpserver/task"
	taskrepo "mcp-task-tracker/internal/repository/task"
	tasksvc "mcp-task-tracker/internal/service/task"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	jsonPath := os.Getenv("PATH_TO_JSON")
	if jsonPath == "" {
		jsonPath = "data/tasks.json"
	}

	repo := taskrepo.New(jsonPath)
	service := tasksvc.New(repo)
	server := taskmcpserver.New(service)

	//slog.Info("MCP server successfully started")

	if err := server.MCPServer().Run(ctx, &mcp.StdioTransport{}); err != nil {
		//slog.Error("failed to start MCP server", "error", err)
		os.Exit(1)
	}
}
