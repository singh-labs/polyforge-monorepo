package dbutils

import (
	"context"
	"testing"
)

// We won't test the actual Firebase integration in standard unit tests as it requires
// the emulator to be running. This file ensures the types are correct.

func TestModels(t *testing.T) {
	task := Task{
		ID:    "123",
		Title: "Test",
	}
	if task.ID != "123" {
		t.Errorf("Expected ID 123")
	}

	update := TaskUpdate{
		Title: &task.Title,
	}
	if *update.Title != "Test" {
		t.Errorf("Expected Title Test")
	}

	filter := TaskFilter{}
	if filter.Status != nil {
		t.Errorf("Expected nil Status")
	}
}

// A simple mock Store for testing consumers
type MockStore struct{}

func (m *MockStore) CreateTask(ctx context.Context, task *Task) error { return nil }
func (m *MockStore) GetTask(ctx context.Context, id string) (*Task, error) { return nil, nil }
func (m *MockStore) ListTasks(ctx context.Context, filter TaskFilter) ([]Task, error) { return nil, nil }
func (m *MockStore) UpdateTask(ctx context.Context, id string, update TaskUpdate) (*Task, error) { return nil, nil }
func (m *MockStore) DeleteTask(ctx context.Context, id string) error { return nil }
func (m *MockStore) GetPendingScheduledTasks(ctx context.Context) ([]Task, error) { return nil, nil }

func TestMockStoreImplementsStore(t *testing.T) {
	var _ Store = &MockStore{} // ensures compilation
}
