package task

type Storage interface {
	SaveTask(t *Task) error
	GetTask(id int64) (*Task, error)
	ListTasks() ([]*Task, error)
}
