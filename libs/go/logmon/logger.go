package logmon

import (
	"log/slog"
	"os"
)

// Logger provides a structured logger used across all services.
type Logger struct {
	*slog.Logger
}

// NewLogger creates a new structured JSON logger scoped to a service name.
func NewLogger(service string) *Logger {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	logger := slog.New(handler).With("service", service)
	return &Logger{Logger: logger}
}

// WithComponent returns a child logger scoped to a specific component.
func (l *Logger) WithComponent(component string) *Logger {
	return &Logger{Logger: l.Logger.With("component", component)}
}

// WithField returns a child logger with an additional structured field.
func (l *Logger) WithField(key string, value any) *Logger {
	return &Logger{Logger: l.Logger.With(key, value)}
}
