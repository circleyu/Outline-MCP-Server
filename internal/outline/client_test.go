package outline

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestListDocuments(t *testing.T) {
	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify authentication
		assert.Equal(t, "Bearer test-api-key", r.Header.Get("Authorization"))
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		// Verify request method
		assert.Equal(t, "POST", r.Method)

		// Return test data
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"data": [
				{
					"id": "doc-1",
					"title": "Test Document",
					"text": "Test content"
				}
			],
			"pagination": {
				"offset": 0,
				"limit": 10,
				"total": 1
			}
		}`))
	}))
	defer server.Close()

	// Create client
	client := NewClient(server.URL, "test-api-key")

	// Execute test
	ctx := context.Background()
	result, err := client.ListDocuments(ctx, &ListDocumentsRequest{
		Limit: 10,
	})

	// Verify results
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Len(t, result.Data, 1)
	assert.Equal(t, "Test Document", result.Data[0].Title)
}

func TestListDocuments_Error(t *testing.T) {
	// Test error case
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error": "Unauthorized"}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "invalid-key")

	ctx := context.Background()
	result, err := client.ListDocuments(ctx, &ListDocumentsRequest{})

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.True(t, IsAuthError(err))
}

func TestGetDocument(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"data": {
				"id": "doc-1",
				"title": "Test Document",
				"text": "Test content"
			}
		}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-api-key")
	ctx := context.Background()

	result, err := client.GetDocument(ctx, &GetDocumentRequest{
		ID: "doc-1",
	})

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Test Document", result.Data.Title)
}

func TestCreateDocument(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request body
		var req CreateDocumentRequest
		json.NewDecoder(r.Body).Decode(&req)
		assert.Equal(t, "Test Title", req.Title)
		assert.Equal(t, "Test content", req.Text)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"data": {
				"id": "doc-new",
				"title": "Test Title",
				"text": "Test content"
			}
		}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-api-key")
	ctx := context.Background()

	result, err := client.CreateDocument(ctx, &CreateDocumentRequest{
		Title: "Test Title",
		Text:  "Test content",
	})

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "doc-new", result.Data.ID)
}
