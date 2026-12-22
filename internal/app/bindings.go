package app

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"pintodo/internal/domain"
	"pintodo/internal/license"
	"pintodo/internal/mcp"
	"pintodo/internal/platform"
	"pintodo/internal/storage"
	"pintodo/internal/syncer"
	"pintodo/internal/updater"
)

type BootstrapState struct {
	Workspace        domain.WorkspaceData  `json:"workspace"`
	Settings         domain.Settings       `json:"settings"`
	ResolvedDataPath string                `json:"resolvedDataPath"`
	SystemDark       bool                  `json:"systemDark"`
	Warning          string                `json:"warning,omitempty"`
	HotkeyStatus     platform.HotkeyResult `json:"hotkeyStatus"`
	CanUndo          bool                  `json:"canUndo"`
	EdgeHidden       bool                  `json:"edgeHidden"`
	License          license.Status        `json:"license"`
	PurchaseLinks    license.PurchaseLinks `json:"purchaseLinks"`
	SyncState        SyncState             `json:"syncState"`
	AppVersion       string                `json:"appVersion"`
	UpdateInfo       *updater.UpdateInfo   `json:"updateInfo,omitempty"`
}

type UndoResponse struct {
	Workspace   domain.WorkspaceData `json:"workspace"`
	UndoneLabel string               `json:"undoneLabel"`
	CanUndo     bool                 `json:"canUndo"`
}

type RescheduleResponse struct {
	Workspace domain.WorkspaceData `json:"workspace"`
	Count     int                  `json:"count"`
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
	preview := a.edgePreview
	lic := a.licenseStatus
	ss := a.syncState
	upd := a.updateInfo
	a.mu.RUnlock()

	sysDark := true
	if a.deps.Window != nil {
		sysDark = a.deps.Window.IsSystemDarkTheme()
	}
	startHidden := (cfg.Collapsed && cfg.CollapseStyle == domain.CollapseStyleCapsule) ||
		(cfg.EdgeDocked && cfg.AutoEdgeHide && !cfg.Collapsed)
	return BootstrapState{
		Workspace:        a.svc.Snapshot(),
		Settings:         cfg,
		ResolvedDataPath: dataPath,
		SystemDark:       sysDark,
		Warning:          warn,
		HotkeyStatus:     hk,
		CanUndo:          a.svc.CanUndo(),
		EdgeHidden:       startHidden && !preview,
		License:          lic,
		PurchaseLinks:    license.DefaultPurchaseLinks(),
		SyncState:        ss,
		AppVersion:       updater.CurrentVersion,
		UpdateInfo:       upd,
	}
}

func (a *App) Undo() (UndoResponse, error) {
	ws, label, err := a.svc.Undo()
	if err != nil {
		return UndoResponse{}, err
	}
	if err := a.persistWorkspace(); err != nil {
		return UndoResponse{}, err
	}
	a.scheduler.Reschedule()
	a.emit(EventWorkspaceUpdated, ws)
	return UndoResponse{
		Workspace:   ws,
		UndoneLabel: label,
		CanUndo:     a.svc.CanUndo(),
	}, nil
}

func (a *App) DismissWarning() {
	a.mu.Lock()
	a.warning = ""
	a.mu.Unlock()
}

// --- Lists ---

func (a *App) CreateList(name string) (domain.WorkspaceData, error) {
	if !a.isPro() && len(a.svc.Snapshot().Lists) >= domain.FreeMaxLists {
		return domain.WorkspaceData{}, a.requirePro("Unlimited lists")
	}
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
	if in.Recurrence != nil && in.Recurrence.IsActive() {
		if err := a.requirePro("Recurring tasks"); err != nil {
			return domain.WorkspaceData{}, err
		}
	}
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

func (a *App) BatchCreateTasks(inputs []domain.CreateTaskInput) (domain.WorkspaceData, error) {
	if _, err := a.svc.BatchCreateTasks(inputs); err != nil {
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

func (a *App) RescheduleOverdue(listID, targetDay string) (RescheduleResponse, error) {
	count, err := a.svc.RescheduleOverdue(listID, targetDay)
	if err != nil {
		return RescheduleResponse{}, err
	}
	if count > 0 {
		if err := a.persistWorkspace(); err != nil {
			return RescheduleResponse{}, err
		}
		a.scheduler.Reschedule()
	}
	snap := a.svc.Snapshot()
	a.emit(EventWorkspaceUpdated, snap)
	return RescheduleResponse{Workspace: snap, Count: count}, nil
}

func (a *App) AddTaskLink(taskID, label, target string) (domain.WorkspaceData, error) {
	if _, err := a.svc.AddTaskLink(taskID, label, target); err != nil {
		return domain.WorkspaceData{}, err
	}
	if err := a.persistWorkspace(); err != nil {
		return domain.WorkspaceData{}, err
	}
	snap := a.svc.Snapshot()
	a.emit(EventWorkspaceUpdated, snap)
	return snap, nil
}

func (a *App) DeleteTaskLink(taskID, linkID string) (domain.WorkspaceData, error) {
	if _, err := a.svc.DeleteTaskLink(taskID, linkID); err != nil {
		return domain.WorkspaceData{}, err
	}
	if err := a.persistWorkspace(); err != nil {
		return domain.WorkspaceData{}, err
	}
	snap := a.svc.Snapshot()
	a.emit(EventWorkspaceUpdated, snap)
	return snap, nil
}

func (a *App) OpenLink(target string) error {
	if a.deps.Shell == nil {
		return nil
	}
	return a.deps.Shell.OpenLink(target)
}

func (a *App) PickAttachmentFile() (string, error) {
	return wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择要关联到待办的文件",
	})
}

func (a *App) UpdateTask(taskID string, in domain.UpdateTaskInput) (domain.WorkspaceData, error) {
	if in.RecurrenceSet && in.Recurrence != nil && in.Recurrence.IsActive() {
		if err := a.requirePro("Recurring tasks"); err != nil {
			return domain.WorkspaceData{}, err
		}
	}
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
		if cur, err := a.deps.Window.GetBounds(); err == nil && cur.Width >= 300 && cur.Height >= 260 {
			cfg.ExpandedHeight = cur.Height
			cfg.ExpandedBounds = cur
		}
	}
	cfg.Collapsed = nextCollapsed

	a.mu.Lock()
	a.edgePreview = false
	a.mu.Unlock()

	if a.deps.Window != nil {
		if newBounds, side, err := a.deps.Window.SetCollapsed(nextCollapsed, cfg.CollapseStyle, cfg.ExpandedBounds, cfg.DockSide); err == nil {
			cfg.Bounds = newBounds
			if side != "" {
				cfg.DockSide = side
			}
		}
	}
	if err := a.persistSettings(cfg); err != nil {
		return domain.Settings{}, err
	}
	return cfg, nil
}

func (a *App) SetCollapseStyle(style string) (domain.Settings, error) {
	cs := domain.CollapseStyle(style)
	if !cs.Valid() {
		return domain.Settings{}, fmt.Errorf("invalid collapse style: %s", style)
	}
	cfg := a.InitialSettings()
	cfg.CollapseStyle = cs
	if cfg.Collapsed && a.deps.Window != nil {
		if newBounds, side, err := a.deps.Window.SetCollapsed(true, cs, cfg.ExpandedBounds, cfg.DockSide); err == nil {
			cfg.Bounds = newBounds
			if side != "" {
				cfg.DockSide = side
			}
		}
	}
	if err := a.persistSettings(cfg); err != nil {
		return domain.Settings{}, err
	}
	return cfg, nil
}

func (a *App) SetEdgePreview(open bool) error {
	cfg := a.InitialSettings()
	eligible := (cfg.EdgeDocked && cfg.AutoEdgeHide) || (cfg.Collapsed && cfg.CollapseStyle == domain.CollapseStyleCapsule)
	if !eligible {
		return nil
	}
	a.mu.Lock()
	a.edgePreview = open
	a.mu.Unlock()
	if a.deps.Window != nil {
		_, err := a.deps.Window.SetEdgePreview(open, cfg.ExpandedBounds, cfg.DockSide)
		return err
	}
	return nil
}

func (a *App) SetAutoEdgeHide(enabled bool) (domain.Settings, error) {
	cfg := a.InitialSettings()
	cfg.AutoEdgeHide = enabled
	if !enabled {
		cfg.EdgeDocked = false
	}
	if a.deps.Window != nil {
		a.deps.Window.SetAutoEdgeHide(enabled)
	}
	if err := a.persistSettings(cfg); err != nil {
		return domain.Settings{}, err
	}
	return cfg, nil
}

func (a *App) SetEdgeHold(hold bool) {
	if a.deps.Window != nil {
		a.deps.Window.SetEdgeHold(hold)
	}
}

func (a *App) UndockEdge() (domain.Settings, error) {
	cfg := a.InitialSettings()
	cfg.EdgeDocked = false
	cfg.Collapsed = false
	a.mu.Lock()
	a.edgePreview = false
	a.mu.Unlock()
	if a.deps.Window != nil {
		if b, err := a.deps.Window.UndockEdge(cfg.ExpandedBounds); err == nil {
			cfg.Bounds = b
			cfg.ExpandedBounds = b
			cfg.ExpandedHeight = b.Height
		}
	}
	if err := a.persistSettings(cfg); err != nil {
		return domain.Settings{}, err
	}
	return cfg, nil
}

func (a *App) AnchorCorner(corner string) (domain.Settings, error) {
	ac := domain.AnchorCorner(corner)
	if !ac.Valid() {
		return domain.Settings{}, fmt.Errorf("invalid anchor corner: %s", corner)
	}
	cfg := a.InitialSettings()
	cfg.Collapsed = false
	cfg.EdgeDocked = false
	a.mu.Lock()
	a.edgePreview = false
	a.mu.Unlock()
	if a.deps.Window != nil {
		b, err := a.deps.Window.AnchorToCorner(ac)
		if err != nil {
			return domain.Settings{}, err
		}
		cfg.Bounds = b
		cfg.ExpandedBounds = b
		cfg.ExpandedHeight = b.Height
	}
	if err := a.persistSettings(cfg); err != nil {
		return domain.Settings{}, err
	}
	return cfg, nil
}

func (a *App) SetFocusOpaque(enabled bool) (domain.Settings, error) {
	cfg := a.InitialSettings()
	cfg.FocusOpaque = enabled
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

func (a *App) SetLanguage(lang string) (domain.Settings, error) {
	lm := domain.LanguageMode(lang)
	if !lm.Valid() {
		return domain.Settings{}, fmt.Errorf("%w: %s", domain.ErrInvalidLanguage, lang)
	}
	cfg := a.InitialSettings()
	cfg.Language = lm
	eff := a.resolveLocale(lm)
	if a.deps.Tray != nil {
		a.deps.Tray.SetLocale(eff)
	}
	if a.deps.Notifier != nil {
		a.deps.Notifier.SetLocale(eff)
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
		sampleTitle := "PinTodo 通知测试（点击可打开或稍后提醒）"
		if a.resolveLocale(a.InitialSettings().Language) == "en" {
			sampleTitle = "PinTodo test notification (click to open or snooze)"
		}
		sample = domain.Task{
			ID:     "test-preview",
			ListID: snap.ActiveListID,
			Title:  sampleTitle,
			DueAt:  &due,
		}
	}
	return a.deps.Notifier.NotifyTask(sample, a.svc.ListNameByID(sample.ListID))
}

// --- Focus Timer Notification ---

func (a *App) NotifyFocusFinished(taskTitle, mode string) error {
	if a.deps.Notifier == nil {
		return nil
	}
	isEn := a.resolveLocale(a.InitialSettings().Language) == "en"
	var title, body string
	if mode == "break" {
		if isEn {
			title = "Break complete"
			body = "Ready for the next focus session."
		} else {
			title = "休息结束"
			body = "准备好开启下一轮专注了吗？"
		}
	} else {
		trimmed := strings.TrimSpace(taskTitle)
		if isEn {
			title = "Focus session complete"
			if trimmed != "" {
				body = fmt.Sprintf("Finished focus block for: %s", trimmed)
			} else {
				body = "Take a short break!"
			}
		} else {
			title = "专注计时完成"
			if trimmed != "" {
				body = fmt.Sprintf("已完成一轮专注：%s", trimmed)
			} else {
				body = "适当休息一下吧！"
			}
		}
	}
	return a.deps.Notifier.NotifyFocusFinished(title, body)
}

// --- One-Click MCP Client Installer ---

func (a *App) DetectMCPClients() []mcp.ClientStatus {
	return mcp.DetectClients(mcp.DefaultClientEnv())
}

func (a *App) InstallMCPClient(clientID string) (mcp.ClientStatus, error) {
	if err := a.requirePro("One-click MCP setup"); err != nil {
		return mcp.ClientStatus{}, err
	}
	return mcp.InstallClient(mcp.DefaultClientEnv(), mcp.ClientID(clientID))
}

func (a *App) UninstallMCPClient(clientID string) (mcp.ClientStatus, error) {
	return mcp.UninstallClient(mcp.DefaultClientEnv(), mcp.ClientID(clientID))
}

func (a *App) GetMCPConfigSnippet() string {
	return mcp.ConfigSnippet(mcp.DefaultClientEnv().ExePath)
}

// --- License Activation ---

func (a *App) GetLicenseStatus() license.Status {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.licenseStatus
}

func (a *App) ActivateLicense(rawKey string) (license.Status, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()

	st, err := a.verifier.Verify(ctx, rawKey)
	if err != nil || !st.Active {
		if err == nil {
			err = fmt.Errorf("invalid license key")
		}
		return st, err
	}

	cfg := a.InitialSettings()
	cfg.LicenseKey = strings.TrimSpace(rawKey)
	if err := a.persistSettings(cfg); err != nil {
		return st, err
	}

	a.mu.Lock()
	a.licenseStatus = st
	a.mu.Unlock()
	a.emit(EventLicenseUpdated, st)
	a.triggerSyncReset()
	return st, nil
}

func (a *App) DeactivateLicense() (license.Status, error) {
	cfg := a.InitialSettings()
	cfg.LicenseKey = ""
	if err := a.persistSettings(cfg); err != nil {
		return license.FreeStatus(), err
	}
	st := license.FreeStatus()
	a.mu.Lock()
	a.licenseStatus = st
	a.mu.Unlock()
	a.emit(EventLicenseUpdated, st)
	return st, nil
}

// --- WebDAV Cloud Sync ---

func (a *App) SaveWebDAVConfig(dav domain.WebDAVConfig) (domain.Settings, error) {
	if dav.Enabled {
		if err := a.requirePro("WebDAV sync"); err != nil {
			return domain.Settings{}, err
		}
	}
	cfg := a.InitialSettings()
	cfg.WebDAV = dav
	if err := a.persistSettings(cfg); err != nil {
		return domain.Settings{}, err
	}
	a.triggerSyncReset()
	return a.InitialSettings(), nil
}

func (a *App) TestWebDAVConnection(dav domain.WebDAVConfig) (string, error) {
	if err := a.requirePro("WebDAV sync"); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return a.davClient.TestConnection(ctx, dav)
}

func (a *App) SyncWebDAVNow() (syncer.SyncResult, error) {
	if err := a.requirePro("WebDAV sync"); err != nil {
		return syncer.SyncResult{}, err
	}
	cfg := a.InitialSettings()
	if strings.TrimSpace(cfg.WebDAV.Endpoint) == "" {
		return syncer.SyncResult{}, fmt.Errorf("WebDAV endpoint is empty")
	}

	a.mu.Lock()
	if a.syncState.Syncing {
		a.mu.Unlock()
		return syncer.SyncResult{}, fmt.Errorf("sync already in progress")
	}
	a.syncState.Syncing = true
	a.syncState.LastError = ""
	ssStart := a.syncState
	a.mu.Unlock()
	a.emit(EventSyncStatusUpdated, ssStart)

	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	merged, res, err := a.davClient.Sync(ctx, cfg.WebDAV, a.svc.Snapshot(), time.Now())
	if err != nil {
		a.mu.Lock()
		a.syncState.Syncing = false
		a.syncState.LastError = err.Error()
		ssErr := a.syncState
		a.mu.Unlock()
		a.emit(EventSyncStatusUpdated, ssErr)
		return syncer.SyncResult{}, err
	}

	if res.MergedChanged {
		a.svc.ReplaceWorkspace(merged)
		_ = a.persistWorkspace()
		a.scheduler.Reschedule()
		a.emitWorkspace()
	}

	a.mu.Lock()
	a.syncState.Syncing = false
	a.syncState.LastSyncAt = res.SyncedAt.Format(time.RFC3339)
	a.syncState.LastError = ""
	ssDone := a.syncState
	a.mu.Unlock()
	a.emit(EventSyncStatusUpdated, ssDone)
	return res, nil
}

// --- App Updates ---

func (a *App) CheckForUpdates() (updater.UpdateInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	info, err := a.updateCheck.Check(ctx, updater.CurrentVersion)
	if err != nil {
		return info, err
	}
	a.mu.Lock()
	cp := info
	a.updateInfo = &cp
	a.mu.Unlock()
	if info.HasUpdate {
		a.emit(EventUpdateAvailable, info)
	}
	return info, nil
}
