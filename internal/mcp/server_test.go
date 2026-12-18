package mcp

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pintodo/internal/storage"
)

func TestMCPStdioCreateListCompleteAndNotify(t *testing.T) {
	dataPath := filepath.Join(t.TempDir(), "data.json")
	st := storage.NewStore()
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)

	mutateCalls := 0
	srv := NewServer(dataPath, st, func() time.Time { return now }, func() { mutateCalls++ })

	input := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"create_task","arguments":{"title":"通过 MCP 添加的待办","priority":"high","linkTarget":"https://github.com/pythonzm/todo"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"list_tasks","arguments":{"query":"MCP"}}}`,
	}, "\n") + "\n"

	var out bytes.Buffer
	if err := srv.Serve(strings.NewReader(input), &out); err != nil {
		t.Fatalf("Serve failed: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 4 {
		t.Fatalf("expected 4 JSON-RPC responses (notification ignored), got %d:\n%s", len(lines), out.String())
	}
	if mutateCalls != 1 {
		t.Fatalf("expected onMutate called once, got %d", mutateCalls)
	}

	var listResp rpcResponse
	if err := json.Unmarshal([]byte(lines[3]), &listResp); err != nil {
		t.Fatalf("unmarshal response 4: %v", err)
	}
	if listResp.Error != nil {
		t.Fatalf("unexpected RPC error: %+v", listResp.Error)
	}
	rawStr := string(lines[3])
	if !strings.Contains(rawStr, "通过 MCP 添加的待办") {
		t.Fatalf("expected created task in list_tasks response, got: %s", rawStr)
	}
}
