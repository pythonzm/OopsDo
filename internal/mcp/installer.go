package mcp

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"pintodo/internal/storage"
)

type ClientID string

const (
	ClientClaudeCode    ClientID = "claude-code"
	ClientClaudeDesktop ClientID = "claude-desktop"
	ClientCursor        ClientID = "cursor"
	ClientWindsurf      ClientID = "windsurf"
)

type ClientStatus struct {
	ID          ClientID `json:"id"`
	Name        string   `json:"name"`
	ConfigPath  string   `json:"configPath"`
	Detected    bool     `json:"detected"`
	Installed   bool     `json:"installed"`
	NeedsUpdate bool     `json:"needsUpdate"`
}

type ClientEnv struct {
	HomeDir string
	AppData string
	ExePath string
}

func DefaultClientEnv() ClientEnv {
	home, _ := os.UserHomeDir()
	appData := os.Getenv("APPDATA")
	if appData == "" {
		appData, _ = os.UserConfigDir()
	}
	exe, _ := os.Executable()
	if abs, err := filepath.Abs(exe); err == nil {
		exe = abs
	}
	return ClientEnv{
		HomeDir: home,
		AppData: appData,
		ExePath: exe,
	}
}

type clientSpec struct {
	id         ClientID
	name       string
	configPath func(env ClientEnv) string
	detectDir  func(env ClientEnv) string
}

var clientSpecs = []clientSpec{
	{
		id:   ClientClaudeCode,
		name: "Claude Code",
		configPath: func(env ClientEnv) string {
			if env.HomeDir == "" {
				return ""
			}
			return filepath.Join(env.HomeDir, ".claude.json")
		},
		detectDir: func(env ClientEnv) string {
			if env.HomeDir == "" {
				return ""
			}
			return filepath.Join(env.HomeDir, ".claude")
		},
	},
	{
		id:   ClientClaudeDesktop,
		name: "Claude Desktop",
		configPath: func(env ClientEnv) string {
			if env.AppData == "" {
				return ""
			}
			return filepath.Join(env.AppData, "Claude", "claude_desktop_config.json")
		},
		detectDir: func(env ClientEnv) string {
			if env.AppData == "" {
				return ""
			}
			return filepath.Join(env.AppData, "Claude")
		},
	},
	{
		id:   ClientCursor,
		name: "Cursor",
		configPath: func(env ClientEnv) string {
			if env.HomeDir == "" {
				return ""
			}
			return filepath.Join(env.HomeDir, ".cursor", "mcp.json")
		},
		detectDir: func(env ClientEnv) string {
			if env.HomeDir == "" {
				return ""
			}
			return filepath.Join(env.HomeDir, ".cursor")
		},
	},
	{
		id:   ClientWindsurf,
		name: "Windsurf",
		configPath: func(env ClientEnv) string {
			if env.HomeDir == "" {
				return ""
			}
			return filepath.Join(env.HomeDir, ".codeium", "windsurf", "mcp_config.json")
		},
		detectDir: func(env ClientEnv) string {
			if env.HomeDir == "" {
				return ""
			}
			return filepath.Join(env.HomeDir, ".codeium", "windsurf")
		},
	},
}

func findSpec(id ClientID) (clientSpec, bool) {
	for _, sp := range clientSpecs {
		if sp.id == id {
			return sp, true
		}
	}
	return clientSpec{}, false
}

func DetectClients(env ClientEnv) []ClientStatus {
	out := make([]ClientStatus, 0, len(clientSpecs))
	for _, sp := range clientSpecs {
		cfgPath := sp.configPath(env)
		detectDir := sp.detectDir(env)

		fileExists := cfgPath != "" && storage.FileExists(cfgPath)
		dirExists := false
		if detectDir != "" {
			if info, err := os.Stat(detectDir); err == nil && info.IsDir() {
				dirExists = true
			}
		}

		installed, needsUpdate := inspectPinTodoEntry(cfgPath, env.ExePath)
		out = append(out, ClientStatus{
			ID:          sp.id,
			Name:        sp.name,
			ConfigPath:  cfgPath,
			Detected:    fileExists || dirExists,
			Installed:   installed,
			NeedsUpdate: needsUpdate,
		})
	}
	return out
}

func InstallClient(env ClientEnv, id ClientID) (ClientStatus, error) {
	sp, ok := findSpec(id)
	if !ok {
		return ClientStatus{}, fmt.Errorf("unknown MCP client: %s", id)
	}
	if strings.TrimSpace(env.ExePath) == "" {
		return ClientStatus{}, errors.New("cannot resolve PinTodo executable path")
	}
	cfgPath := sp.configPath(env)
	if cfgPath == "" {
		return ClientStatus{}, fmt.Errorf("cannot resolve config path for %s", sp.name)
	}

	root, err := loadConfigObject(cfgPath)
	if err != nil {
		return ClientStatus{}, err
	}

	servers, err := ensureServersMap(root)
	if err != nil {
		return ClientStatus{}, err
	}
	servers[ServerName] = map[string]any{
		"command": env.ExePath,
		"args":    []string{"--mcp"},
	}
	root["mcpServers"] = servers

	if err := storage.WriteJSONAtomic(cfgPath, root, true); err != nil {
		return ClientStatus{}, fmt.Errorf("write %s config: %w", sp.name, err)
	}
	return ClientStatus{
		ID:          sp.id,
		Name:        sp.name,
		ConfigPath:  cfgPath,
		Detected:    true,
		Installed:   true,
		NeedsUpdate: false,
	}, nil
}

func UninstallClient(env ClientEnv, id ClientID) (ClientStatus, error) {
	sp, ok := findSpec(id)
	if !ok {
		return ClientStatus{}, fmt.Errorf("unknown MCP client: %s", id)
	}
	cfgPath := sp.configPath(env)
	if cfgPath == "" {
		return ClientStatus{}, fmt.Errorf("cannot resolve config path for %s", sp.name)
	}

	if !storage.FileExists(cfgPath) {
		return ClientStatus{
			ID:         sp.id,
			Name:       sp.name,
			ConfigPath: cfgPath,
			Detected:   false,
			Installed:  false,
		}, nil
	}

	root, err := loadConfigObject(cfgPath)
	if err != nil {
		return ClientStatus{}, err
	}
	if rawServers, exists := root["mcpServers"]; exists && rawServers != nil {
		if servers, ok := rawServers.(map[string]any); ok {
			delete(servers, ServerName)
			root["mcpServers"] = servers
		}
	}
	if err := storage.WriteJSONAtomic(cfgPath, root, true); err != nil {
		return ClientStatus{}, fmt.Errorf("write %s config: %w", sp.name, err)
	}
	return ClientStatus{
		ID:         sp.id,
		Name:       sp.name,
		ConfigPath: cfgPath,
		Detected:   true,
		Installed:  false,
	}, nil
}

func ConfigSnippet(exePath string) string {
	if strings.TrimSpace(exePath) == "" {
		if runtime.GOOS == "darwin" {
			exePath = "/Applications/PinTodo.app/Contents/MacOS/PinTodo"
		} else {
			exePath = `C:\Apps\PinTodo\PinTodo.exe`
		}
	}
	doc := map[string]any{
		"mcpServers": map[string]any{
			ServerName: map[string]any{
				"command": exePath,
				"args":    []string{"--mcp"},
			},
		},
	}
	b, _ := json.MarshalIndent(doc, "", "  ")
	return string(b)
}

func loadConfigObject(cfgPath string) (map[string]any, error) {
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return map[string]any{}, nil
		}
		return nil, fmt.Errorf("read config %s: %w", cfgPath, err)
	}
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return map[string]any{}, nil
	}
	var root map[string]any
	if err := json.Unmarshal([]byte(trimmed), &root); err != nil {
		return nil, fmt.Errorf("配置文件不是合法 JSON (%s): %w", filepath.Base(cfgPath), err)
	}
	if root == nil {
		return map[string]any{}, nil
	}
	return root, nil
}

func ensureServersMap(root map[string]any) (map[string]any, error) {
	raw, exists := root["mcpServers"]
	if !exists || raw == nil {
		return map[string]any{}, nil
	}
	servers, ok := raw.(map[string]any)
	if !ok {
		return nil, errors.New("mcpServers field in config is not a JSON object")
	}
	return servers, nil
}

func inspectPinTodoEntry(cfgPath, expectedExe string) (installed bool, needsUpdate bool) {
	if cfgPath == "" || !storage.FileExists(cfgPath) {
		return false, false
	}
	root, err := loadConfigObject(cfgPath)
	if err != nil {
		return false, false
	}
	rawServers, ok := root["mcpServers"].(map[string]any)
	if !ok {
		return false, false
	}
	entry, ok := rawServers[ServerName].(map[string]any)
	if !ok {
		return false, false
	}
	cmd, _ := entry["command"].(string)
	if expectedExe != "" && !strings.EqualFold(filepath.Clean(cmd), filepath.Clean(expectedExe)) {
		return true, true
	}
	return true, false
}
