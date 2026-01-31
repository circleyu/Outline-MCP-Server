package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/circleyu/outline-mcp/internal/logger"
)

// Resource represents an MCP Resource
type Resource struct {
	URI         string `json:"uri"`
	Name        string `json:"name"`
	Description string `json:"description"`
	MimeType    string `json:"mimeType,omitempty"`
}

// ResourceContent represents the content of a resource
type ResourceContent struct {
	URI      string `json:"uri"`
	MimeType string `json:"mimeType"`
	Text     string `json:"text,omitempty"`
	Blob     string `json:"blob,omitempty"`
}

// ResourceProvider is a function that provides resource content
type ResourceProvider func(ctx context.Context, uri string) ([]ResourceContent, error)

// ResourcesManager manages MCP Resources
type ResourcesManager struct {
	providers map[string]ResourceProvider
	resources []Resource
}

// NewResourcesManager creates a new ResourcesManager
func NewResourcesManager() *ResourcesManager {
	return &ResourcesManager{
		providers: make(map[string]ResourceProvider),
		resources: make([]Resource, 0),
	}
}

// Register registers a resource provider
func (r *ResourcesManager) Register(prefix string, provider ResourceProvider, resources []Resource) {
	r.providers[prefix] = provider
	r.resources = append(r.resources, resources...)
}

// List returns all registered resources
func (r *ResourcesManager) List() []Resource {
	return r.resources
}

// Read reads a resource by URI
func (r *ResourcesManager) Read(ctx context.Context, uri string) ([]ResourceContent, error) {
	// Extract prefix from URI
	prefix := extractPrefix(uri)

	provider, ok := r.providers[prefix]
	if !ok {
		return nil, fmt.Errorf("no provider found for URI prefix: %s", prefix)
	}

	return provider(ctx, uri)
}

// extractPrefix extracts the prefix from a URI
func extractPrefix(uri string) string {
	parts := strings.Split(uri, "://")
	if len(parts) < 2 {
		return ""
	}
	scheme := parts[0]
	path := parts[1]
	pathParts := strings.Split(path, "/")
	if len(pathParts) > 0 {
		return fmt.Sprintf("%s://%s", scheme, pathParts[0])
	}
	return scheme + "://"
}

// handleResourcesList handles the resources/list request
func (s *Server) handleResourcesList(ctx context.Context, req *JSONRPCRequest) *JSONRPCResponse {
	// Get document resources
	docResources, err := s.listDocumentResources(ctx)
	if err != nil {
		if l := logger.GetLogger(); l != nil {
			l.WithError(err).Warn("failed to list document resources")
		}
	}

	// Get collection resources
	collResources, err := s.listCollectionResources(ctx)
	if err != nil {
		if l := logger.GetLogger(); l != nil {
			l.WithError(err).Warn("failed to list collection resources")
		}
	}

	// Merge resource lists
	allResources := append(docResources, collResources...)

	result := map[string]interface{}{
		"resources": allResources,
	}

	return &JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result:  result,
	}
}

// ResourcesReadParams represents the parameters for resources/read request
type ResourcesReadParams struct {
	URI string `json:"uri"`
}

// handleResourcesRead handles the resources/read request
func (s *Server) handleResourcesRead(ctx context.Context, req *JSONRPCRequest) *JSONRPCResponse {
	var params ResourcesReadParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &RPCError{
				Code:    InvalidParams,
				Message: "Invalid params",
			},
		}
	}

	contents, err := s.resources.Read(ctx, params.URI)
	if err != nil {
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &RPCError{
				Code:    InternalError,
				Message: err.Error(),
			},
		}
	}

	return &JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result: map[string]interface{}{
			"contents": contents,
		},
	}
}
