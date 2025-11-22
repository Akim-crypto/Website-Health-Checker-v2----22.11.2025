package task

type LinkStatus string

const (
	StatusUnknown   LinkStatus = "unknown"
	StatusAvailable LinkStatus = "available"
	StatusNotAvail  LinkStatus = "not available"
)

type LinkCheck struct {
	URL    string     `json:"url"`
	Status LinkStatus `json:"status"`
}

type TaskStatus string

const (
	TaskPending TaskStatus = "pending"
	TaskRunning TaskStatus = "running"
	TaskDone    TaskStatus = "done"
	TaskFailed  TaskStatus = "failed"
)

type Task struct {
	ID     int64       `json:"id"`
	Status TaskStatus  `json:"status"`
	Links  []LinkCheck `json:"links"`
	Error  string      `json:"error,omitempty"`
}
