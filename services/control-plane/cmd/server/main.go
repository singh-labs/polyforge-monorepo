package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"strings"

	"github.com/google/uuid"
	"github.com/singhAmandeep007/polyforge/libs/go/dbutils"
	"github.com/singhAmandeep007/polyforge/libs/go/logmon"
)

func main() {
	log := logmon.NewLogger("control-plane")
	log.Info("starting control plane server")

	projectID := os.Getenv("GCP_PROJECT_ID")
	if projectID == "" {
		projectID = "polyforge-dev"
	}

	store, err := dbutils.NewFirebaseClient(context.Background(), projectID)
	if err != nil {
		log.Error("failed to initialize Firestore", "error", err)
		os.Exit(1)
	}

	mux := http.NewServeMux()

	// Health and Readiness
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
	})
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ready"})
	})

	// Tasks API
	mux.HandleFunc("GET /api/v1/tasks", handleListTasks(store, log))
	mux.HandleFunc("GET /api/v1/tasks/{id}", handleGetTask(store, log))
	mux.HandleFunc("POST /api/v1/tasks", handleCreateTask(store, log))
	mux.HandleFunc("PUT /api/v1/tasks/{id}", handleUpdateTask(store, log))
	mux.HandleFunc("DELETE /api/v1/tasks/{id}", handleDeleteTask(store, log))
	
	// Stats API
	mux.HandleFunc("GET /api/v1/stats", handleStats(store, log))

	// CORS Middleware (for local dev)
	corsMux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		mux.ServeHTTP(w, r)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", port),
		Handler:      log.HTTPMiddleware(corsMux),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		log.Info("shutting down gracefully...")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		server.Shutdown(ctx)
	}()

	log.Info("listening", "port", port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Error("server failed", "error", err)
		os.Exit(1)
	}
}

func handleListTasks(store dbutils.Store, log *logmon.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var filter dbutils.TaskFilter
		if status := r.URL.Query().Get("status"); status != "" {
			s := dbutils.TaskStatus(status)
			filter.Status = &s
		}
		if priority := r.URL.Query().Get("priority"); priority != "" {
			p := dbutils.TaskPriority(priority)
			filter.Priority = &p
		}

		tasks, err := store.ListTasks(r.Context(), filter)
		if err != nil {
			log.Error("failed to list tasks", "error", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if tasks == nil {
			tasks = []dbutils.Task{}
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(tasks)
	}
}

func handleGetTask(store dbutils.Store, log *logmon.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		task, err := store.GetTask(r.Context(), id)
		if err != nil {
			if strings.Contains(err.Error(), "not found") {
				http.Error(w, "task not found", http.StatusNotFound)
			} else {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(task)
	}
}

func handleCreateTask(store dbutils.Store, log *logmon.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Title       string     `json:"title"`
			Description string     `json:"description"`
			Priority    string     `json:"priority"`
			ScheduledAt *time.Time `json:"scheduled_at"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}

		if req.Title == "" {
			http.Error(w, "title is required", http.StatusBadRequest)
			return
		}

		task := &dbutils.Task{
			ID:          uuid.New().String(),
			Title:       req.Title,
			Description: req.Description,
			Status:      dbutils.StatusPending,
			Priority:    dbutils.TaskPriority(req.Priority),
			ScheduledAt: req.ScheduledAt,
		}
		if task.Priority == "" {
			task.Priority = dbutils.PriorityLow
		}

		if err := store.CreateTask(r.Context(), task); err != nil {
			log.Error("failed to create task", "error", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(task)
	}
}

func handleUpdateTask(store dbutils.Store, log *logmon.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		var update dbutils.TaskUpdate
		if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}

		task, err := store.UpdateTask(r.Context(), id, update)
		if err != nil {
			log.Error("failed to update task", "error", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(task)
	}
}

func handleDeleteTask(store dbutils.Store, log *logmon.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if err := store.DeleteTask(r.Context(), id); err != nil {
			log.Error("failed to delete task", "error", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func handleStats(store dbutils.Store, log *logmon.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tasks, err := store.ListTasks(r.Context(), dbutils.TaskFilter{})
		if err != nil {
			log.Error("failed to get stats", "error", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		stats := map[string]int{
			"total":       len(tasks),
			"pending":     0,
			"in_progress": 0,
			"completed":   0,
			"failed":      0,
		}

		for _, t := range tasks {
			stats[string(t.Status)]++
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(stats)
	}
}
