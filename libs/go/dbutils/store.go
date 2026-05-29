package dbutils

import (
	"context"
)

// Store defines the interface for persistence operations in Polyforge.
type Store interface {
	CreateTask(ctx context.Context, task *Task) error
	GetTask(ctx context.Context, id string) (*Task, error)
	ListTasks(ctx context.Context, filter TaskFilter) ([]Task, error)
	UpdateTask(ctx context.Context, id string, update TaskUpdate) (*Task, error)
	DeleteTask(ctx context.Context, id string) error
	GetPendingScheduledTasks(ctx context.Context) ([]Task, error)
}
