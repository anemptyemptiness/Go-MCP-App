package input

type AddTaskReq struct {
	Title    string `json:"title"`
	Priority int8   `json:"priority"`
}

type AddTaskResp struct{}

type ListTasksReq struct {
	Status string `json:"status"`
}

type ListTasksResp struct{}
