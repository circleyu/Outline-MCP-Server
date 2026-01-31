package e2e

import (
	"bufio"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMCPE2E(t *testing.T) {
	// Build executable from module root (test runs from package dir test/e2e)
	moduleRoot := filepath.Join("..", "..")
	cmd := exec.Command("go", "build", "-o", "/tmp/outline-mcp-server", "./cmd/server")
	cmd.Dir = moduleRoot
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to build server: %v", err)
	}

	// Start server
	serverCmd := exec.Command("/tmp/outline-mcp-server")
	serverCmd.Env = []string{
		"OUTLINE_BASE_URL=https://app.getoutline.com",
		"OUTLINE_API_KEY=test-key",
		"LOG_LEVEL=error",
	}

	stdin, err := serverCmd.StdinPipe()
	if err != nil {
		t.Fatalf("failed to create stdin pipe: %v", err)
	}

	stdout, err := serverCmd.StdoutPipe()
	if err != nil {
		t.Fatalf("failed to create stdout pipe: %v", err)
	}

	if err := serverCmd.Start(); err != nil {
		t.Fatalf("failed to start server: %v", err)
	}
	defer serverCmd.Process.Kill()

	// Send initialize request
	initReq := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params": map[string]interface{}{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]interface{}{},
			"clientInfo": map[string]interface{}{
				"name":    "test-client",
				"version": "1.0.0",
			},
		},
	}

	reqJSON, _ := json.Marshal(initReq)
	stdin.Write(append(reqJSON, '\n'))

	// Read response
	scanner := bufio.NewScanner(stdout)
	if scanner.Scan() {
		var response map[string]interface{}
		if err := json.Unmarshal(scanner.Bytes(), &response); err != nil {
			t.Fatalf("failed to parse response: %v", err)
		}

		assert.Equal(t, "2.0", response["jsonrpc"])
		assert.Equal(t, float64(1), response["id"])
		assert.NotNil(t, response["result"])
	}
}
