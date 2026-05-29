package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"runtime"

	"github.com/singhAmandeep007/polyforge/libs/go/logmon"
)

// App struct represents the Wails application.
// Methods bound to this struct are callable from the frontend via Wails bindings.
type App struct {
	log *logmon.Logger
}

// NewApp creates a new App instance.
func NewApp(log *logmon.Logger) *App {
	return &App{log: log}
}

// Platform returns the current OS platform.
func (a *App) Platform() string {
	return runtime.GOOS + "/" + runtime.GOARCH
}

// Version returns the agent version.
func (a *App) Version() string {
	return "0.1.0"
}

// GetSystemInfo returns system information for display in the agent UI.
func (a *App) GetSystemInfo() map[string]string {
	a.log.Info("system info requested")
	return map[string]string{
		"os":       runtime.GOOS,
		"arch":     runtime.GOARCH,
		"version":  a.Version(),
		"compiler": runtime.Version(),
		"cpus":     fmt.Sprintf("%d", runtime.NumCPU()),
	}
}

func (a *App) GetStats() map[string]interface{} {
	resp, err := http.Get("http://localhost:8080/api/v1/stats")
	if err != nil {
		a.log.Error("failed to get stats", "error", err)
		return map[string]interface{}{"error": err.Error()}
	}
	defer resp.Body.Close()
	var stats map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&stats)
	return stats
}
