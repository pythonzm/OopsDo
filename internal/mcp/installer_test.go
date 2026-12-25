package mcp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func findStatus(t *testing.T, statuses []ClientStatus, id ClientID) ClientStatus {
	t.Helper()
	for _, st := range statuses {
		if st.ID == id {
			return st
		}
	}
	t.Fatalf("status for client %q not found", id)
	return ClientStatus{}
}

func TestMCPInstallerPreservesExistingKeysAndBacksUp(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	appData := filepath.Join(root, "appdata")
	exe := filepath.Join(root, "apps", "OopsDo.exe")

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
	if len(statuses) != len(clientSpecs) {
		t.Fatalf("expected %d client statuses, got %d", len(clientSpecs), len(statuses))
	}
	claudeStatus := findStatus(t, statuses, ClientClaudeCode)
	cursorStatus := findStatus(t, statuses, ClientCursor)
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
	movedEnv.ExePath = filepath.Join(root, "apps-v2", "OopsDo.exe")
	movedClaude := findStatus(t, DetectClients(movedEnv), ClientClaudeCode)
	if !movedClaude.Installed || !movedClaude.NeedsUpdate {
		t.Fatalf("expected NeedsUpdate=true after exe moved, got %+v", movedClaude)
	}

	// Install into Cursor (empty/non-existent file).
	if stCursor, err := InstallClient(env, ClientCursor); err != nil || !stCursor.Installed {
		t.Fatalf("InstallClient(cursor) failed: %+v err=%v", stCursor, err)
	}

	// Uninstall from Claude Code must keep 'other' server and 'theme' intact.
	unSt, err := UninstallClient(env, ClientClaudeCode)
	if err != nil || unSt.Installed || !unSt.Detected {
		t.Fatalf("UninstallClient(claude-code) failed: %+v err=%v", unSt, err)
	}
	raw, _ = os.ReadFile(claudeCfg)
	parsed = nil
	_ = json.Unmarshal(raw, &parsed)
	servers = parsed["mcpServers"].(map[string]any)
	if _, exists := servers[ServerName]; exists {
		t.Fatalf("expected oopsdo entry removed after uninstall")
	}
	if _, exists := servers["other"]; !exists {
		t.Fatalf("expected 'other' entry preserved after uninstall")
	}
}

func TestMCPInstallerCodexTOMLLifecycle(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	codexDir := filepath.Join(home, ".codex")
	codexCfg := filepath.Join(codexDir, "config.toml")
	winExe := `C:\Program Files\OopsDo\OopsDo.exe`
	winExeMoved := `D:\Apps\OopsDo\OopsDo.exe`

	if err := os.MkdirAll(codexDir, 0o755); err != nil {
		t.Fatal(err)
	}
	seed := `# Codex user config
model = "gpt-5-codex"

[mcp_servers.other]
command = "npx"
args = ["-y", "other-mcp"]
`
	if err := os.WriteFile(codexCfg, []byte(seed), 0o600); err != nil {
		t.Fatal(err)
	}

	env := ClientEnv{HomeDir: home, AppData: filepath.Join(root, "appdata"), ExePath: winExe}
	st := findStatus(t, DetectClients(env), ClientCodex)
	if !st.Detected || st.Installed {
		t.Fatalf("unexpected initial Codex status: %+v", st)
	}

	if inst, err := InstallClient(env, ClientCodex); err != nil || !inst.Installed || inst.NeedsUpdate {
		t.Fatalf("InstallClient(codex) failed: %+v err=%v", inst, err)
	}
	if _, err := os.Stat(codexCfg + ".bak"); err != nil {
		t.Fatalf("expected .bak backup for codex config.toml: %v", err)
	}

	afterInstall, err := os.ReadFile(codexCfg)
	if err != nil {
		t.Fatal(err)
	}
	content := string(afterInstall)
	if !strings.Contains(content, `# Codex user config`) || !strings.Contains(content, `model = "gpt-5-codex"`) || !strings.Contains(content, `[mcp_servers.other]`) {
		t.Fatalf("existing Codex TOML content lost:\n%s", content)
	}
	if !strings.Contains(content, `[mcp_servers.oopsdo]`) || !strings.Contains(content, `command = "C:\\Program Files\\OopsDo\\OopsDo.exe"`) {
		t.Fatalf("expected escaped Windows path in Codex TOML:\n%s", content)
	}

	// Verify detect recognizes installed path matches.
	if check := findStatus(t, DetectClients(env), ClientCodex); !check.Installed || check.NeedsUpdate {
		t.Fatalf("expected Codex installed without update needed, got %+v", check)
	}

	// Verify moved executable flags NeedsUpdate and reinstall updates in place (no duplicate section).
	movedEnv := env
	movedEnv.ExePath = winExeMoved
	if check := findStatus(t, DetectClients(movedEnv), ClientCodex); !check.Installed || !check.NeedsUpdate {
		t.Fatalf("expected Codex NeedsUpdate=true after move, got %+v", check)
	}
	if _, err := InstallClient(movedEnv, ClientCodex); err != nil {
		t.Fatalf("re-install codex failed: %v", err)
	}
	afterUpdateBytes, _ := os.ReadFile(codexCfg)
	afterUpdate := string(afterUpdateBytes)
	if strings.Count(afterUpdate, "[mcp_servers.oopsdo]") != 1 {
		t.Fatalf("expected single [mcp_servers.oopsdo] section after update:\n%s", afterUpdate)
	}
	if !strings.Contains(afterUpdate, `command = "D:\\Apps\\OopsDo\\OopsDo.exe"`) {
		t.Fatalf("expected updated command path:\n%s", afterUpdate)
	}

	// Add an oopsdo subtable and ensure uninstall removes both oopsdo and its subtable.
	withSub := afterUpdate + "\n[mcp_servers.oopsdo.env]\nFOO = \"bar\"\n"
	if err := os.WriteFile(codexCfg, []byte(withSub), 0o600); err != nil {
		t.Fatal(err)
	}
	unSt, err := UninstallClient(movedEnv, ClientCodex)
	if err != nil || unSt.Installed || !unSt.Detected {
		t.Fatalf("UninstallClient(codex) failed: %+v err=%v", unSt, err)
	}
	afterUninstallBytes, _ := os.ReadFile(codexCfg)
	afterUninstall := string(afterUninstallBytes)
	if strings.Contains(afterUninstall, "oopsdo") {
		t.Fatalf("expected oopsdo section and subtable removed:\n%s", afterUninstall)
	}
	if !strings.Contains(afterUninstall, `[mcp_servers.other]`) || !strings.Contains(afterUninstall, `model = "gpt-5-codex"`) {
		t.Fatalf("expected existing Codex config preserved after uninstall:\n%s", afterUninstall)
	}
}

func TestMCPInstallerAntigravityAndGeminiCLIIsolation(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	exe := filepath.Join(root, "OopsDo")
	env := ClientEnv{HomeDir: home, AppData: filepath.Join(root, "appdata"), ExePath: exe}

	// Antigravity CLI layout (~/.gemini/antigravity-cli + ~/.gemini/config) should NOT detect Gemini CLI.
	if err := os.MkdirAll(filepath.Join(home, ".gemini", "antigravity-cli"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(home, ".gemini", "config"), 0o755); err != nil {
		t.Fatal(err)
	}

	statuses := DetectClients(env)
	agy := findStatus(t, statuses, ClientAntigravity)
	gem := findStatus(t, statuses, ClientGeminiCLI)
	wantAgyCfg := filepath.Join(home, ".gemini", "config", "mcp_config.json")
	if !agy.Detected || agy.ConfigPath != wantAgyCfg {
		t.Fatalf("expected Antigravity detected at %q, got %+v", wantAgyCfg, agy)
	}
	if gem.Detected {
		t.Fatalf("Gemini CLI must not be detected without ~/.gemini/settings.json, got %+v", gem)
	}

	// Creating ~/.gemini/settings.json should detect Gemini CLI.
	gemCfg := filepath.Join(home, ".gemini", "settings.json")
	if err := os.WriteFile(gemCfg, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if gem2 := findStatus(t, DetectClients(env), ClientGeminiCLI); !gem2.Detected {
		t.Fatalf("expected Gemini CLI detected once settings.json exists, got %+v", gem2)
	}

	// Test legacy desktop path fallback (~/.gemini/antigravity without ~/.gemini/config).
	root2 := t.TempDir()
	home2 := filepath.Join(root2, "home")
	if err := os.MkdirAll(filepath.Join(home2, ".gemini", "antigravity"), 0o755); err != nil {
		t.Fatal(err)
	}
	env2 := ClientEnv{HomeDir: home2, AppData: filepath.Join(root2, "appdata"), ExePath: exe}
	agy2 := findStatus(t, DetectClients(env2), ClientAntigravity)
	wantLegacy := filepath.Join(home2, ".gemini", "antigravity", "mcp_config.json")
	if !agy2.Detected || agy2.ConfigPath != wantLegacy {
		t.Fatalf("expected Antigravity legacy fallback %q, got %+v", wantLegacy, agy2)
	}
}

func TestMCPInstallerVSCodeAndOpenCodeFormats(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	appData := filepath.Join(root, "appdata")
	exe := filepath.Join(root, "OopsDo.exe")
	movedExe := filepath.Join(root, "v2", "OopsDo.exe")
	env := ClientEnv{HomeDir: home, AppData: appData, ExePath: exe}

	// VS Code uses "servers" key with "type": "stdio".
	vsDir := filepath.Join(appData, "Code", "User")
	if err := os.MkdirAll(vsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	vsCfg := filepath.Join(vsDir, "mcp.json")
	if err := os.WriteFile(vsCfg, []byte(`{"servers":{"other":{"type":"stdio","command":"npx"}}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	// OpenCode uses "mcp" key with "type": "local", "command": [exe, "--mcp"], "enabled": true.
	ocDir := filepath.Join(home, ".config", "opencode")
	if err := os.MkdirAll(ocDir, 0o755); err != nil {
		t.Fatal(err)
	}
	ocCfg := filepath.Join(ocDir, "opencode.json")
	if err := os.WriteFile(ocCfg, []byte(`{"$schema":"https://opencode.ai/config.json","mcp":{"other":{"type":"local","command":["npx"],"enabled":true}}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := InstallClient(env, ClientVSCode); err != nil {
		t.Fatalf("InstallClient(vscode) failed: %v", err)
	}
	if _, err := InstallClient(env, ClientOpenCode); err != nil {
		t.Fatalf("InstallClient(opencode) failed: %v", err)
	}

	// Inspect VS Code written schema.
	var vsDoc map[string]any
	rawVS, _ := os.ReadFile(vsCfg)
	_ = json.Unmarshal(rawVS, &vsDoc)
	vsServers := vsDoc["servers"].(map[string]any)
	vsOops := vsServers[ServerName].(map[string]any)
	if vsOops["type"] != "stdio" || vsOops["command"] != exe {
		t.Fatalf("unexpected VS Code entry: %+v", vsOops)
	}
	if _, ok := vsServers["other"]; !ok {
		t.Fatalf("VS Code sibling server 'other' lost")
	}

	// Inspect OpenCode written schema.
	var ocDoc map[string]any
	rawOC, _ := os.ReadFile(ocCfg)
	_ = json.Unmarshal(rawOC, &ocDoc)
	ocMCP := ocDoc["mcp"].(map[string]any)
	ocOops := ocMCP[ServerName].(map[string]any)
	cmdArr := ocOops["command"].([]any)
	if ocOops["type"] != "local" || ocOops["enabled"] != true || len(cmdArr) != 2 || cmdArr[0] != exe || cmdArr[1] != "--mcp" {
		t.Fatalf("unexpected OpenCode entry: %+v", ocOops)
	}
	if _, ok := ocMCP["other"]; !ok {
		t.Fatalf("OpenCode sibling server 'other' lost")
	}

	// Moved exe should trigger NeedsUpdate for both.
	movedEnv := env
	movedEnv.ExePath = movedExe
	movedStatuses := DetectClients(movedEnv)
	if st := findStatus(t, movedStatuses, ClientVSCode); !st.Installed || !st.NeedsUpdate {
		t.Fatalf("expected VS Code NeedsUpdate=true, got %+v", st)
	}
	if st := findStatus(t, movedStatuses, ClientOpenCode); !st.Installed || !st.NeedsUpdate {
		t.Fatalf("expected OpenCode NeedsUpdate=true, got %+v", st)
	}

	// Uninstall preserves sibling entries.
	if _, err := UninstallClient(env, ClientVSCode); err != nil {
		t.Fatalf("UninstallClient(vscode) failed: %v", err)
	}
	if _, err := UninstallClient(env, ClientOpenCode); err != nil {
		t.Fatalf("UninstallClient(opencode) failed: %v", err)
	}
	rawVS, _ = os.ReadFile(vsCfg)
	vsDoc = nil
	_ = json.Unmarshal(rawVS, &vsDoc)
	if _, exists := vsDoc["servers"].(map[string]any)[ServerName]; exists {
		t.Fatalf("expected VS Code oopsdo removed")
	}
	if _, exists := vsDoc["servers"].(map[string]any)["other"]; !exists {
		t.Fatalf("expected VS Code other preserved")
	}
	rawOC, _ = os.ReadFile(ocCfg)
	ocDoc = nil
	_ = json.Unmarshal(rawOC, &ocDoc)
	if _, exists := ocDoc["mcp"].(map[string]any)[ServerName]; exists {
		t.Fatalf("expected OpenCode oopsdo removed")
	}
	if _, exists := ocDoc["mcp"].(map[string]any)["other"]; !exists {
		t.Fatalf("expected OpenCode other preserved")
	}
}

func TestMCPInstallerDomesticClients(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	appData := filepath.Join(root, "appdata")
	exe := filepath.Join(root, "OopsDo.exe")
	env := ClientEnv{HomeDir: home, AppData: appData, ExePath: exe}

	cases := []struct {
		id       ClientID
		mkdir    string
		wantFile string
	}{
		{ClientTraeCN, filepath.Join(appData, "Trae CN"), filepath.Join(appData, "Trae CN", "User", "mcp.json")},
		{ClientQoder, filepath.Join(home, ".qoder"), filepath.Join(home, ".qoder", "settings.json")},
		{ClientQwenCode, filepath.Join(home, ".qwen"), filepath.Join(home, ".qwen", "settings.json")},
		{ClientCodeBuddy, filepath.Join(home, ".codebuddy"), filepath.Join(home, ".codebuddy", ".mcp.json")},
		{ClientKimiCode, filepath.Join(home, ".kimi-code"), filepath.Join(home, ".kimi-code", "mcp.json")},
	}

	for _, tc := range cases {
		if err := os.MkdirAll(tc.mkdir, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	statuses := DetectClients(env)
	for _, tc := range cases {
		st := findStatus(t, statuses, tc.id)
		if !st.Detected || st.ConfigPath != tc.wantFile {
			t.Fatalf("%s: expected detected at %q, got %+v", tc.id, tc.wantFile, st)
		}
		inst, err := InstallClient(env, tc.id)
		if err != nil || !inst.Installed || inst.ConfigPath != tc.wantFile {
			t.Fatalf("%s: InstallClient failed: %+v err=%v", tc.id, inst, err)
		}
		if _, err := os.Stat(tc.wantFile); err != nil {
			t.Fatalf("%s: expected config written at %q: %v", tc.id, tc.wantFile, err)
		}
	}
}

func TestMCPInstallerRefusesCorruptJSON(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	_ = os.MkdirAll(home, 0o755)
	corrupt := filepath.Join(home, ".claude.json")
	_ = os.WriteFile(corrupt, []byte("{ invalid json"), 0o600)

	env := ClientEnv{HomeDir: home, AppData: root, ExePath: filepath.Join(root, "OopsDo.exe")}
	if _, err := InstallClient(env, ClientClaudeCode); err == nil {
		t.Fatalf("expected error when target JSON is malformed")
	}
	// Ensure original file was not overwritten.
	after, _ := os.ReadFile(corrupt)
	if string(after) != "{ invalid json" {
		t.Fatalf("corrupt config file must not be modified on error")
	}
}
