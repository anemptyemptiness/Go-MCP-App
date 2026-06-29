package task

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	baseURI              = "tasks://"
	listTasksByStatusURI = "tasks://{status}"
	allTasksURI          = "tasks://all"
	pendingTasksURI      = "tasks://pending"
	completedTasksURI    = "tasks://completed"
)

type server struct {
	mcpServer *mcp.Server
	service   TaskService
}

func (s *server) MCPServer() *mcp.Server {
	return s.mcpServer
}

func New(service TaskService) *server {
	mcpServer := mcp.NewServer(
		&mcp.Implementation{Name: "tasks-app", Version: "v1.0.0"},
		nil,
	)

	s := &server{
		service:   service,
		mcpServer: mcpServer,
	}

	s.registerTools()
	s.registerResources()
	s.registerPrompts()

	return s
}

func (s *server) registerResources() {
	s.mcpServer.AddResourceTemplate(&mcp.ResourceTemplate{URITemplate: listTasksByStatusURI, Description: "Get task list by status"}, s.listTasksResource)
}

func (s *server) registerTools() {
	mcp.AddTool(s.mcpServer, &mcp.Tool{Name: "add_task", Description: "Add new task to the task list"}, s.addTaskTool)
	mcp.AddTool(s.mcpServer, &mcp.Tool{Name: "list_tasks", Description: "Get all the tasks"}, s.listTaskTool)
}

func (s *server) registerPrompts() {
	s.mcpServer.AddPrompt(&mcp.Prompt{Name: "list_tasks_prompt", Description: "Response prompts to explain all the tasks"}, s.listTasksPrompt)
}
