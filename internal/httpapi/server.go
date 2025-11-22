package httpapi

import (
	"log/slog"
	"net/http"

	"linkchecker/internal/report"
	"linkchecker/internal/task"
)

type Server struct {
	logger      *slog.Logger
	mux         *http.ServeMux
	taskManager *task.Manager
	reporter    *report.Generator
}

type Options struct {
	Logger      *slog.Logger
	TaskManager *task.Manager
	Reporter    *report.Generator
}

func NewServer(opts Options) *Server {
	s := &Server{
		logger:      opts.Logger,
		mux:         http.NewServeMux(),
		taskManager: opts.TaskManager,
		reporter:    opts.Reporter,
	}
	s.registerRoutes()
	return s
}

func (s *Server) Handler() http.Handler {
	return s.loggingMiddleware(s.mux)
}
