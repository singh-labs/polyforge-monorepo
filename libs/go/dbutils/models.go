package dbutils

import (
	"time"
)

// TaskStatus represents the current state of a task.
type TaskStatus string

const (
	StatusPending    TaskStatus = "pending"
	StatusInProgress TaskStatus = "in_progress"
	StatusCompleted  TaskStatus = "completed"
	StatusFailed     TaskStatus = "failed"
)

// TaskPriority represents the priority level of a task.
type TaskPriority string

const (
	PriorityLow      TaskPriority = "low"
	PriorityMedium   TaskPriority = "medium"
	PriorityHigh     TaskPriority = "high"
	PriorityCritical TaskPriority = "critical"
)

// Task represents a unit of work in the system.
type Task struct {
	ID          string       `json:"id" firestore:"id"`
	Title       string       `json:"title" firestore:"title"`
	Description string       `json:"description" firestore:"description"`
	Status      TaskStatus   `json:"status" firestore:"status"`
	Priority    TaskPriority `json:"priority" firestore:"priority"`
	Assignee    string       `json:"assignee" firestore:"assignee"`
	CreatedAt   time.Time    `json:"created_at" firestore:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at" firestore:"updated_at"`
	ScheduledAt *time.Time   `json:"scheduled_at,omitempty" firestore:"scheduled_at,omitempty"`
	CompletedAt *time.Time   `json:"completed_at,omitempty" firestore:"completed_at,omitempty"`
}

// TaskFilter is used to filter tasks in ListTasks.
type TaskFilter struct {
	Status   *TaskStatus
	Priority *TaskPriority
}

// TaskUpdate represents mutable fields of a task.
type TaskUpdate struct {
	Title       *string
	Description *string
	Status      *TaskStatus
	Priority    *TaskPriority
	Assignee    *string
	ScheduledAt **time.Time // pointer to pointer to allow nulling it out
	CompletedAt **time.Time
}
