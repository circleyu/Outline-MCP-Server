package mcp

import (
	"context"
	"encoding/json"
	"io"

	"github.com/circleyu/outline-mcp/internal/outline"
)

// Server represents the MCP Server
type Server struct {
	tools        *ToolsRegistry
	resources    *ResourcesManager
	prompts      *PromptsRegistry
	outlineClient *outline.Client
}

// NewServer creates a new MCP Server instance
func NewServer() *Server {
	return &Server{
		tools:     NewToolsRegistry(),
		resources: NewResourcesManager(),
		prompts:   NewPromptsRegistry(),
	}
}

// Run starts the MCP Server and processes requests from stdin.
// It returns when ctx is cancelled (e.g. graceful shutdown) or on I/O error.
func (s *Server) Run(ctx context.Context, input io.Reader, output io.Writer) error {
	decoder := json.NewDecoder(input)
	encoder := json.NewEncoder(output)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		var request JSONRPCRequest
		if err := decoder.Decode(&request); err != nil {
			if err == io.EOF {
				break
			}
			return err
		}

		response := s.handleRequest(ctx, &request)

		if err := encoder.Encode(response); err != nil {
			return err
		}
	}

	return nil
}

// handleRequest routes the request to the appropriate handler
func (s *Server) handleRequest(ctx context.Context, req *JSONRPCRequest) *JSONRPCResponse {
	// Validate JSON-RPC version
	if req.JSONRPC != "2.0" {
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &RPCError{
				Code:    InvalidRequest,
				Message: "Invalid JSON-RPC version",
			},
		}
	}

	// Route to the appropriate handler
	switch req.Method {
	case "initialize":
		return s.handleInitialize(ctx, req)
	case "tools/list":
		return s.handleToolsList(ctx, req)
	case "tools/call":
		return s.handleToolsCall(ctx, req)
	case "resources/list":
		return s.handleResourcesList(ctx, req)
	case "resources/read":
		return s.handleResourcesRead(ctx, req)
	default:
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &RPCError{
				Code:    MethodNotFound,
				Message: "Method not found",
			},
		}
	}
}
