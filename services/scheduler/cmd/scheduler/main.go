package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/singhAmandeep007/polyforge/libs/go/dbutils"
	"github.com/singhAmandeep007/polyforge/libs/go/logmon"
)

func main() {
	log := logmon.NewLogger("scheduler")
	log.Info("starting scheduler")

	projectID := os.Getenv("GCP_PROJECT_ID")
	if projectID == "" {
		projectID = "polyforge-dev"
	}

	fb, err := dbutils.NewFirebaseClient(projectID)
	if err != nil {
		log.Error("failed to initialize Firebase", "error", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	interval := 30 * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log.Info("scheduler running", "interval", interval.String())

	for {
		select {
		case <-ticker.C:
			runScheduledTasks(ctx, log, fb)
		case sig := <-sigCh:
			log.Info("received signal, shutting down", "signal", sig.String())
			cancel()
			return
		}
	}
}

func runScheduledTasks(ctx context.Context, log *logmon.Logger, fb *dbutils.FirebaseClient) {
	taskLog := log.WithComponent("task-runner")
	taskLog.Info("running scheduled tasks")

	doc, err := fb.GetDocument(ctx, "jobs", "pending")
	if err != nil {
		taskLog.Error("failed to fetch pending jobs", "error", err)
		return
	}

	taskLog.Info("processed jobs", "count", len(doc))
}
