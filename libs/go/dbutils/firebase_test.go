package dbutils

import (
	"context"
	"testing"
)

func TestNewFirebaseClient(t *testing.T) {
	client, err := NewFirebaseClient("test-project")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if client.ProjectID != "test-project" {
		t.Fatalf("expected project ID 'test-project', got '%s'", client.ProjectID)
	}
}

func TestNewFirebaseClientEmpty(t *testing.T) {
	_, err := NewFirebaseClient("")
	if err == nil {
		t.Fatal("expected error for empty project ID")
	}
}

func TestGetDocument(t *testing.T) {
	client, _ := NewFirebaseClient("test-project")
	doc, err := client.GetDocument(context.Background(), "users", "user-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if doc["id"] != "user-1" {
		t.Fatalf("expected doc ID 'user-1', got '%v'", doc["id"])
	}
	if doc["project"] != "test-project" {
		t.Fatalf("expected project 'test-project', got '%v'", doc["project"])
	}
}

func TestGetDocumentEmptyParams(t *testing.T) {
	client, _ := NewFirebaseClient("test-project")
	_, err := client.GetDocument(context.Background(), "", "user-1")
	if err == nil {
		t.Fatal("expected error for empty collection")
	}
}

func TestSetDocument(t *testing.T) {
	client, _ := NewFirebaseClient("test-project")
	err := client.SetDocument(context.Background(), "users", "user-1", map[string]interface{}{
		"name": "test",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSetDocumentEmptyParams(t *testing.T) {
	client, _ := NewFirebaseClient("test-project")
	err := client.SetDocument(context.Background(), "", "user-1", nil)
	if err == nil {
		t.Fatal("expected error for empty collection")
	}
}
