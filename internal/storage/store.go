package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"oopsdo/internal/domain"
)

const (
	AppDirName       = "OopsDo"
	LegacyAppDirName = "PinTodo"
	DataFileName     = "data.json"
	SettingsFileName = "settings.json"
)

func DefaultAppDataDir() (string, error) {
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(cfgDir, AppDirName)
	legacyDir := filepath.Join(cfgDir, LegacyAppDirName)
	migrateLegacyDir(legacyDir, dir)
	return dir, nil
}

// migrateLegacyDir copies data.json and settings.json from a prior PinTodo installation
// into the new OopsDo directory on first run, leaving the legacy folder untouched as backup.
func migrateLegacyDir(legacyDir, newDir string) {
	if FileExists(filepath.Join(newDir, DataFileName)) {
		return
	}
	if !FileExists(filepath.Join(legacyDir, DataFileName)) {
		return
	}
	if err := os.MkdirAll(newDir, 0o755); err != nil {
		return
	}
	for _, name := range []string{DataFileName, SettingsFileName} {
		src := filepath.Join(legacyDir, name)
		dst := filepath.Join(newDir, name)
		if FileExists(src) && !FileExists(dst) {
			_ = copyFile(src, dst)
		}
	}
}

func ResolveDataPath(settings domain.Settings, appDir string) string {
	if settings.DataPath != "" {
		return settings.DataPath
	}
	return filepath.Join(appDir, DataFileName)
}

func ResolveSettingsPath(appDir string) string {
	return filepath.Join(appDir, SettingsFileName)
}

type Store struct {
	mu sync.Mutex
}

func NewStore() *Store {
	return &Store{}
}

func (s *Store) LoadWorkspace(path string) (domain.WorkspaceData, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	data, err := readWorkspaceFile(path)
	if err == nil {
		return domain.NormalizeWorkspace(data, now), "", nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return domain.NewDefaultWorkspace(now), "", nil
	}

	// File exists but is unreadable/corrupt: quarantine it and attempt .bak recovery.
	corruptPath := fmt.Sprintf("%s.corrupt.%d", path, now.Unix())
	_ = os.Rename(path, corruptPath)

	bakPath := path + ".bak"
	if bakData, bakErr := readWorkspaceFile(bakPath); bakErr == nil {
		norm := domain.NormalizeWorkspace(bakData, now)
		_ = writeJSONAtomic(path, norm, false)
		return norm, fmt.Sprintf("检测到数据文件损坏，已自动从备份恢复（原文件已保留为 %s）", filepath.Base(corruptPath)), nil
	}

	return domain.NewDefaultWorkspace(now), fmt.Sprintf("检测到数据文件损坏且无可用备份，已初始化空白列表（原文件已保留为 %s）", filepath.Base(corruptPath)), nil
}

func (s *Store) SaveWorkspace(path string, data domain.WorkspaceData) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return writeJSONAtomic(path, data, true)
}

func (s *Store) ExportWorkspace(destPath string, data domain.WorkspaceData) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return writeJSONAtomic(destPath, data, false)
}

func (s *Store) ImportWorkspace(srcPath string) (domain.WorkspaceData, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := readWorkspaceFile(srcPath)
	if err != nil {
		return domain.WorkspaceData{}, err
	}
	return domain.NormalizeWorkspace(data, time.Now()), nil
}

func (s *Store) LoadSettings(path string) (domain.Settings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return domain.DefaultSettings(), nil
		}
		return domain.DefaultSettings(), err
	}
	var cfg domain.Settings
	if err := json.Unmarshal(raw, &cfg); err != nil {
		// Fall back to backup if available.
		if bakRaw, bakErr := os.ReadFile(path + ".bak"); bakErr == nil {
			if json.Unmarshal(bakRaw, &cfg) == nil {
				return domain.NormalizeSettings(cfg), nil
			}
		}
		return domain.DefaultSettings(), nil
	}
	return domain.NormalizeSettings(cfg), nil
}

func (s *Store) SaveSettings(path string, cfg domain.Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return writeJSONAtomic(path, domain.NormalizeSettings(cfg), true)
}

func FileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func readWorkspaceFile(path string) (domain.WorkspaceData, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return domain.WorkspaceData{}, err
	}
	var data domain.WorkspaceData
	if err := json.Unmarshal(raw, &data); err != nil {
		return domain.WorkspaceData{}, fmt.Errorf("decode workspace json: %w", err)
	}
	if data.SchemaVersion == 0 && len(data.Lists) == 0 && len(data.Tasks) == 0 {
		return domain.WorkspaceData{}, errors.New("empty or invalid workspace schema")
	}
	return data, nil
}

func WriteJSONAtomic(targetPath string, v any, keepBackup bool) error {
	return writeJSONAtomic(targetPath, v, keepBackup)
}

func WriteBytesAtomic(targetPath string, payload []byte, keepBackup bool) error {
	dir := filepath.Dir(targetPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("mkdir %s: %w", dir, err)
	}

	tmpPath := fmt.Sprintf("%s.tmp.%d.%d", targetPath, os.Getpid(), time.Now().UnixNano())
	f, err := os.OpenFile(tmpPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	if _, err := f.Write(payload); err != nil {
		_ = f.Close()
		_ = os.Remove(tmpPath)
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		_ = os.Remove(tmpPath)
		return fmt.Errorf("sync temp file: %w", err)
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("close temp file: %w", err)
	}

	if keepBackup && FileExists(targetPath) {
		_ = copyFile(targetPath, targetPath+".bak")
	}

	if err := atomicReplace(tmpPath, targetPath); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}

func writeJSONAtomic(targetPath string, v any, keepBackup bool) error {
	payload, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal json: %w", err)
	}
	payload = append(payload, '\n')
	return WriteBytesAtomic(targetPath, payload, keepBackup)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	if err := out.Sync(); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
