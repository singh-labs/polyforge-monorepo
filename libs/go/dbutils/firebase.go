package dbutils

import (
	"context"
	"fmt"
)

// FirebaseClient provides a simplified interface to Firebase/Firestore operations.
// This is a shared dependency used by control-plane and scheduler.
type FirebaseClient struct {
	ProjectID string
}

// NewFirebaseClient creates a new Firebase client for the given GCP project.
func NewFirebaseClient(projectID string) (*FirebaseClient, error) {
	if projectID == "" {
		return nil, fmt.Errorf("projectID cannot be empty")
	}
	return &FirebaseClient{ProjectID: projectID}, nil
}

// GetDocument retrieves a document from a Firestore collection.
func (c *FirebaseClient) GetDocument(ctx context.Context, collection, docID string) (map[string]interface{}, error) {
	if collection == "" || docID == "" {
		return nil, fmt.Errorf("collection and docID must not be empty")
	}
	// Placeholder — real implementation would use cloud.google.com/go/firestore
	return map[string]interface{}{
		"collection": collection,
		"id":         docID,
		"project":    c.ProjectID,
	}, nil
}

// SetDocument writes a document to a Firestore collection.
func (c *FirebaseClient) SetDocument(ctx context.Context, collection, docID string, data map[string]interface{}) error {
	if collection == "" || docID == "" {
		return fmt.Errorf("collection and docID must not be empty")
	}
	// Placeholder — real implementation would use cloud.google.com/go/firestore
	return nil
}
