package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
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

	store, err := dbutils.NewFirebaseClient(context.Background(), projectID)
	if err != nil {
		log.Error("failed to initialize Firestore", "error", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	interval := 10 * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Provide a health endpoint for K8s
	go func() {
		http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"status":"healthy"}`))
		})
		http.ListenAndServe(":8081", nil)
	}()

	log.Info("scheduler running", "interval", interval.String())

	for {
		select {
		case <-ticker.C:
			runScheduledTasks(ctx, log, store)
		case sig := <-sigCh:
			log.Info("received signal, shutting down", "signal", sig.String())
			cancel()
			return
		}
	}
}

func runScheduledTasks(ctx context.Context, log *logmon.Logger, store dbutils.Store) {
	taskLog := log.WithComponent("task-runner")

	tasks, err := store.GetPendingScheduledTasks(ctx)
	if err != nil {
		taskLog.Error("failed to fetch pending scheduled tasks", "error", err)
		return
	}

	if len(tasks) == 0 {
		return
	}

	taskLog.Info("processing scheduled tasks", "count", len(tasks))

	for _, task := range tasks {
		processTask(ctx, taskLog, store, task)
	}
}

func processTask(ctx context.Context, log *logmon.Logger, store dbutils.Store, task dbutils.Task) {
	log.Info("starting task", "id", task.ID, "title", task.Title)

	// 1. Mark in_progress
	status := dbutils.StatusInProgress
	_, err := store.UpdateTask(ctx, task.ID, dbutils.TaskUpdate{Status: &status})
	if err != nil {
		log.Error("failed to update task status", "id", task.ID, "error", err)
		return
	}

	// 2. Call ML model for priority prediction
	priority := callMLPredictor(log, task.Title, task.Description)
	log.Info("ml prediction", "id", task.ID, "priority", priority)

	if priority != "" && priority != string(task.Priority) {
		p := dbutils.TaskPriority(priority)
		store.UpdateTask(ctx, task.ID, dbutils.TaskUpdate{Priority: &p})
	}

	// 3. Simulate processing time
	time.Sleep(2 * time.Second)

	// 4. Mark complete (or randomly fail 10% for realism)
	finalStatus := dbutils.StatusCompleted
	if time.Now().UnixNano()%10 == 0 {
		finalStatus = dbutils.StatusFailed
	}
	now := time.Now().UTC()
	nowPtr := &now
	store.UpdateTask(ctx, task.ID, dbutils.TaskUpdate{
		Status:      &finalStatus,
		CompletedAt: &nowPtr,
	})

	log.Info("finished task", "id", task.ID, "final_status", finalStatus)
}

func callMLPredictor(log *logmon.Logger, title, desc string) string {
	mlURL := os.Getenv("ML_MODEL_URL")
	if mlURL == "" {
		mlURL = "http://localhost:5000/predict"
	}

	payload, _ := json.Marshal(map[string]string{
		"title":       title,
		"description": desc,
	})

	resp, err := http.Post(mlURL, "application/json", bytes.NewBuffer(payload))
	if err != nil {
		log.Error("ml model unavailabe", "error", err)
		return ""
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return ""
	}

	var result struct {
		Priority string `json:"priority"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return ""
	}

	return result.Priority
}
