package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/circleyu/outline-mcp/internal/outline"
)

// provideDocumentResource provides document resource content
func (s *Server) provideDocumentResource(ctx context.Context, uri string) ([]ResourceContent, error) {
	// Parse URI to get document ID
	// URI format: outline://documents/{id}
	id, err := extractDocumentID(uri)
	if err != nil {
		return nil, fmt.Errorf("invalid document URI: %w", err)
	}

	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}

	// Get document from Outline API
	req := &outline.GetDocumentRequest{
		ID: id,
	}

	resp, err := client.GetDocument(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get document: %w", err)
	}

	// Format document as Markdown
	content := formatDocumentAsMarkdown(resp.Data)

	return []ResourceContent{
		{
			URI:      uri,
			MimeType: "text/markdown",
			Text:     content,
		},
	}, nil
}

// extractDocumentID extracts document ID from URI
func extractDocumentID(uri string) (string, error) {
	// URI format: outline://documents/{id}
	prefix := "outline://documents/"
	if !strings.HasPrefix(uri, prefix) {
		return "", fmt.Errorf("invalid document URI format")
	}

	id := strings.TrimPrefix(uri, prefix)
	if id == "" {
		return "", fmt.Errorf("document ID is missing in URI")
	}

	return id, nil
}

// formatDocumentAsMarkdown formats a document as Markdown
func formatDocumentAsMarkdown(doc outline.Document) string {
	var builder strings.Builder

	// Title
	builder.WriteString(fmt.Sprintf("# %s\n\n", doc.Title))

	// Metadata
	if doc.CreatedAt != nil {
		builder.WriteString(fmt.Sprintf("**建立時間：** %s\n", doc.CreatedAt.Format("2006-01-02 15:04:05")))
	}
	if doc.UpdatedAt != nil {
		builder.WriteString(fmt.Sprintf("**更新時間：** %s\n", doc.UpdatedAt.Format("2006-01-02 15:04:05")))
	}
	if doc.CreatedBy != nil {
		builder.WriteString(fmt.Sprintf("**建立者：** %s\n", doc.CreatedBy.Name))
	}

	builder.WriteString("\n---\n\n")

	// Content
	builder.WriteString(doc.Text)

	return builder.String()
}

// provideCollectionResource provides collection resource content (document tree via collections.documents)
func (s *Server) provideCollectionResource(ctx context.Context, uri string) ([]ResourceContent, error) {
	// Parse URI to get collection ID
	id, err := extractCollectionID(uri)
	if err != nil {
		return nil, fmt.Errorf("invalid collection URI: %w", err)
	}

	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}

	// Get collection document tree from Outline API (collections.documents)
	req := &outline.GetCollectionDocumentsRequest{ID: id}
	resp, err := client.GetCollectionDocuments(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get collection documents: %w", err)
	}

	// Format as tree JSON (NavigationNode)
	content, err := formatCollectionDocumentsTreeAsJSON(resp.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to format collection: %w", err)
	}

	return []ResourceContent{
		{
			URI:      uri,
			MimeType: "application/json",
			Text:     content,
		},
	}, nil
}

// extractCollectionID extracts collection ID from URI
func extractCollectionID(uri string) (string, error) {
	// URI format: outline://collections/{id}
	prefix := "outline://collections/"
	if !strings.HasPrefix(uri, prefix) {
		return "", fmt.Errorf("invalid collection URI format")
	}

	id := strings.TrimPrefix(uri, prefix)
	if id == "" {
		return "", fmt.Errorf("collection ID is missing in URI")
	}

	return id, nil
}

// formatCollectionDocumentsTreeAsJSON formats collection document tree (NavigationNode) as JSON
func formatCollectionDocumentsTreeAsJSON(nodes []outline.NavigationNode) (string, error) {
	jsonData, err := json.MarshalIndent(nodes, "", "  ")
	if err != nil {
		return "", err
	}
	return string(jsonData), nil
}

// listDocumentResources lists all document resources
func (s *Server) listDocumentResources(ctx context.Context) ([]Resource, error) {
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}

	// Get document list from Outline API
	req := &outline.ListDocumentsRequest{
		Limit: 100, // Or use pagination to get all documents
	}

	resp, err := client.ListDocuments(ctx, req)
	if err != nil {
		return nil, err
	}

	resources := make([]Resource, 0, len(resp.Data))
	for _, doc := range resp.Data {
		resources = append(resources, Resource{
			URI:         fmt.Sprintf("outline://documents/%s", doc.ID),
			Name:        doc.Title,
			Description: fmt.Sprintf("文件：%s", doc.Title),
			MimeType:    "text/markdown",
		})
	}

	return resources, nil
}

// listCollectionResources lists all collection resources
func (s *Server) listCollectionResources(ctx context.Context) ([]Resource, error) {
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}

	// Get collection list from Outline API
	req := &outline.ListCollectionsRequest{
		Limit: 100,
	}

	resp, err := client.ListCollections(ctx, req)
	if err != nil {
		return nil, err
	}

	resources := make([]Resource, 0, len(resp.Data))
	for _, coll := range resp.Data {
		resources = append(resources, Resource{
			URI:         fmt.Sprintf("outline://collections/%s", coll.ID),
			Name:        coll.Name,
			Description: fmt.Sprintf("集合：%s", coll.Name),
			MimeType:    "application/json",
		})
	}

	return resources, nil
}

// RegisterResources registers all resources (public method)
func (s *Server) RegisterResources() {
	s.registerResources()
}

// registerResources registers all resources
func (s *Server) registerResources() {
	// Register document resources
	s.resources.Register(
		"outline://documents",
		s.provideDocumentResource,
		[]Resource{
			{
				URI:         "outline://documents/{id}",
				Name:        "Outline Document",
				Description: "Outline 知識庫中的文件資源",
				MimeType:    "text/markdown",
			},
		},
	)

	// Register collection resources
	s.resources.Register(
		"outline://collections",
		s.provideCollectionResource,
		[]Resource{
			{
				URI:         "outline://collections/{id}",
				Name:        "Outline Collection",
				Description: "Outline 知識庫中的集合資源，回傳集合文件樹（NavigationNode 樹狀 JSON）",
				MimeType:    "application/json",
			},
		},
	)
}
