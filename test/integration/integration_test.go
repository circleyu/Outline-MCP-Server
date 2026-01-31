package integration

import (
	"context"
	"os"
	"testing"

	"github.com/circleyu/outline-mcp/internal/outline"
)

func TestOutlineAPIIntegration(t *testing.T) {
	// Get test API key from environment
	apiKey := os.Getenv("OUTLINE_TEST_API_KEY")
	if apiKey == "" {
		t.Skip("OUTLINE_TEST_API_KEY not set, skipping integration test")
	}

	baseURL := os.Getenv("OUTLINE_TEST_BASE_URL")
	if baseURL == "" {
		baseURL = "https://app.getoutline.com"
	}

	client := outline.NewClient(baseURL, apiKey)
	ctx := context.Background()

	// Test listing documents
	docs, err := client.ListDocuments(ctx, &outline.ListDocumentsRequest{
		Limit: 5,
	})

	if err != nil {
		t.Fatalf("failed to list documents: %v", err)
	}

	t.Logf("found %d documents", len(docs.Data))
}
