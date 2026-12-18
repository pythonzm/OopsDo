package app

import (
	"fmt"
	"path/filepath"
	"time"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"pintodo/internal/domain"
	"pintodo/internal/platform"
	"pintodo/internal/storage"
)

type BootstrapState struct {
	Workspace        domain.WorkspaceData  `json:"workspace"`
	Settings         domain.Settings       `json:"settings"`
	ResolvedDataPath string                `json:"resolvedDataPath"`
	SystemDark       bool                  `json:"systemDark"`
	Warning          string                `json:"warning,omitempty"`
	HotkeyStatus     platform.HotkeyResult `json:"hotkeyStatus"`
}

type HotkeyUpdateResponse struct {
	Settings domain.Settings       `json:"settings"`
	Status   platform.HotkeyResult `json:"status"`
}

type PickPathResult struct {
	Path   string `json:"path"`
	Exists bool   `json:"exists"`
}

func (a *App) Bootstrap() BootstrapState {
	a.mu.RLock()
	cfg := a.settings
	dataPath := a.dataPath
	warn := a.warning
	hk := a.hotkeyStatus
	a.mu.RUnlock()

	sysDark := true
	if a.deps.Window != nil {
		sysDark = a.deps.Window.IsSystemDarkTheme()
	}
	return BootstrapState{
		Workspace:        a.svc.Snapshot(),
		Settings:         cfg,
		ResolvedDataPath: dataPath,
		SystemDark:       sysDark,
		Warning:          warn,
		HotkeyStatus:     hk,
	}
}

func (a *App) DismissWarning() {
	a.mu.Lock()
	a.warning = ""
	a.mu.Unlock()
}

// --- Lists ---

func (a *App) CreateList(name string) (domain.WorkspaceData, error) {
	if _, err := a.svc.CreateList(name); err != nil {
		return domain.WorkspaceData{}, err
	}
	if err := a.persistWorkspace(); err != nil {
		return domain.WorkspaceData{}, err
	}
	snap := a.svc.Snapshot()
	a.emit(EventWorkspaceUpdated, snap)
	return snap, nil
}

func (a *App) RenameList(listID, name string) (domain.WorkspaceData, error) {
	if _, err := a.svc.RenameList(listID, name); err != nil {
		return domain.WorkspaceData{}, err
	}
	if err := a.persistWorkspace(); err != nil {
		return domain.WorkspaceData{}, err
	}
	snap := a.svc.Snapshot()
	a.emit(EventWorkspaceUpdated, snap)
	return snap, nil
}

func (a *App) DeleteList(listID string) (domain.WorkspaceData, error) {
	if err := a.svc.DeleteList(listID); err != nil {
		return domain.WorkspaceData{}, err
	}
	if err := a.persistWorkspace(); err != nil {
		return domain.WorkspaceData{}, err
	}
	a.scheduler.Reschedule()
	snap := a.svc.Snapshot()
	a.emit(EventWorkspaceUpdated, snap)
	return snap, nil
}

func (a *App) SetActiveList(listID string) (domain.WorkspaceData, error) {
	if err := a.svc.SetActiveList(listID); err != nil {
		return domain.WorkspaceData{}, err
	}
	if err := a.persistWorkspace(); err != nil {
		return domain.WorkspaceData{}, err
	}
	snap := a.svc.Snapshot()
	a.emit(EventWorkspaceUpdated, snap)
	return snap, nil
}

func (a *App) SetListSortMode(listID, mode string) (domain.WorkspaceData, error) {
	if _, err := a.svc.SetListSortMode(listID, domain.SortMode(mode)); err != nil {
		return domain.WorkspaceData{}, err
	}
	if err := a.persistWorkspace(); err != nil {
		return domain.WorkspaceData{}, err
	}
	snap := a.svc.Snapshot()
	a.emit(EventWorkspaceUpdated, snap)
	return snap, nil
}

// --- Tasks ---

func (a *App) CreateTask(in domain.CreateTaskInput) (domain.WorkspaceData, error) {
	if _, err := a.svc.CreateTask(in); err != nil {
		return domain.WorkspaceData{}, err
	}
	if err := a.persistWorkspace(); err != nil {
		return domain.WorkspaceData{}, err
	}
	a.scheduler.Reschedule()
	snap := a.svc.Snapshot()
	a.emit(EventWorkspaceUpdated, snap)
	return snap, nil
}

func (a *App) UpdateTask(taskID string, in domain.UpdateTaskInput) (domain.WorkspaceData, error) {
	if _, err := a.svc.UpdateTask(taskID, in); err != nil {
		return domain.WorkspaceData{}, err
	}
	if err := a.persistWorkspace(); err != nil {
		return domain.WorkspaceData{}, err
	}
	a.scheduler.Reschedule()
	snap := a.svc.Snapshot()
	a.emit(EventWorkspaceUpdated, snap)
	return snap, nil
}

func (a *App) SetTaskCompleted(taskID string, completed bool) (domain.WorkspaceData, error) {
	if _, err := a.svc.SetTaskCompleted(taskID, completed); err != nil {
		return domain.WorkspaceData{}, err
	}
	if err := a.persistWorkspace(); err != nil {
		return domain.WorkspaceData{}, err
	}
	a.scheduler.Reschedule()
	snap := a.svc.Snapshot()
	a.emit(EventWorkspaceUpdated, snap)
	return snap, nil
}

func (a *App) DeleteTask(taskID string) (domain.WorkspaceData, error) {
	if err := a.svc.DeleteTask(taskID); err != nil {
		return domain.WorkspaceData{}, err
	}
	if err := a.persistWorkspace(); err != nil {
		return domain.WorkspaceData{}, err
	}
	a.scheduler.Reschedule()
	snap := a.svc.Snapshot()
	a.emit(EventWorkspaceUpdated, snap)
	return snap, nil
}

func (a *App) ClearCompleted(listID string) (domain.WorkspaceData, error) {
	if _, err := a.svc.ClearCompleted(listID); err != nil {
		return domain.WorkspaceData{}, err
	}
	if err := a.persistWorkspace(); err != nil {
		return domain.WorkspaceData{}, err
	}
	snap := a.svc.Snapshot()
	a.emit(EventWorkspaceUpdated, snap)
	return snap, nil
}

func (a *App) ReorderTasks(listID string, orderedIDs []string) (domain.WorkspaceData, error) {
	if err := a.svc.ReorderTasks(listID, orderedIDs); err != nil {
		return domain.WorkspaceData{}, err
	}
	if err := a.persistWorkspace(); err != nil {
		return domain.WorkspaceData{}, err
	}
	snap := a.svc.Snapshot()
	a.emit(EventWorkspaceUpdated, snap)
	return snap, nil
}

func (a *App) SnoozeTask(taskID string, minutes int) (domain.WorkspaceData, error) {
	if minutes <= 0 {
		minutes = 10
	}
	if _, err := a.svc.SnoozeTask(taskID, time.Duration(minutes)*time.Minute); err != nil {
		return domain.WorkspaceData{}, err
	}
	if err := a.persistWorkspace(); err != nil {
		return domain.WorkspaceData{}, err
	}
	a.scheduler.Reschedule()
	snap := a.svc.Snapshot()
	a.emit(EventWorkspaceUpdated, snap)
	return snap, nil
}

// --- Subtasks ---

func (a *App) AddSubtask(taskID, title string) (domain.WorkspaceData, error) {
	if _, err := a.svc.AddSubtask(taskID, title); err != nil {
		return domain.WorkspaceData{}, err
	}
	if err := a.persistWorkspace(); err != nil {
		return domain.WorkspaceData{}, err
	}
	snap := a.svc.Snapshot()
	a.emit(EventWorkspaceUpdated, snap)
	return snap, nil
}

func (a *App) ToggleSubtask(taskID, subtaskID string, completed bool) (domain.WorkspaceData, error) {
	if _, err := a.svc.ToggleSubtask(taskID, subtaskID, completed); err != nil {
		return domain.WorkspaceData{}, err
	}
	if err := a.persistWorkspace(); err != nil {
		return domain.WorkspaceData{}, err
	}
	snap := a.svc.Snapshot()
	a.emit(EventWorkspaceUpdated, snap)
	return snap, nil
}

func (a *App) UpdateSubtaskTitle(taskID, subtaskID, title string) (domain.WorkspaceData, error) {
	if _, err := a.svc.UpdateSubtaskTitle(taskID, subtaskID, title); err != nil {
		return domain.WorkspaceData{}, err
	}
	if err := a.persistWorkspace(); err != nil {
		return domain.WorkspaceData{}, err
	}
	snap := a.svc.Snapshot()
	a.emit(EventWorkspaceUpdated, snap)
	return snap, nil
}

func (a *App) DeleteSubtask(taskID, subtaskID string) (domain.WorkspaceData, error) {
	if _, err := a.svc.DeleteSubtask(taskID, subtaskID); err != nil {
		return domain.WorkspaceData{}, err
	}
	if err := a.persistWorkspace(); err != nil {
		return domain.WorkspaceData{}, err
	}
	snap := a.svc.Snapshot()
	a.emit(EventWorkspaceUpdated, snap)
	return snap, nil
}

func (a *App) ReorderSubtasks(taskID string, orderedIDs []string) (domain.WorkspaceData, error) {
	if _, err := a.svc.ReorderSubtasks(taskID, orderedIDs); err != nil {
		return domain.WorkspaceData{}, err
	}
	if err := a.persistWorkspace(); err != nil {
		return domain.WorkspaceData{}, err
	}
	snap := a.svc.Snapshot()
	a.emit(EventWorkspaceUpdated, snap)
	return snap, nil
}

// --- Widget & Device Preferences ---

func (a *App) TogglePinMode() (domain.Settings, error) {
	cfg := a.InitialSettings()
	next := domain.PinModeTopmost
	if cfg.PinMode == domain.PinModeTopmost {
		next = domain.PinModeDesktop
	}
	return a.SetPinMode(string(next))
}

func (a *App) SetPinMode(mode string) (domain.Settings, error) {
	pm := domain.PinMode(mode)
	if !pm.Valid() {
		return domain.Settings{}, fmt.Errorf("invalid pin mode: %s", mode)
	}
	cfg := a.InitialSettings()
	cfg.PinMode = pm
	if a.deps.Window != nil {
		if err := a.deps.Window.ApplyPinMode(pm); err != nil {
			return domain.Settings{}, err
		}
	}
	if a.deps.Tray != nil {
		a.deps.Tray.UpdateState(cfg.PinMode, cfg.PositionLocked)
	}
	if err := a.persistSettings(cfg); err != nil {
		return domain.Settings{}, err
	}
	return cfg, nil
}

func (a *App) TogglePositionLock() (domain.Settings, error) {
	cfg := a.InitialSettings()
	cfg.PositionLocked = !cfg.PositionLocked
	if a.deps.Window != nil {
		a.deps.Window.SetPositionLocked(cfg.PositionLocked)
	}
	if a.deps.Tray != nil {
		a.deps.Tray.UpdateState(cfg.PinMode, cfg.PositionLocked)
	}
	if err := a.persistSettings(cfg); err != nil {
		return domain.Settings{}, err
	}
	return cfg, nil
}

func (a *App) ToggleCollapse() (domain.Settings, error) {
	cfg := a.InitialSettings()
	nextCollapsed := !cfg.Collapsed

	if nextCollapsed && a.deps.Window != nil {
		if cur, err := a.deps.Window.GetBounds(); err == nil && cur.Height >= 260 {
			cfg.ExpandedHeight = cur.Height
		}
	}
	cfg.Collapsed = nextCollapsed

	if a.deps.Window != nil {
		if newBounds, err := a.deps.Window.SetCollapsed(nextCollapsed, cfg.ExpandedHeight); err == nil {
			cfg.Bounds = newBounds
		}
	}
	if err := a.persistSettings(cfg); err != nil {
		return domain.Settings{}, err
	}
	return cfg, nil
}

func (a *App) SetOpacity(opacity float64) (domain.Settings, error) {
	cfg := a.InitialSettings()
	cfg.Opacity = domain.ClampOpacity(opacity)
	if err := a.persistSettings(cfg); err != nil {
		return domain.Settings{}, err
	}
	return cfg, nil
}

func (a *App) SetTheme(theme string) (domain.Settings, error) {
	tm := domain.ThemeMode(theme)
	if !tm.Valid() {
		return domain.Settings{}, fmt.Errorf("invalid theme: %s", theme)
	}
	cfg := a.InitialSettings()
	cfg.Theme = tm
	if a.deps.Window != nil {
		a.deps.Window.SetDarkMode(a.resolveDarkTheme(tm))
	}
	if err := a.persistSettings(cfg); err != nil {
		return domain.Settings{}, err
	}
	return cfg, nil
}

func (a *App) SetAutoStart(enabled bool) (domain.Settings, error) {
	if a.deps.AutoStarter != nil {
		if err := a.deps.AutoStarter.SetEnabled(enabled); err != nil {
			return domain.Settings{}, err
		}
	}
	cfg := a.InitialSettings()
	cfg.AutoStart = enabled
	if err := a.persistSettings(cfg); err != nil {
		return domain.Settings{}, err
	}
	return cfg, nil
}

func (a *App) UpdateHotkeys(hk domain.HotkeyConfig) (HotkeyUpdateResponse, error) {
	cfg := a.InitialSettings()
	cfg.Hotkeys = hk

	var res platform.HotkeyResult
	if a.deps.Hotkeys != nil {
		res = a.deps.Hotkeys.Update(hk)
	}
	a.mu.Lock()
	a.hotkeyStatus = res
	a.mu.Unlock()

	if err := a.persistSettings(cfg); err != nil {
		return HotkeyUpdateResponse{}, err
	}
	return HotkeyUpdateResponse{Settings: cfg, Status: res}, nil
}

func (a *App) HideToTray() {
	if a.deps.Window != nil {
		a.deps.Window.Hide()
	}
}

// --- Storage Import / Export / Custom Data Path ---

func (a *App) ExportData() (string, error) {
	dest, err := wailsRuntime.SaveFileDialog(a.ctx, wailsRuntime.SaveDialogOptions{
		Title:           "导出 PinTodo 待办数据",
		DefaultFilename: fmt.Sprintf("pintodo-backup-%s.json", time.Now().Format("20060102")),
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "JSON 文件 (*.json)", Pattern: "*.json"},
		},
	})
	if err != nil || dest == "" {
		return "", err
	}
	if err := a.store.ExportWorkspace(dest, a.svc.Snapshot()); err != nil {
		return "", err
	}
	return dest, nil
}

func (a *App) ImportData() (domain.WorkspaceData, error) {
	src, err := wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "导入 PinTodo 待办数据",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "JSON 文件 (*.json)", Pattern: "*.json"},
		},
	})
	if err != nil || src == "" {
		return a.svc.Snapshot(), err
	}
	imported, err := a.store.ImportWorkspace(src)
	if err != nil {
		return domain.WorkspaceData{}, fmt.Errorf("导入失败，请确认文件格式正确: %w", err)
	}
	snap := a.svc.ReplaceWorkspace(imported)
	if err := a.persistWorkspace(); err != nil {
		return domain.WorkspaceData{}, err
	}
	a.scheduler.Reschedule()
	a.emit(EventWorkspaceUpdated, snap)
	return snap, nil
}

func (a *App) PickDataFolder() (PickPathResult, error) {
	dir, err := wailsRuntime.OpenDirectoryDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择待办数据保存目录（如 OneDrive 同步目录）",
	})
	if err != nil || dir == "" {
		return PickPathResult{}, err
	}
	target := filepath.Join(dir, storage.DataFileName)
	return PickPathResult{
		Path:   target,
		Exists: storage.FileExists(target),
	}, nil
}

func (a *App) SwitchDataPath(newPath string, loadExisting bool) (BootstrapState, error) {
	cfg := a.InitialSettings()
	cfg.DataPath = newPath
	resolved := storage.ResolveDataPath(cfg, a.appDir)

	if loadExisting && storage.FileExists(resolved) {
		loaded, warn, err := a.store.LoadWorkspace(resolved)
		if err != nil {
			return BootstrapState{}, err
		}
		a.svc.ReplaceWorkspace(loaded)
		a.mu.Lock()
		a.dataPath = resolved
		a.warning = warn
		a.mu.Unlock()
	} else {
		if err := a.store.SaveWorkspace(resolved, a.svc.Snapshot()); err != nil {
			return BootstrapState{}, err
		}
		a.mu.Lock()
		a.dataPath = resolved
		a.warning = ""
		a.mu.Unlock()
	}

	if err := a.persistSettings(cfg); err != nil {
		return BootstrapState{}, err
	}
	a.scheduler.Reschedule()
	a.emitWorkspace()
	return a.Bootstrap(), nil
}

func (a *App) SendTestToast() error {
	if a.deps.Notifier == nil {
		return nil
	}
	now := time.Now()
	due := now.Add(10 * time.Minute)
	snap := a.svc.Snapshot()
	var sample domain.Task
	found := false
	for _, t := range snap.Tasks {
		if !t.Completed {
			sample = t
			found = true
			break
		}
	}
	if !found {
		sample = domain.Task{
			ID:     "test-preview",
			ListID: snap.ActiveListID,
			Title:  "PinTodo 通知测试（点击可打开或稍后提醒）",
			DueAt:  &due,
		}
	}
	return a.deps.Notifier.NotifyTask(sample, a.svc.ListNameByID(sample.ListID))
}
