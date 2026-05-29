package dbutils

import (
	"context"
	"fmt"
	"time"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go/v4"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
)

// FirebaseStore implements the Store interface using Firestore.
type FirebaseStore struct {
	client *firestore.Client
}

// NewFirebaseClient initializes a Firebase client and returns a Store implementation.
func NewFirebaseClient(ctx context.Context, projectID string) (Store, error) {
	if projectID == "" {
		return nil, fmt.Errorf("projectID cannot be empty")
	}

	conf := &firebase.Config{ProjectID: projectID}
	
	// If FIRESTORE_EMULATOR_HOST is set, the SDK will automatically connect to it.
	app, err := firebase.NewApp(ctx, conf)
	if err != nil {
		// Try fallback with explicit no-auth (useful when emulator is used)
		app, err = firebase.NewApp(ctx, conf, option.WithoutAuthentication())
		if err != nil {
			return nil, fmt.Errorf("error initializing app: %v", err)
		}
	}

	client, err := app.Firestore(ctx)
	if err != nil {
		return nil, fmt.Errorf("error initializing firestore client: %v", err)
	}

	return &FirebaseStore{client: client}, nil
}

func (s *FirebaseStore) CreateTask(ctx context.Context, task *Task) error {
	if task.ID == "" {
		return fmt.Errorf("task ID cannot be empty")
	}
	
	task.CreatedAt = time.Now().UTC()
	task.UpdatedAt = time.Now().UTC()

	_, err := s.client.Collection("tasks").Doc(task.ID).Set(ctx, task)
	return err
}

func (s *FirebaseStore) GetTask(ctx context.Context, id string) (*Task, error) {
	doc, err := s.client.Collection("tasks").Doc(id).Get(ctx)
	if err != nil {
		return nil, err
	}

	var task Task
	if err := doc.DataTo(&task); err != nil {
		return nil, err
	}
	return &task, nil
}

func (s *FirebaseStore) ListTasks(ctx context.Context, filter TaskFilter) ([]Task, error) {
	query := s.client.Collection("tasks").Query

	if filter.Status != nil {
		query = query.Where("status", "==", *filter.Status)
	}
	if filter.Priority != nil {
		query = query.Where("priority", "==", *filter.Priority)
	}

	iter := query.OrderBy("created_at", firestore.Desc).Documents(ctx)
	var tasks []Task

	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}

		var t Task
		if err := doc.DataTo(&t); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}

	return tasks, nil
}

func (s *FirebaseStore) UpdateTask(ctx context.Context, id string, update TaskUpdate) (*Task, error) {
	docRef := s.client.Collection("tasks").Doc(id)

	var updates []firestore.Update
	
	if update.Title != nil {
		updates = append(updates, firestore.Update{Path: "title", Value: *update.Title})
	}
	if update.Description != nil {
		updates = append(updates, firestore.Update{Path: "description", Value: *update.Description})
	}
	if update.Status != nil {
		updates = append(updates, firestore.Update{Path: "status", Value: *update.Status})
	}
	if update.Priority != nil {
		updates = append(updates, firestore.Update{Path: "priority", Value: *update.Priority})
	}
	if update.Assignee != nil {
		updates = append(updates, firestore.Update{Path: "assignee", Value: *update.Assignee})
	}
	if update.ScheduledAt != nil {
		updates = append(updates, firestore.Update{Path: "scheduled_at", Value: *update.ScheduledAt})
	}
	if update.CompletedAt != nil {
		updates = append(updates, firestore.Update{Path: "completed_at", Value: *update.CompletedAt})
	}

	updates = append(updates, firestore.Update{Path: "updated_at", Value: time.Now().UTC()})

	if _, err := docRef.Update(ctx, updates); err != nil {
		return nil, err
	}

	return s.GetTask(ctx, id)
}

func (s *FirebaseStore) DeleteTask(ctx context.Context, id string) error {
	_, err := s.client.Collection("tasks").Doc(id).Delete(ctx)
	return err
}

func (s *FirebaseStore) GetPendingScheduledTasks(ctx context.Context) ([]Task, error) {
	// Query for tasks that are scheduled and pending
	iter := s.client.Collection("tasks").
		Where("status", "==", StatusPending).
		Where("scheduled_at", "<=", time.Now().UTC()).
		OrderBy("scheduled_at", firestore.Asc).
		Documents(ctx)

	var tasks []Task
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}
		var t Task
		if err := doc.DataTo(&t); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}

	return tasks, nil
}
