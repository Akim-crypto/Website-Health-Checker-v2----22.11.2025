package config

import (
	"log"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

type Config struct {
	HTTPPort        string        
	ShutdownTimeout time.Duration 
	DataDir         string        
	TasksDir        string        
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func Parse() *Config {
	port := getenv("HTTP_PORT", "8080")
	if port[0] != ':' {
		port = ":" + port
	}

	shutdownStr := getenv("SHUTDOWN_TIMEOUT_SECONDS", "10")
	seconds, err := strconv.Atoi(shutdownStr)
	if err != nil {
		log.Printf("invalid SHUTDOWN_TIMEOUT_SECONDS=%q, use 10", shutdownStr)
		seconds = 10
	}

	dataDir := getenv("DATA_DIR", "./data")
	tasksDir := filepath.Join(dataDir, "tasks")

	return &Config{
		HTTPPort:        port,
		ShutdownTimeout: time.Duration(seconds) * time.Second,
		DataDir:         dataDir,
		TasksDir:        tasksDir,
	}
}
