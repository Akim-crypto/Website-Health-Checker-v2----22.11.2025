package task

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"
)

type Manager struct {
	storage Storage
	checker Checker
	logger  *slog.Logger

	workers int

	jobs chan job
	wg   sync.WaitGroup

	nextID int64

	shutdownOnce sync.Once
}

type job struct {
	task *Task
	
	done chan struct{}
}

func NewManager(storage Storage, checker Checker, workers int, logger *slog.Logger) *Manager {
	if workers <= 0 {
		workers = 4
	}

	m := &Manager{
		storage: storage,
		checker: checker,
		logger:  logger.With(slog.String("component", "task_manager")),
		workers: workers,
		jobs:    make(chan job, 1024),
	}

	for i := 0; i < workers; i++ {
		m.wg.Add(1)
		go m.worker(i + 1)
	}

	m.restoreFromStorage()

	return m
}

func (m *Manager) restoreFromStorage() {
	tasks, err := m.storage.ListTasks()
	if err != nil {
		m.logger.Error("restore: list tasks failed", slog.String("error", err.Error()))
		return
	}

	var maxID int64
	requeued := 0

	for _, t := range tasks {
		if t.ID > maxID {
			maxID = t.ID
		}

		switch t.Status {
		case TaskPending, TaskRunning:
			t.Status = TaskPending
			if err := m.storage.SaveTask(t); err != nil {
				m.logger.Error("restore: resave task failed",
					slog.Int64("task_id", t.ID),
					slog.String("error", err.Error()),
				)
				continue
			}
			requeued++

			select {
			case m.jobs <- job{task: t, done: nil}:
			default:
				m.logger.Error("restore: jobs queue is full, stop requeue")
				return
			}
		default:
			
		}
	}

	atomic.StoreInt64(&m.nextID, maxID)

	m.logger.Info("restore finished",
		slog.Int("tasks_total", len(tasks)),
		slog.Int("tasks_requeued", requeued),
		slog.Int64("max_id", maxID),
	)
}

var ErrQueueFull = fmtError("jobs queue is full")

type fmtError string

func (e fmtError) Error() string { return string(e) }

func (m *Manager) Submit(urls []string) (*Task, <-chan struct{}, error) {
	id := atomic.AddInt64(&m.nextID, 1)

	task := &Task{
		ID:     id,
		Status: TaskPending,
	}
	for _, u := range urls {
		task.Links = append(task.Links, LinkCheck{
			URL:    u,
			Status: StatusUnknown,
		})
	}

	if err := m.storage.SaveTask(task); err != nil {
		return nil, nil, err
	}

	done := make(chan struct{})

	select {
	case m.jobs <- job{task: task, done: done}:
		return task, done, nil
	default:
		return nil, nil, ErrQueueFull
	}
}

func (m *Manager) GetTask(id int64) (*Task, error) {
	return m.storage.GetTask(id)
}

func (m *Manager) Shutdown() {
	m.shutdownOnce.Do(func() {
		close(m.jobs)
		m.wg.Wait()
	})
}

func (m *Manager) worker(id int) {
	defer m.wg.Done()

	logger := m.logger.With(
		slog.String("worker", "link_checker"),
		slog.Int("worker_id", id),
	)

	for j := range m.jobs {
		t := j.task

		logger.Info("start task", slog.Int64("task_id", t.ID))

		t.Status = TaskRunning
		_ = m.storage.SaveTask(t)

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		for i := range t.Links {
			t.Links[i].Status = m.checker.Check(ctx, t.Links[i].URL)
		}
		cancel()

		t.Status = TaskDone
		if err := m.storage.SaveTask(t); err != nil {
			logger.Error("save task failed",
				slog.Int64("task_id", t.ID),
				slog.String("error", err.Error()),
			)
		}

		logger.Info("finish task", slog.Int64("task_id", t.ID))

		if j.done != nil {
			close(j.done)
		}
	}
}
