package task

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type FileStorage struct {
	dir    string
	logger *slog.Logger
	mu     sync.RWMutex
}

func NewFileStorage(dir string, logger *slog.Logger) (*FileStorage, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &FileStorage{
		dir:    dir,
		logger: logger.With(slog.String("component", "file_storage")),
	}, nil
}

func (s *FileStorage) taskPath(id int64) string {
	filename := fmt.Sprintf("task_%d.json", id)
	return filepath.Join(s.dir, filename)
}

func (s *FileStorage) SaveTask(t *Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	path := s.taskPath(t.ID)
	tmpPath := path + ".tmp"

	f, err := os.Create(tmpPath)
	if err != nil {
		return err
	}

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(t); err != nil {
		_ = f.Close()
		return err
	}

	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}

	if err := f.Close(); err != nil {
		return err
	}

	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}

	return nil
}


func (s *FileStorage) GetTask(id int64) (*Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	path := s.taskPath(id)
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}

	var t Task
	if err := json.Unmarshal(data, &t); err != nil {
		return nil, err
	}
	return &t, nil
}

func (s *FileStorage) ListTasks() ([]*Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, err
	}

	var result []*Task

	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasPrefix(name, "task_") || !strings.HasSuffix(name, ".json") {
			continue
		}

		path := filepath.Join(s.dir, name)
		f, err := os.Open(path)
		if err != nil {
			s.logger.Error("open task file failed",
				slog.String("file", path),
				slog.String("error", err.Error()))
			continue
		}

		var t Task
		if err := json.NewDecoder(f).Decode(&t); err != nil {
			s.logger.Error("decode task file failed",
				slog.String("file", path),
				slog.String("error", err.Error()))
			_ = f.Close()
			continue
		}
		_ = f.Close()

		result = append(result, &t)
	}

	return result, nil
}
