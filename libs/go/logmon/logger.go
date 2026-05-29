package logmon

import (
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"
)

// Logger provides a structured logger used across all services.
type Logger struct {
	*slog.Logger
	level *slog.LevelVar
}

// NewLogger creates a new structured JSON logger scoped to a service name.
func NewLogger(service string) *Logger {
	level := new(slog.LevelVar)
	
	// Read LOG_LEVEL from env
	envLevel := strings.ToLower(os.Getenv("LOG_LEVEL"))
	switch envLevel {
	case "debug":
		level.Set(slog.LevelDebug)
	case "info":
		level.Set(slog.LevelInfo)
	case "warn":
		level.Set(slog.LevelWarn)
	case "error":
		level.Set(slog.LevelError)
	default:
		level.Set(slog.LevelInfo)
	}

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
	})
	logger := slog.New(handler).With("service", service)
	return &Logger{Logger: logger, level: level}
}

// SetLevel dynamically sets the logging level
func (l *Logger) SetLevel(level slog.Level) {
	l.level.Set(level)
}

// WithComponent returns a child logger scoped to a specific component.
func (l *Logger) WithComponent(component string) *Logger {
	return &Logger{
		Logger: l.Logger.With("component", component),
		level:  l.level,
	}
}

// WithField returns a child logger with an additional structured field.
func (l *Logger) WithField(key string, value any) *Logger {
	return &Logger{
		Logger: l.Logger.With(key, value),
		level:  l.level,
	}
}

// HTTPMiddleware is a standard middleware that logs incoming HTTP requests
func (l *Logger) HTTPMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		
		// wrap response writer to capture status code
		ww := &responseWriterWrapper{ResponseWriter: w, status: http.StatusOK}
		
		next.ServeHTTP(ww, r)
		
		l.Info("http request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", ww.status,
			"duration", time.Since(start).String(),
		)
	})
}

type responseWriterWrapper struct {
	http.ResponseWriter
	status int
}

func (ww *responseWriterWrapper) WriteHeader(status int) {
	ww.status = status
	ww.ResponseWriter.WriteHeader(status)
}
