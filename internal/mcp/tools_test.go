package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/circleyu/outline-mcp/internal/outline"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSearchDocumentsTool_Registered(t *testing.T) {
	server := NewServer()
	server.registerTools()

	tools := server.tools.List()
	found := false
	for _, tool := range tools {
		if tool.Name == "outline_search_documents" {
			found = true
			break
		}
	}
	assert.True(t, found, "outline_search_documents tool should be registered")
}

func TestHandleToolsCall_MissingRequiredParams(t *testing.T) {
	server := NewServer()
	server.registerTools()
	// No client set - handler should fail on missing params before calling client

	params := ToolsCallParams{
		Name:      "outline_search_documents",
		Arguments: json.RawMessage(`{}`), // empty: missing required "query"
	}
	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "tools/call",
		Params:  mustMarshal(params),
	}

	resp := server.handleToolsCall(context.Background(), req)
	require.NotNil(t, resp.Error, "expected error response for missing required params")
	assert.Equal(t, InternalError, resp.Error.Code) // handler returns fmt.Errorf, mapped to InternalError
	assert.Contains(t, resp.Error.Message, "query")
}

func TestHandleToolsCall_ClientErrorMapsToMCPError(t *testing.T) {
	// HTTP server that returns 401
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"Unauthorized","status":401}`))
	}))
	defer ts.Close()

	client := outline.NewClient(ts.URL, "test-key")
	server := NewServer()
	server.registerTools()
	server.SetOutlineClient(client)

	params := ToolsCallParams{
		Name:      "outline_search_documents",
		Arguments: json.RawMessage(`{"query":"test"}`),
	}
	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      2,
		Method:  "tools/call",
		Params:  mustMarshal(params),
	}

	resp := server.handleToolsCall(context.Background(), req)
	require.NotNil(t, resp.Error, "expected error response when API returns 401")
	assert.Equal(t, -32001, resp.Error.Code)
	assert.NotNil(t, resp.Error.Data)
	data, ok := resp.Error.Data.(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, "outline_search_documents", data["tool"])
}

func mustMarshal(v interface{}) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}
