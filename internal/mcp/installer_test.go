package mcp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestMCPInstallerPreservesExistingKeysAndBacksUp(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	appData := filepath.Join(root, "appdata")
	exe := filepath.Join(root, "apps", "PinTodo.exe")

	env := ClientEnv{
		HomeDir: home,
		AppData: appData,
		ExePath: exe,
	}

	// Seed Claude Code config with existing keys and another MCP server.
	claudeCfg := filepath.Join(home, ".claude.json")
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	seed := `{
  "theme": "dark",
  "mcpServers": {
    "other": { "command": "npx", "args": ["-y", "other-mcp"] }
  }
}`
	if err := os.WriteFile(claudeCfg, []byte(seed), 0o600); err != nil {
		t.Fatal(err)
	}

	// Also create Cursor folder (without mcp.json yet) to verify detection.
	if err := os.MkdirAll(filepath.Join(home, ".cursor"), 0o755); err != nil {
		t.Fatal(err)
	}

	statuses := DetectClients(env)
	if len(statuses) != 4 {
		t.Fatalf("expected 4 client statuses, got %d", len(statuses))
	}
	var claudeStatus, cursorStatus ClientStatus
	for _, st := range statuses {
		if st.ID == ClientClaudeCode {
			claudeStatus = st
		}
		if st.ID == ClientCursor {
			cursorStatus = st
		}
	}
	if !claudeStatus.Detected || claudeStatus.Installed {
		t.Fatalf("unexpected initial Claude Code status: %+v", claudeStatus)
	}
	if !cursorStatus.Detected || cursorStatus.Installed {
		t.Fatalf("unexpected initial Cursor status: %+v", cursorStatus)
	}

	// Install into Claude Code (existing config) and Cursor (new file).
	st, err := InstallClient(env, ClientClaudeCode)
	if err != nil || !st.Installed || st.NeedsUpdate {
		t.Fatalf("InstallClient(claude-code) failed: %+v err=%v", st, err)
	}
	if _, err := os.Stat(claudeCfg + ".bak"); err != nil {
		t.Fatalf("expected .bak backup created for existing config: %v", err)
	}

	raw, err := os.ReadFile(claudeCfg)
	if err != nil {
		t.Fatal(err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed["theme"] != "dark" {
		t.Fatalf("existing top-level key 'theme' was lost: %+v", parsed)
	}
	servers := parsed["mcpServers"].(map[string]any)
	if _, ok := servers["other"]; !ok {
		t.Fatalf("existing 'other' mcp server was lost")
	}
	pinEntry := servers[ServerName].(map[string]any)
	if pinEntry["command"] != exe {
		t.Fatalf("expected command %q, got %v", exe, pinEntry["command"])
	}

	// Moving exe path should flag NeedsUpdate on DetectClients.
	movedEnv := env
	movedEnv.ExePath = filepath.Join(root, "apps-v2", "PinTodo.exe")
	for _, s := range DetectClients(movedEnv) {
		if s.ID == ClientClaudeCode && (!s.Installed || !s.NeedsUpdate) {
			t.Fatalf("expected NeedsUpdate=true after exe moved, got %+v", s)
		}
	}

	// Install into Cursor (empty/non-existent file).
	if stCursor, err := InstallClient(env, ClientCursor); err != nil || !stCursor.Installed {
		t.Fatalf("InstallClient(cursor) failed: %+v err=%v", stCursor, err)
	}

	// Uninstall from Claude Code must keep 'other' server and 'theme' intact.
	unSt, err := UninstallClient(env, ClientClaudeCode)
	if err != nil || unSt.Installed {
		t.Fatalf("UninstallClient(claude-code) failed: %+v err=%v", unSt, err)
	}
	raw, _ = os.ReadFile(claudeCfg)
	parsed = nil
	_ = json.Unmarshal(raw, &parsed)
	servers = parsed["mcpServers"].(map[string]any)
	if _, exists := servers[ServerName]; exists {
		t.Fatalf("expected pintodo entry removed after uninstall")
	}
	if _, exists := servers["other"]; !exists {
		t.Fatalf("expected 'other' entry preserved after uninstall")
	}
}

func TestMCPInstallerRefusesCorruptJSON(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	_ = os.MkdirAll(home, 0o755)
	corrupt := filepath.Join(home, ".claude.json")
	_ = os.WriteFile(corrupt, []byte("{ invalid json"), 0o600)

	env := ClientEnv{HomeDir: home, AppData: root, ExePath: filepath.Join(root, "PinTodo.exe")}
	if _, err := InstallClient(env, ClientClaudeCode); err == nil {
		t.Fatalf("expected error when target JSON is malformed")
	}
	// Ensure original file was not overwritten.
	after, _ := os.ReadFile(corrupt)
	if string(after) != "{ invalid json" {
		t.Fatalf("corrupt config file must not be modified on error")
	}
}
