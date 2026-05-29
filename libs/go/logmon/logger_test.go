package logmon

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"testing"
)

func TestNewLogger(t *testing.T) {
	logger := NewLogger("test-service")
	if logger == nil {
		t.Fatal("expected non-nil logger")
	}
}

func TestWithComponent(t *testing.T) {
	logger := NewLogger("test-service")
	sub := logger.WithComponent("handler")
	if sub == nil {
		t.Fatal("expected non-nil sub-logger")
	}
}

func TestWithField(t *testing.T) {
	logger := NewLogger("test-service")
	sub := logger.WithField("request_id", "abc-123")
	if sub == nil {
		t.Fatal("expected non-nil sub-logger")
	}
}

func TestLoggerOutputJSON(t *testing.T) {
	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo})
	logger := &Logger{Logger: slog.New(handler).With("service", "test")}

	logger.Info("hello world")

	var output map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &output); err != nil {
		t.Fatalf("expected valid JSON output, got error: %v", err)
	}
	if output["msg"] != "hello world" {
		t.Fatalf("expected msg 'hello world', got '%v'", output["msg"])
	}
	if output["service"] != "test" {
		t.Fatalf("expected service 'test', got '%v'", output["service"])
	}
}
