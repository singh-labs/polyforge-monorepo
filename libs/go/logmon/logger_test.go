package logmon

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestNewLogger(t *testing.T) {
	os.Setenv("LOG_LEVEL", "debug")
	defer os.Unsetenv("LOG_LEVEL")

	logger := NewLogger("test-service")
	if logger == nil {
		t.Fatal("expected logger, got nil")
	}
	if logger.level.Level() != slog.LevelDebug {
		t.Errorf("expected debug level, got %v", logger.level.Level())
	}
}

func TestLoggerMethods(t *testing.T) {
	logger := NewLogger("test-service")

	comp := logger.WithComponent("test-comp")
	if comp == nil {
		t.Fatal("expected component logger")
	}

	field := logger.WithField("key", "value")
	if field == nil {
		t.Fatal("expected field logger")
	}
}

func TestHTTPMiddleware(t *testing.T) {
	logger := NewLogger("test-service")

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	})

	middleware := logger.HTTPMiddleware(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	middleware.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected 201 Created, got %d", w.Code)
	}
}
