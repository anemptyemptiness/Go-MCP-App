package domain

type TaskStatus string

const (
	StatusPending   TaskStatus = "pending"
	StatusCompleted TaskStatus = "completed"
)

type Task struct {
	Priority int8       `json:"priority"` // 1 - high, 2 - medium, 3 - small
	ID       int32      `json:"id"`
	Title    string     `json:"title"`
	Status   TaskStatus `json:"status"`
}
