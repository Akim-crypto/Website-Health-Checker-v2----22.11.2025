package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"linkchecker/internal/config"
	"linkchecker/internal/httpapi"
	"linkchecker/internal/report"
	"linkchecker/internal/task"
)

func main() {
	cfg := config.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	logger.Info("starting linkchecker server",
		slog.String("port", cfg.HTTPPort),
		slog.String("tasks_dir", cfg.TasksDir),
	)

	
	storage, err := task.NewFileStorage(cfg.TasksDir, logger)
	if err != nil {
		logger.Error("create file storage failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	checker := task.NewHTTPChecker(5 * time.Second)
	manager := task.NewManager(storage, checker, 8, logger)

	//  report generator 
	reporter := report.NewGenerator(storage, logger)

	apiServer := httpapi.NewServer(httpapi.Options{
		Logger:      logger,
		TaskManager: manager,
		Reporter:    reporter,
	})

	httpServer := &http.Server{
		Addr:    cfg.HTTPPort,
		Handler: apiServer.Handler(),
	}

	
	go func() {
		logger.Info("http server listening", slog.String("addr", httpServer.Addr))
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("listen and serve failed", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	<-stop
	logger.Info("shutdown signal received")

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		logger.Error("http server shutdown error", slog.String("error", err.Error()))
	}

	manager.Shutdown()

	log.Println("bye")
}
