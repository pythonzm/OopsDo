package mcp

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"oopsdo/internal/storage"
)

type ClientID string

const (
	ClientClaudeCode    ClientID = "claude-code"
	ClientClaudeDesktop ClientID = "claude-desktop"
	ClientCodex         ClientID = "codex"
	ClientAntigravity   ClientID = "antigravity"
	ClientGeminiCLI     ClientID = "gemini-cli"
	ClientCursor        ClientID = "cursor"
	ClientWindsurf      ClientID = "windsurf"
	ClientVSCode        ClientID = "vscode"
	ClientKiro          ClientID = "kiro"
	ClientOpenCode      ClientID = "opencode"
	ClientCline         ClientID = "cline"
	ClientRooCode       ClientID = "roo-code"
	ClientTrae          ClientID = "trae"
	ClientTraeCN        ClientID = "trae-cn"
	ClientQoder         ClientID = "qoder"
	ClientQwenCode      ClientID = "qwen-code"
	ClientCodeBuddy     ClientID = "codebuddy"
	ClientKimiCode      ClientID = "kimi-code"
)

type clientFormat int

const (
	formatMCPServersJSON clientFormat = iota
	formatVSCodeJSON
	formatOpenCodeJSON
	formatCodexTOML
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
	id          ClientID
	name        string
	format      clientFormat
	configPath  func(env ClientEnv) string
	detectDirs  func(env ClientEnv) []string
	detectFiles func(env ClientEnv) []string
}

var clientSpecs = []clientSpec{
	{
		id:     ClientClaudeCode,
		name:   "Claude Code",
		format: formatMCPServersJSON,
		configPath: func(env ClientEnv) string {
			if env.HomeDir == "" {
				return ""
			}
			return filepath.Join(env.HomeDir, ".claude.json")
		},
		detectDirs: func(env ClientEnv) []string {
			if env.HomeDir == "" {
				return nil
			}
			return []string{filepath.Join(env.HomeDir, ".claude")}
		},
	},
	{
		id:     ClientClaudeDesktop,
		name:   "Claude Desktop",
		format: formatMCPServersJSON,
		configPath: func(env ClientEnv) string {
			if env.AppData == "" {
				return ""
			}
			return filepath.Join(env.AppData, "Claude", "claude_desktop_config.json")
		},
		detectDirs: func(env ClientEnv) []string {
			if env.AppData == "" {
				return nil
			}
			return []string{filepath.Join(env.AppData, "Claude")}
		},
	},
	{
		id:     ClientCodex,
		name:   "Codex",
		format: formatCodexTOML,
		configPath: func(env ClientEnv) string {
			if env.HomeDir == "" {
				return ""
			}
			return filepath.Join(env.HomeDir, ".codex", "config.toml")
		},
		detectDirs: func(env ClientEnv) []string {
			if env.HomeDir == "" {
				return nil
			}
			return []string{filepath.Join(env.HomeDir, ".codex")}
		},
	},
	{
		id:     ClientAntigravity,
		name:   "Antigravity (agy)",
		format: formatMCPServersJSON,
		configPath: func(env ClientEnv) string {
			if env.HomeDir == "" {
				return ""
			}
			cfgDir := filepath.Join(env.HomeDir, ".gemini", "config")
			cfgFile := filepath.Join(cfgDir, "mcp_config.json")
			legacyDir := filepath.Join(env.HomeDir, ".gemini", "antigravity")
			legacyFile := filepath.Join(legacyDir, "mcp_config.json")
			if storage.FileExists(cfgFile) {
				return cfgFile
			}
			if storage.FileExists(legacyFile) {
				return legacyFile
			}
			if isDir(legacyDir) && !isDir(cfgDir) {
				return legacyFile
			}
			return cfgFile
		},
		detectDirs: func(env ClientEnv) []string {
			if env.HomeDir == "" {
				return nil
			}
			return []string{
				filepath.Join(env.HomeDir, ".gemini", "antigravity"),
				filepath.Join(env.HomeDir, ".gemini", "antigravity-cli"),
				filepath.Join(env.HomeDir, ".gemini", "config"),
			}
		},
		detectFiles: func(env ClientEnv) []string {
			if env.HomeDir == "" {
				return nil
			}
			return []string{
				filepath.Join(env.HomeDir, ".gemini", "config", "mcp_config.json"),
				filepath.Join(env.HomeDir, ".gemini", "antigravity", "mcp_config.json"),
			}
		},
	},
	{
		id:     ClientGeminiCLI,
		name:   "Gemini CLI",
		format: formatMCPServersJSON,
		configPath: func(env ClientEnv) string {
			if env.HomeDir == "" {
				return ""
			}
			return filepath.Join(env.HomeDir, ".gemini", "settings.json")
		},
		// Detect strictly by settings.json so Antigravity-only machines do not false-positive.
	},
	{
		id:     ClientCursor,
		name:   "Cursor",
		format: formatMCPServersJSON,
		configPath: func(env ClientEnv) string {
			if env.HomeDir == "" {
				return ""
			}
			return filepath.Join(env.HomeDir, ".cursor", "mcp.json")
		},
		detectDirs: func(env ClientEnv) []string {
			if env.HomeDir == "" {
				return nil
			}
			return []string{filepath.Join(env.HomeDir, ".cursor")}
		},
	},
	{
		id:     ClientWindsurf,
		name:   "Windsurf",
		format: formatMCPServersJSON,
		configPath: func(env ClientEnv) string {
			if env.HomeDir == "" {
				return ""
			}
			return filepath.Join(env.HomeDir, ".codeium", "windsurf", "mcp_config.json")
		},
		detectDirs: func(env ClientEnv) []string {
			if env.HomeDir == "" {
				return nil
			}
			return []string{filepath.Join(env.HomeDir, ".codeium", "windsurf")}
		},
	},
	{
		id:     ClientVSCode,
		name:   "VS Code",
		format: formatVSCodeJSON,
		configPath: func(env ClientEnv) string {
			if env.AppData == "" {
				return ""
			}
			return filepath.Join(env.AppData, "Code", "User", "mcp.json")
		},
		detectDirs: func(env ClientEnv) []string {
			if env.AppData == "" {
				return nil
			}
			return []string{filepath.Join(env.AppData, "Code", "User")}
		},
	},
	{
		id:     ClientKiro,
		name:   "Kiro",
		format: formatMCPServersJSON,
		configPath: func(env ClientEnv) string {
			if env.HomeDir == "" {
				return ""
			}
			return filepath.Join(env.HomeDir, ".kiro", "settings", "mcp.json")
		},
		detectDirs: func(env ClientEnv) []string {
			if env.HomeDir == "" {
				return nil
			}
			return []string{filepath.Join(env.HomeDir, ".kiro")}
		},
	},
	{
		id:     ClientOpenCode,
		name:   "OpenCode",
		format: formatOpenCodeJSON,
		configPath: func(env ClientEnv) string {
			if env.HomeDir == "" {
				return ""
			}
			return filepath.Join(env.HomeDir, ".config", "opencode", "opencode.json")
		},
		detectDirs: func(env ClientEnv) []string {
			if env.HomeDir == "" {
				return nil
			}
			return []string{filepath.Join(env.HomeDir, ".config", "opencode")}
		},
	},
	{
		id:     ClientCline,
		name:   "Cline",
		format: formatMCPServersJSON,
		configPath: func(env ClientEnv) string {
			var homeDir, homeFile, legacyFile string
			if env.HomeDir != "" {
				homeDir = filepath.Join(env.HomeDir, ".cline")
				homeFile = filepath.Join(homeDir, "data", "settings", "cline_mcp_settings.json")
				if storage.FileExists(homeFile) || isDir(homeDir) {
					return homeFile
				}
			}
			if env.AppData != "" {
				legacyDir := filepath.Join(env.AppData, "Code", "User", "globalStorage", "saoudrizwan.claude-dev")
				legacyFile = filepath.Join(legacyDir, "settings", "cline_mcp_settings.json")
				if storage.FileExists(legacyFile) || isDir(legacyDir) {
					return legacyFile
				}
			}
			if homeFile != "" {
				return homeFile
			}
			return legacyFile
		},
		detectDirs: func(env ClientEnv) []string {
			var dirs []string
			if env.HomeDir != "" {
				dirs = append(dirs, filepath.Join(env.HomeDir, ".cline"))
			}
			if env.AppData != "" {
				dirs = append(dirs, filepath.Join(env.AppData, "Code", "User", "globalStorage", "saoudrizwan.claude-dev"))
			}
			return dirs
		},
		detectFiles: func(env ClientEnv) []string {
			var files []string
			if env.HomeDir != "" {
				files = append(files, filepath.Join(env.HomeDir, ".cline", "data", "settings", "cline_mcp_settings.json"))
			}
			if env.AppData != "" {
				files = append(files, filepath.Join(env.AppData, "Code", "User", "globalStorage", "saoudrizwan.claude-dev", "settings", "cline_mcp_settings.json"))
			}
			return files
		},
	},
	{
		id:     ClientRooCode,
		name:   "Roo Code",
		format: formatMCPServersJSON,
		configPath: func(env ClientEnv) string {
			if env.AppData == "" {
				return ""
			}
			return filepath.Join(env.AppData, "Code", "User", "globalStorage", "rooveterinaryinc.roo-cline", "settings", "mcp_settings.json")
		},
		detectDirs: func(env ClientEnv) []string {
			if env.AppData == "" {
				return nil
			}
			return []string{filepath.Join(env.AppData, "Code", "User", "globalStorage", "rooveterinaryinc.roo-cline")}
		},
	},
	{
		id:     ClientTrae,
		name:   "Trae",
		format: formatMCPServersJSON,
		configPath: func(env ClientEnv) string {
			var appDir, appFile, homeDir, homeFile string
			if env.AppData != "" {
				appDir = filepath.Join(env.AppData, "Trae")
				appFile = filepath.Join(appDir, "User", "mcp.json")
				if storage.FileExists(appFile) || isDir(appDir) {
					return appFile
				}
			}
			if env.HomeDir != "" {
				homeDir = filepath.Join(env.HomeDir, ".trae")
				homeFile = filepath.Join(homeDir, "mcp.json")
				if storage.FileExists(homeFile) || isDir(homeDir) {
					return homeFile
				}
			}
			if appFile != "" {
				return appFile
			}
			return homeFile
		},
		detectDirs: func(env ClientEnv) []string {
			var dirs []string
			if env.AppData != "" {
				dirs = append(dirs, filepath.Join(env.AppData, "Trae"))
			}
			if env.HomeDir != "" {
				dirs = append(dirs, filepath.Join(env.HomeDir, ".trae"))
			}
			return dirs
		},
		detectFiles: func(env ClientEnv) []string {
			var files []string
			if env.AppData != "" {
				files = append(files, filepath.Join(env.AppData, "Trae", "User", "mcp.json"))
			}
			if env.HomeDir != "" {
				files = append(files, filepath.Join(env.HomeDir, ".trae", "mcp.json"))
			}
			return files
		},
	},
	{
		id:     ClientTraeCN,
		name:   "Trae CN",
		format: formatMCPServersJSON,
		configPath: func(env ClientEnv) string {
			if env.AppData == "" {
				return ""
			}
			return filepath.Join(env.AppData, "Trae CN", "User", "mcp.json")
		},
		detectDirs: func(env ClientEnv) []string {
			if env.AppData == "" {
				return nil
			}
			return []string{filepath.Join(env.AppData, "Trae CN")}
		},
	},
	{
		id:     ClientQoder,
		name:   "Qoder",
		format: formatMCPServersJSON,
		configPath: func(env ClientEnv) string {
			if env.HomeDir == "" {
				return ""
			}
			return filepath.Join(env.HomeDir, ".qoder", "settings.json")
		},
		detectDirs: func(env ClientEnv) []string {
			if env.HomeDir == "" {
				return nil
			}
			return []string{filepath.Join(env.HomeDir, ".qoder")}
		},
	},
	{
		id:     ClientQwenCode,
		name:   "Qwen Code",
		format: formatMCPServersJSON,
		configPath: func(env ClientEnv) string {
			if env.HomeDir == "" {
				return ""
			}
			return filepath.Join(env.HomeDir, ".qwen", "settings.json")
		},
		detectDirs: func(env ClientEnv) []string {
			if env.HomeDir == "" {
				return nil
			}
			return []string{filepath.Join(env.HomeDir, ".qwen")}
		},
	},
	{
		id:     ClientCodeBuddy,
		name:   "CodeBuddy",
		format: formatMCPServersJSON,
		configPath: func(env ClientEnv) string {
			if env.HomeDir == "" {
				return ""
			}
			primary := filepath.Join(env.HomeDir, ".codebuddy", ".mcp.json")
			alt := filepath.Join(env.HomeDir, ".codebuddy", "mcp.json")
			if storage.FileExists(primary) {
				return primary
			}
			if storage.FileExists(alt) {
				return alt
			}
			return primary
		},
		detectDirs: func(env ClientEnv) []string {
			if env.HomeDir == "" {
				return nil
			}
			return []string{filepath.Join(env.HomeDir, ".codebuddy")}
		},
		detectFiles: func(env ClientEnv) []string {
			if env.HomeDir == "" {
				return nil
			}
			return []string{
				filepath.Join(env.HomeDir, ".codebuddy", ".mcp.json"),
				filepath.Join(env.HomeDir, ".codebuddy", "mcp.json"),
			}
		},
	},
	{
		id:     ClientKimiCode,
		name:   "Kimi Code",
		format: formatMCPServersJSON,
		configPath: func(env ClientEnv) string {
			if env.HomeDir == "" {
				return ""
			}
			primaryDir := filepath.Join(env.HomeDir, ".kimi-code")
			primaryFile := filepath.Join(primaryDir, "mcp.json")
			legacyDir := filepath.Join(env.HomeDir, ".kimi")
			legacyFile := filepath.Join(legacyDir, "mcp.json")
			if storage.FileExists(primaryFile) || isDir(primaryDir) {
				return primaryFile
			}
			if storage.FileExists(legacyFile) || isDir(legacyDir) {
				return legacyFile
			}
			return primaryFile
		},
		detectDirs: func(env ClientEnv) []string {
			if env.HomeDir == "" {
				return nil
			}
			return []string{
				filepath.Join(env.HomeDir, ".kimi-code"),
				filepath.Join(env.HomeDir, ".kimi"),
			}
		},
		detectFiles: func(env ClientEnv) []string {
			if env.HomeDir == "" {
				return nil
			}
			return []string{
				filepath.Join(env.HomeDir, ".kimi-code", "mcp.json"),
				filepath.Join(env.HomeDir, ".kimi", "mcp.json"),
			}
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

func isDir(path string) bool {
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func isClientDetected(sp clientSpec, env ClientEnv, cfgPath string) bool {
	if cfgPath != "" && storage.FileExists(cfgPath) {
		return true
	}
	if sp.detectFiles != nil {
		for _, f := range sp.detectFiles(env) {
			if f != "" && storage.FileExists(f) {
				return true
			}
		}
	}
	if sp.detectDirs != nil {
		for _, d := range sp.detectDirs(env) {
			if isDir(d) {
				return true
			}
		}
	}
	return false
}

func DetectClients(env ClientEnv) []ClientStatus {
	out := make([]ClientStatus, 0, len(clientSpecs))
	for _, sp := range clientSpecs {
		cfgPath := sp.configPath(env)
		detected := isClientDetected(sp, env, cfgPath)
		installed, needsUpdate := inspectClientEntry(sp.format, cfgPath, env.ExePath)
		out = append(out, ClientStatus{
			ID:          sp.id,
			Name:        sp.name,
			ConfigPath:  cfgPath,
			Detected:    detected,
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
		return ClientStatus{}, errors.New("cannot resolve OopsDo executable path")
	}
	cfgPath := sp.configPath(env)
	if cfgPath == "" {
		return ClientStatus{}, fmt.Errorf("cannot resolve config path for %s", sp.name)
	}

	var err error
	switch sp.format {
	case formatMCPServersJSON:
		err = installJSONClient(cfgPath, "mcpServers", map[string]any{
			"command": env.ExePath,
			"args":    []string{"--mcp"},
		})
	case formatVSCodeJSON:
		err = installJSONClient(cfgPath, "servers", map[string]any{
			"type":    "stdio",
			"command": env.ExePath,
			"args":    []string{"--mcp"},
		})
	case formatOpenCodeJSON:
		err = installJSONClient(cfgPath, "mcp", map[string]any{
			"type":    "local",
			"command": []string{env.ExePath, "--mcp"},
			"enabled": true,
		})
	case formatCodexTOML:
		err = installCodexTOML(cfgPath, env.ExePath)
	default:
		err = fmt.Errorf("unsupported config format for %s", sp.name)
	}
	if err != nil {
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
			Detected:   isClientDetected(sp, env, cfgPath),
			Installed:  false,
		}, nil
	}

	var err error
	switch sp.format {
	case formatMCPServersJSON:
		err = uninstallJSONClient(cfgPath, "mcpServers")
	case formatVSCodeJSON:
		err = uninstallJSONClient(cfgPath, "servers")
	case formatOpenCodeJSON:
		err = uninstallJSONClient(cfgPath, "mcp")
	case formatCodexTOML:
		err = uninstallCodexTOML(cfgPath)
	default:
		err = fmt.Errorf("unsupported config format for %s", sp.name)
	}
	if err != nil {
		return ClientStatus{}, fmt.Errorf("write %s config: %w", sp.name, err)
	}

	return ClientStatus{
		ID:         sp.id,
		Name:       sp.name,
		ConfigPath: cfgPath,
		Detected:   isClientDetected(sp, env, cfgPath),
		Installed:  false,
	}, nil
}

func ConfigSnippet(exePath string) string {
	if strings.TrimSpace(exePath) == "" {
		if runtime.GOOS == "darwin" {
			exePath = "/Applications/OopsDo.app/Contents/MacOS/OopsDo"
		} else {
			exePath = `C:\Apps\OopsDo\OopsDo.exe`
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

func inspectClientEntry(format clientFormat, cfgPath, expectedExe string) (installed bool, needsUpdate bool) {
	if cfgPath == "" || !storage.FileExists(cfgPath) {
		return false, false
	}
	switch format {
	case formatMCPServersJSON:
		return inspectJSONEntry(cfgPath, "mcpServers", expectedExe)
	case formatVSCodeJSON:
		return inspectJSONEntry(cfgPath, "servers", expectedExe)
	case formatOpenCodeJSON:
		return inspectOpenCodeEntry(cfgPath, expectedExe)
	case formatCodexTOML:
		return inspectCodexTOMLEntry(cfgPath, expectedExe)
	default:
		return false, false
	}
}

func installJSONClient(cfgPath, rootKey string, entry map[string]any) error {
	root, err := loadConfigObject(cfgPath)
	if err != nil {
		return err
	}
	servers, err := ensureObjectMap(root, rootKey)
	if err != nil {
		return err
	}
	servers[ServerName] = entry
	root[rootKey] = servers
	return storage.WriteJSONAtomic(cfgPath, root, true)
}

func uninstallJSONClient(cfgPath, rootKey string) error {
	root, err := loadConfigObject(cfgPath)
	if err != nil {
		return err
	}
	if rawServers, exists := root[rootKey]; exists && rawServers != nil {
		if servers, ok := rawServers.(map[string]any); ok {
			delete(servers, ServerName)
			root[rootKey] = servers
		}
	}
	return storage.WriteJSONAtomic(cfgPath, root, true)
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

func ensureObjectMap(root map[string]any, key string) (map[string]any, error) {
	raw, exists := root[key]
	if !exists || raw == nil {
		return map[string]any{}, nil
	}
	m, ok := raw.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%s field in config is not a JSON object", key)
	}
	return m, nil
}

func inspectJSONEntry(cfgPath, rootKey, expectedExe string) (installed bool, needsUpdate bool) {
	root, err := loadConfigObject(cfgPath)
	if err != nil {
		return false, false
	}
	rawServers, ok := root[rootKey].(map[string]any)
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

func inspectOpenCodeEntry(cfgPath, expectedExe string) (installed bool, needsUpdate bool) {
	root, err := loadConfigObject(cfgPath)
	if err != nil {
		return false, false
	}
	rawServers, ok := root["mcp"].(map[string]any)
	if !ok {
		return false, false
	}
	entry, ok := rawServers[ServerName].(map[string]any)
	if !ok {
		return false, false
	}
	var cmd0 string
	if arr, ok := entry["command"].([]any); ok && len(arr) > 0 {
		cmd0, _ = arr[0].(string)
	}
	if expectedExe != "" && !strings.EqualFold(filepath.Clean(cmd0), filepath.Clean(expectedExe)) {
		return true, true
	}
	return true, false
}

// --- Codex TOML helpers (pure stdlib, preserves comments and other sections) ---

func parseTOMLTableHeader(line string) (string, bool) {
	trimmed := strings.TrimLeft(line, " \t")
	if !strings.HasPrefix(trimmed, "[") || strings.HasPrefix(trimmed, "[[") {
		return "", false
	}
	inDouble := false
	inSingle := false
	escaped := false
	closeIdx := -1
	for i := 1; i < len(trimmed); i++ {
		ch := trimmed[i]
		if escaped {
			escaped = false
			continue
		}
		if inDouble {
			if ch == '\\' {
				escaped = true
			} else if ch == '"' {
				inDouble = false
			}
			continue
		}
		if inSingle {
			if ch == '\'' {
				inSingle = false
			}
			continue
		}
		switch ch {
		case '"':
			inDouble = true
		case '\'':
			inSingle = true
		case ']':
			closeIdx = i
		}
		if closeIdx != -1 {
			break
		}
	}
	if closeIdx == -1 {
		return "", false
	}
	rest := strings.TrimSpace(trimmed[closeIdx+1:])
	if rest != "" && !strings.HasPrefix(rest, "#") {
		return "", false
	}
	return strings.TrimSpace(trimmed[1:closeIdx]), true
}

func splitTOMLTablePath(header string) ([]string, bool) {
	var parts []string
	i := 0
	n := len(header)
	for {
		for i < n && (header[i] == ' ' || header[i] == '\t') {
			i++
		}
		if i >= n {
			return nil, false
		}
		var seg string
		switch header[i] {
		case '"':
			i++
			var b strings.Builder
			escaped := false
			closed := false
			for i < n {
				ch := header[i]
				if escaped {
					b.WriteByte('\\')
					b.WriteByte(ch)
					escaped = false
					i++
					continue
				}
				if ch == '\\' {
					escaped = true
					i++
					continue
				}
				if ch == '"' {
					closed = true
					i++
					break
				}
				b.WriteByte(ch)
				i++
			}
			if !closed {
				return nil, false
			}
			unq, err := strconv.Unquote(`"` + b.String() + `"`)
			if err != nil {
				return nil, false
			}
			seg = unq
		case '\'':
			i++
			start := i
			for i < n && header[i] != '\'' {
				i++
			}
			if i >= n {
				return nil, false
			}
			seg = header[start:i]
			i++
		default:
			start := i
			for i < n && header[i] != '.' && header[i] != ' ' && header[i] != '\t' {
				i++
			}
			if i == start {
				return nil, false
			}
			seg = header[start:i]
		}
		parts = append(parts, seg)
		for i < n && (header[i] == ' ' || header[i] == '\t') {
			i++
		}
		if i >= n {
			return parts, true
		}
		if header[i] != '.' {
			return nil, false
		}
		i++
	}
}

func isOopsDoTOMLTable(header string) bool {
	parts, ok := splitTOMLTablePath(header)
	return ok && len(parts) == 2 && parts[0] == "mcp_servers" && parts[1] == ServerName
}

func isOopsDoTOMLSubtable(header string) bool {
	parts, ok := splitTOMLTablePath(header)
	return ok && len(parts) > 2 && parts[0] == "mcp_servers" && parts[1] == ServerName
}

func stripTOMLInlineComment(val string) string {
	inDouble := false
	inSingle := false
	escaped := false
	for i := 0; i < len(val); i++ {
		ch := val[i]
		if escaped {
			escaped = false
			continue
		}
		if inDouble {
			if ch == '\\' {
				escaped = true
			} else if ch == '"' {
				inDouble = false
			}
			continue
		}
		if inSingle {
			if ch == '\'' {
				inSingle = false
			}
			continue
		}
		if ch == '"' {
			inDouble = true
		} else if ch == '\'' {
			inSingle = true
		} else if ch == '#' {
			return strings.TrimSpace(val[:i])
		}
	}
	return strings.TrimSpace(val)
}

func parseTOMLKeyValue(line string) (key, rawValue string, ok bool) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "[") {
		return "", "", false
	}
	inDouble := false
	inSingle := false
	escaped := false
	eqIdx := -1
	for i := 0; i < len(trimmed); i++ {
		ch := trimmed[i]
		if escaped {
			escaped = false
			continue
		}
		if inDouble {
			if ch == '\\' {
				escaped = true
			} else if ch == '"' {
				inDouble = false
			}
			continue
		}
		if inSingle {
			if ch == '\'' {
				inSingle = false
			}
			continue
		}
		switch ch {
		case '"':
			inDouble = true
		case '\'':
			inSingle = true
		case '=':
			eqIdx = i
		}
		if eqIdx != -1 {
			break
		}
	}
	if eqIdx <= 0 {
		return "", "", false
	}
	key = strings.TrimSpace(trimmed[:eqIdx])
	rawValue = stripTOMLInlineComment(trimmed[eqIdx+1:])
	return key, rawValue, true
}

func parseTOMLStringValue(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if len(raw) >= 2 && raw[0] == '"' && raw[len(raw)-1] == '"' {
		s, err := strconv.Unquote(raw)
		if err != nil {
			return "", false
		}
		return s, true
	}
	if len(raw) >= 2 && raw[0] == '\'' && raw[len(raw)-1] == '\'' {
		return raw[1 : len(raw)-1], true
	}
	return "", false
}

func inspectCodexTOMLEntry(cfgPath, expectedExe string) (installed bool, needsUpdate bool) {
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		return false, false
	}
	content := strings.ReplaceAll(string(raw), "\r\n", "\n")
	lines := strings.Split(content, "\n")

	inOopsDo := false
	foundSection := false
	cmd := ""
	for _, line := range lines {
		if header, ok := parseTOMLTableHeader(line); ok {
			if isOopsDoTOMLTable(header) {
				inOopsDo = true
				foundSection = true
				continue
			}
			if inOopsDo {
				break
			}
			continue
		}
		if !inOopsDo {
			continue
		}
		if key, val, ok := parseTOMLKeyValue(line); ok && key == "command" {
			if parsed, ok := parseTOMLStringValue(val); ok {
				cmd = parsed
			}
		}
	}
	if !foundSection {
		return false, false
	}
	if expectedExe != "" && !strings.EqualFold(filepath.Clean(cmd), filepath.Clean(expectedExe)) {
		return true, true
	}
	return true, false
}

func installCodexTOML(cfgPath, exePath string) error {
	raw, err := os.ReadFile(cfgPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("read config %s: %w", cfgPath, err)
	}

	orig := string(raw)
	newline := "\n"
	if strings.Contains(orig, "\r\n") {
		newline = "\r\n"
	}
	normalized := strings.ReplaceAll(orig, "\r\n", "\n")
	normalized = strings.TrimRight(normalized, "\n")

	var lines []string
	if normalized != "" {
		lines = strings.Split(normalized, "\n")
	}

	cmdLine := "command = " + strconv.Quote(exePath)
	argsLine := `args = ["--mcp"]`

	startIdx := -1
	endIdx := len(lines)
	for i, line := range lines {
		if header, ok := parseTOMLTableHeader(line); ok {
			if startIdx != -1 {
				endIdx = i
				break
			}
			if isOopsDoTOMLTable(header) {
				startIdx = i
			}
		}
	}

	if startIdx != -1 {
		foundCmd := false
		foundArgs := false
		for i := startIdx + 1; i < endIdx; i++ {
			if key, _, ok := parseTOMLKeyValue(lines[i]); ok {
				if key == "command" {
					lines[i] = cmdLine
					foundCmd = true
				} else if key == "args" {
					lines[i] = argsLine
					foundArgs = true
				}
			}
		}
		if !foundCmd || !foundArgs {
			insertAt := endIdx
			for insertAt > startIdx+1 && strings.TrimSpace(lines[insertAt-1]) == "" {
				insertAt--
			}
			var additions []string
			if !foundCmd {
				additions = append(additions, cmdLine)
			}
			if !foundArgs {
				additions = append(additions, argsLine)
			}
			updated := make([]string, 0, len(lines)+len(additions))
			updated = append(updated, lines[:insertAt]...)
			updated = append(updated, additions...)
			updated = append(updated, lines[insertAt:]...)
			lines = updated
		}
	} else {
		if len(lines) > 0 {
			lines = append(lines, "")
		}
		lines = append(lines,
			"[mcp_servers."+ServerName+"]",
			cmdLine,
			argsLine,
		)
	}

	out := strings.Join(lines, newline) + newline
	return storage.WriteBytesAtomic(cfgPath, []byte(out), true)
}

func uninstallCodexTOML(cfgPath string) error {
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("read config %s: %w", cfgPath, err)
	}

	orig := string(raw)
	newline := "\n"
	if strings.Contains(orig, "\r\n") {
		newline = "\r\n"
	}
	normalized := strings.ReplaceAll(orig, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	kept := make([]string, 0, len(lines))
	skipping := false
	for _, line := range lines {
		if header, ok := parseTOMLTableHeader(line); ok {
			if isOopsDoTOMLTable(header) || isOopsDoTOMLSubtable(header) {
				skipping = true
				continue
			}
			skipping = false
		}
		if skipping {
			continue
		}
		kept = append(kept, line)
	}

	// Collapse runs of multiple blank lines and trim surrounding blanks.
	collapsed := make([]string, 0, len(kept))
	prevBlank := true
	for _, line := range kept {
		isBlank := strings.TrimSpace(line) == ""
		if isBlank && prevBlank {
			continue
		}
		collapsed = append(collapsed, line)
		prevBlank = isBlank
	}
	for len(collapsed) > 0 && strings.TrimSpace(collapsed[len(collapsed)-1]) == "" {
		collapsed = collapsed[:len(collapsed)-1]
	}

	var out string
	if len(collapsed) > 0 {
		out = strings.Join(collapsed, newline) + newline
	}
	return storage.WriteBytesAtomic(cfgPath, []byte(out), true)
}
