package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"sort"

	"github.com/circleyu/outline-mcp/internal/outline"
)

// Tool represents an MCP Tool
type Tool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema map[string]interface{} `json:"inputSchema"`
}

// ToolHandler is a function that handles a tool call
type ToolHandler func(ctx context.Context, params json.RawMessage) (interface{}, error)

// ToolsRegistry manages MCP Tools
type ToolsRegistry struct {
	tools       map[string]ToolHandler
	definitions map[string]Tool
}

// NewToolsRegistry creates a new ToolsRegistry
func NewToolsRegistry() *ToolsRegistry {
	return &ToolsRegistry{
		tools:       make(map[string]ToolHandler),
		definitions: make(map[string]Tool),
	}
}

// Register registers a tool with its handler
func (r *ToolsRegistry) Register(name string, tool Tool, handler ToolHandler) {
	r.tools[name] = handler
	r.definitions[name] = tool
}

// List returns all registered tools (sorted by name for stable order)
func (r *ToolsRegistry) List() []Tool {
	tools := make([]Tool, 0, len(r.definitions))
	for _, tool := range r.definitions {
		tools = append(tools, tool)
	}
	sort.Slice(tools, func(i, j int) bool { return tools[i].Name < tools[j].Name })
	return tools
}

// Get returns a tool handler by name
func (r *ToolsRegistry) Get(name string) (ToolHandler, bool) {
	handler, ok := r.tools[name]
	return handler, ok
}

// handleToolsList handles the tools/list request
func (s *Server) handleToolsList(_ context.Context, req *JSONRPCRequest) *JSONRPCResponse {
	tools := s.tools.List()

	result := map[string]interface{}{
		"tools": tools,
	}

	return &JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result:  result,
	}
}

// ToolsCallParams represents the parameters for tools/call request
type ToolsCallParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

// handleToolsCall handles the tools/call request
func (s *Server) handleToolsCall(ctx context.Context, req *JSONRPCRequest) *JSONRPCResponse {
	var params ToolsCallParams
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

	handler, ok := s.tools.Get(params.Name)
	if !ok {
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &RPCError{
				Code:    MethodNotFound,
				Message: "Tool not found",
			},
		}
	}

	result, err := handler(ctx, params.Arguments)
	if err != nil {
		// Map Outline errors to MCP errors
		mcpError := mapOutlineErrorToMCPError(err)
		data := map[string]interface{}{"tool": params.Name}
		var apiErr *outline.APIError
		if errors.As(err, &apiErr) && apiErr.ErrorCode != "" {
			data["errorCode"] = apiErr.ErrorCode
		}
		mcpError.Data = data
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   mcpError,
		}
	}

	// Format result as MCP content
	resultText, err := json.Marshal(result)
	if err != nil {
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &RPCError{
				Code:    InternalError,
				Message: "Failed to marshal result",
			},
		}
	}

	return &JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result: map[string]interface{}{
			"content": []map[string]interface{}{
				{
					"type": "text",
					"text": string(resultText),
				},
			},
		},
	}
}
