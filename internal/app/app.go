package app

import (
	"context"
	"fmt"
	"log"
	"sync"
	"sync/atomic"
	"time"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"pintodo/internal/domain"
	"pintodo/internal/license"
	"pintodo/internal/platform"
	"pintodo/internal/reminder"
	"pintodo/internal/storage"
	"pintodo/internal/syncer"
	"pintodo/internal/updater"
)

const WindowTitle = "PinTodo"

type Deps struct {
	Window      platform.WindowController
	Tray        platform.TrayController
	Hotkeys     platform.HotkeyManager
	AutoStarter platform.AutoStarter
	Notifier    platform.Notifier
	Shell       platform.ShellOpener
	IconICO     []byte
}

type SyncState struct {
	Syncing    bool   `json:"syncing"`
	LastSyncAt string `json:"lastSyncAt,omitempty"`
	LastError  string `json:"lastError,omitempty"`
}

type App struct {
	ctx          context.Context
	deps         Deps
	store        *storage.Store
	appDir       string
	settingsPath string

	mu            sync.RWMutex
	settings      domain.Settings
	dataPath      string
	warning       string
	hotkeyStatus  platform.HotkeyResult
	pendingActs   []platform.IPCAction
	edgePreview   bool
	ready         bool
	licenseStatus license.Status
	syncState     SyncState
	updateInfo    *updater.UpdateInfo

	svc          *domain.Service
	scheduler    *reminder.Scheduler
	verifier     *license.Verifier
	davClient    *syncer.WebDAVClient
	updateCheck  *updater.Checker
	syncStopCh   chan struct{}
	syncResetCh  chan struct{}
	quitting     atomic.Bool
}

func New(deps Deps) *App {
	appDir, err := storage.DefaultAppDataDir()
	if err != nil {
		appDir = "."
	}
	st := storage.NewStore()
	settingsPath := storage.ResolveSettingsPath(appDir)
	cfg, err := st.LoadSettings(settingsPath)
	if err != nil {
		log.Printf("app: load settings fallback to default: %v", err)
		cfg = domain.DefaultSettings()
	}
	dataPath := storage.ResolveDataPath(cfg, appDir)
	ws, warn, err := st.LoadWorkspace(dataPath)
	if err != nil {
		log.Printf("app: load workspace fallback to default: %v", err)
		ws = domain.NewDefaultWorkspace(time.Now())
	}

	svc := domain.NewService(&ws, time.Now)
	verifier := license.NewDefaultVerifier()
	licStatus := license.FreeStatus()
	if cfg.LicenseKey != "" {
		if stLic, err := verifier.VerifyOffline(cfg.LicenseKey); err == nil {
			licStatus = stLic
		} else {
			licStatus = stLic
			licStatus.Error = err.Error()
		}
	}

	a := &App{
		deps:          deps,
		store:         st,
		appDir:        appDir,
		settingsPath:  settingsPath,
		settings:      cfg,
		dataPath:      dataPath,
		warning:       warn,
		licenseStatus: licStatus,
		svc:           svc,
		verifier:      verifier,
		davClient:     syncer.NewWebDAVClient(nil),
		updateCheck:   updater.NewChecker(nil),
		syncStopCh:    make(chan struct{}),
		syncResetCh:   make(chan struct{}, 1),
	}

	a.scheduler = reminder.NewScheduler(svc, reminder.RealClock{}, deps.Notifier, func() {
		a.persistWorkspace()
		a.emitWorkspace()
	})

	return a
}

func (a *App) InitialSettings() domain.Settings {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.settings
}

func (a *App) QueueIPCAction(act platform.IPCAction) {
	a.mu.Lock()
	if !a.ready {
		a.pendingActs = append(a.pendingActs, act)
		a.mu.Unlock()
		return
	}
	a.mu.Unlock()
	a.handleIPCAction(act)
}

func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	cfg := a.InitialSettings()
	locale := a.resolveLocale(cfg.Language)

	if a.deps.Notifier != nil {
		a.deps.Notifier.SetLocale(locale)
		go func() {
			if err := a.deps.Notifier.Init(); err != nil {
				log.Printf("app: notifier init error: %v", err)
			}
		}()
	}

	if a.deps.AutoStarter != nil {
		if err := a.deps.AutoStarter.Sync(cfg.AutoStart); err != nil {
			log.Printf("app: autostart sync error: %v", err)
		}
	}

	if a.deps.Tray != nil {
		a.deps.Tray.SetLocale(locale)
		if err := a.deps.Tray.Start(a.deps.IconICO, platform.TrayCallbacks{
			OnShow:         a.showAndFocus,
			OnTogglePin:    func() { _, _ = a.TogglePinMode() },
			OnToggleLock:   func() { _, _ = a.TogglePositionLock() },
			OnOpenSettings: a.openSettingsFromOS,
			OnQuit:         a.QuitApp,
		}); err != nil {
			log.Printf("app: tray start failed: %v", err)
		}
		a.deps.Tray.UpdateState(cfg.PinMode, cfg.PositionLocked)
	}

	if a.deps.Hotkeys != nil {
		res := a.deps.Hotkeys.Start(cfg.Hotkeys, platform.HotkeyCallbacks{
			OnQuickAdd:  a.focusQuickAddFromOS,
			OnTogglePin: func() { _, _ = a.TogglePinMode() },
		})
		a.mu.Lock()
		a.hotkeyStatus = res
		a.mu.Unlock()
	}
}

func (a *App) DomReady(ctx context.Context) {
	a.ctx = ctx
	cfg := a.InitialSettings()

	if a.deps.Window != nil {
		if err := a.deps.Window.Attach(WindowTitle, cfg, platform.WindowCallbacks{
			OnBoundsChanged:     a.onWindowBoundsChanged,
			OnEdgeDockedChanged: a.onEdgeDockedChanged,
			OnEdgeHiddenChanged: a.onEdgeHiddenChanged,
			OnPowerResume: func() {
				a.scheduler.TriggerCatchUp()
			},
			OnSystemThemeChanged: func(isDark bool) {
				cur := a.InitialSettings()
				if cur.Theme == domain.ThemeSystem {
					a.deps.Window.SetDarkMode(isDark)
				}
				a.emit(EventSystemThemeChanged, isDark)
			},
			OnTaskbarCreated: func() {
				if a.deps.Tray != nil {
					a.deps.Tray.Recreate()
				}
			},
		}); err != nil {
			log.Printf("app: window attach failed: %v", err)
		}
	}

	// Drain queued IPC actions (e.g. cold-launched from Toast click).
	a.mu.Lock()
	a.ready = true
	queued := append([]platform.IPCAction(nil), a.pendingActs...)
	a.pendingActs = nil
	a.mu.Unlock()

	for _, act := range queued {
		a.handleIPCAction(act)
	}

	// Listen for native Windows Explorer file/folder drops onto the widget.
	wailsRuntime.OnFileDrop(ctx, func(_, _ int, paths []string) {
		if len(paths) > 0 {
			a.emit(EventFilesDropped, paths)
		}
	})

	a.scheduler.Start()
	// Slight delay so Toast AUMID registration completes before catch-up fires.
	go func() {
		time.Sleep(1500 * time.Millisecond)
		a.scheduler.TriggerCatchUp()
	}()

	// Re-validate online LemonSqueezy license keys in background if saved key isn't offline Ed25519.
	if cfg.LicenseKey != "" && !a.isPro() && !hasOfflinePrefix(cfg.LicenseKey) {
		go func(k string) {
			ctxCheck, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			defer cancel()
			if stLic, err := a.verifier.Verify(ctxCheck, k); err == nil && stLic.Active {
				a.mu.Lock()
				a.licenseStatus = stLic
				a.mu.Unlock()
				a.emit(EventLicenseUpdated, stLic)
			}
		}(cfg.LicenseKey)
	}

	// Start background WebDAV auto-sync loop (only runs when Pro + WebDAV enabled + interval > 0).
	go a.webdavSyncLoop()

	// Check for newer GitHub releases once on startup (non-blocking).
	go func() {
		time.Sleep(4 * time.Second)
		if info, err := a.CheckForUpdates(); err == nil && info.HasUpdate {
			a.emit(EventUpdateAvailable, info)
		}
	}()
}

func (a *App) BeforeClose(ctx context.Context) bool {
	if a.quitting.Load() {
		return false
	}
	if a.deps.Window != nil {
		a.deps.Window.Hide()
	}
	return true
}

func (a *App) Shutdown(ctx context.Context) {
	select {
	case <-a.syncStopCh:
	default:
		close(a.syncStopCh)
	}
	a.scheduler.Stop()
	if a.deps.Hotkeys != nil {
		a.deps.Hotkeys.Stop()
	}
	if a.deps.Tray != nil {
		a.deps.Tray.Stop()
	}
	if a.deps.Window != nil {
		a.deps.Window.Close()
	}
}

func (a *App) QuitApp() {
	a.quitting.Store(true)
	if a.ctx != nil {
		wailsRuntime.Quit(a.ctx)
	}
}

func (a *App) handleIPCAction(act platform.IPCAction) {
	switch act.Action {
	case "snooze":
		mins := act.Minutes
		if mins <= 0 {
			mins = 10
		}
		if _, err := a.SnoozeTask(act.TaskID, mins); err != nil {
			log.Printf("app: ipc snooze failed for %s: %v", act.TaskID, err)
		}
	case "complete":
		if _, err := a.SetTaskCompleted(act.TaskID, true); err != nil {
			log.Printf("app: ipc complete failed for %s: %v", act.TaskID, err)
		}
	case "open":
		a.showAndFocus()
		if act.TaskID != "" {
			if task, ok := a.svc.FindTask(act.TaskID); ok {
				_ = a.svc.SetActiveList(task.ListID)
				a.persistWorkspace()
				a.emitWorkspace()
				a.emit(EventHighlightTask, task.ID)
			}
		}
	case "reload":
		// Triggered by PinTodo --mcp after mutating data.json on disk.
		a.mu.RLock()
		path := a.dataPath
		a.mu.RUnlock()
		if loaded, _, err := a.store.LoadWorkspace(path); err == nil {
			a.svc.ReplaceWorkspace(loaded)
			a.scheduler.Reschedule()
			a.emitWorkspace()
		}
	case "agent_notify":
		// Triggered by PinTodo --mcp when an AI agent marks a task as needs_input or notify=true.
		a.mu.RLock()
		path := a.dataPath
		a.mu.RUnlock()
		if loaded, _, err := a.store.LoadWorkspace(path); err == nil {
			a.svc.ReplaceWorkspace(loaded)
			a.scheduler.Reschedule()
			a.emitWorkspace()
		}
		if act.TaskID != "" && a.deps.Notifier != nil {
			if task, ok := a.svc.FindTask(act.TaskID); ok {
				label := a.svc.ListNameByID(task.ListID)
				if task.AgentSource != "" {
					label = task.AgentSource + " · " + label
				}
				go func(t domain.Task, l string) {
					if err := a.deps.Notifier.NotifyTask(t, l); err != nil {
						log.Printf("app: agent notify toast failed: %v", err)
					}
				}(task, label)
			}
		}
	}
}

func (a *App) showAndFocus() {
	if a.deps.Window != nil {
		a.deps.Window.ShowAndFocus()
	}
}

func (a *App) focusQuickAddFromOS() {
	a.mu.RLock()
	collapsed := a.settings.Collapsed
	a.mu.RUnlock()
	if collapsed {
		_, _ = a.ToggleCollapse()
	}
	a.showAndFocus()
	a.emit(EventFocusQuickAdd, true)
}

func (a *App) openSettingsFromOS() {
	a.mu.RLock()
	collapsed := a.settings.Collapsed
	a.mu.RUnlock()
	if collapsed {
		_, _ = a.ToggleCollapse()
	}
	a.showAndFocus()
	a.emit(EventOpenSettings, true)
}

func (a *App) onWindowBoundsChanged(bounds domain.WindowBounds) {
	a.mu.Lock()
	if a.edgePreview {
		a.mu.Unlock()
		return
	}
	a.settings.Bounds = bounds
	if !a.settings.Collapsed && bounds.Width >= 300 && bounds.Height >= 260 {
		a.settings.ExpandedHeight = bounds.Height
		a.settings.ExpandedBounds = bounds
	}
	cfg := a.settings
	a.mu.Unlock()

	if err := a.store.SaveSettings(a.settingsPath, cfg); err != nil {
		log.Printf("app: save bounds failed: %v", err)
	}
	a.emit(EventSettingsUpdated, cfg)
}

func (a *App) onEdgeDockedChanged(docked bool, side string, expandedBounds domain.WindowBounds) {
	a.mu.Lock()
	a.settings.EdgeDocked = docked
	if side == "left" || side == "right" || side == "top" {
		a.settings.DockSide = side
	}
	if expandedBounds.Width >= 300 && expandedBounds.Height >= 260 {
		a.settings.Bounds = expandedBounds
		a.settings.ExpandedBounds = expandedBounds
		a.settings.ExpandedHeight = expandedBounds.Height
	}
	cfg := a.settings
	a.mu.Unlock()

	if err := a.store.SaveSettings(a.settingsPath, cfg); err != nil {
		log.Printf("app: save edge dock state failed: %v", err)
	}
	a.emit(EventSettingsUpdated, cfg)
}

func (a *App) onEdgeHiddenChanged(hidden bool) {
	a.mu.Lock()
	a.edgePreview = !hidden && (a.settings.EdgeDocked || (a.settings.Collapsed && a.settings.CollapseStyle == domain.CollapseStyleCapsule))
	a.mu.Unlock()
	a.emit(EventEdgeHiddenChanged, hidden)
}

func (a *App) persistWorkspace() error {
	a.mu.RLock()
	path := a.dataPath
	a.mu.RUnlock()
	if err := a.store.SaveWorkspace(path, a.svc.Snapshot()); err != nil {
		log.Printf("app: save workspace failed: %v", err)
		return err
	}
	return nil
}

func (a *App) persistSettings(cfg domain.Settings) error {
	norm := domain.NormalizeSettings(cfg)
	a.mu.Lock()
	a.settings = norm
	a.mu.Unlock()
	if err := a.store.SaveSettings(a.settingsPath, norm); err != nil {
		log.Printf("app: save settings failed: %v", err)
		return err
	}
	a.emit(EventSettingsUpdated, norm)
	return nil
}

func (a *App) emitWorkspace() {
	a.emit(EventWorkspaceUpdated, a.svc.Snapshot())
}

func (a *App) emit(eventName string, data any) {
	if a.ctx != nil {
		wailsRuntime.EventsEmit(a.ctx, eventName, data)
	}
}

func (a *App) resolveDarkTheme(mode domain.ThemeMode) bool {
	switch mode {
	case domain.ThemeDark:
		return true
	case domain.ThemeLight:
		return false
	default:
		if a.deps.Window != nil {
			return a.deps.Window.IsSystemDarkTheme()
		}
		return true
	}
}

func (a *App) resolveLocale(mode domain.LanguageMode) string {
	switch mode {
	case domain.LanguageEn:
		return "en"
	case domain.LanguageZh:
		return "zh"
	default:
		return platform.SystemLocale()
	}
}

func (a *App) isPro() bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.licenseStatus.Active && a.licenseStatus.Tier == license.TierPro
}

func (a *App) requirePro(feature string) error {
	if a.isPro() {
		return nil
	}
	if a.resolveLocale(a.InitialSettings().Language) == "en" {
		return fmt.Errorf("%w: %s requires PinTodo Pro", domain.ErrProRequired, feature)
	}
	return fmt.Errorf("%w：%s 需要激活 PinTodo Pro", domain.ErrProRequired, feature)
}

func hasOfflinePrefix(k string) bool {
	return len(k) >= len(license.KeyPrefix) && k[:len(license.KeyPrefix)] == license.KeyPrefix
}

func (a *App) triggerSyncReset() {
	select {
	case a.syncResetCh <- struct{}{}:
	default:
	}
}

func (a *App) webdavSyncLoop() {
	for {
		cfg := a.InitialSettings()
		interval := time.Duration(cfg.WebDAV.IntervalMinutes) * time.Minute
		if !cfg.WebDAV.Enabled || cfg.WebDAV.Endpoint == "" || interval <= 0 {
			select {
			case <-a.syncStopCh:
				return
			case <-a.syncResetCh:
				continue
			}
		}

		timer := time.NewTimer(interval)
		select {
		case <-a.syncStopCh:
			timer.Stop()
			return
		case <-a.syncResetCh:
			timer.Stop()
			continue
		case <-timer.C:
			if a.isPro() {
				_, _ = a.SyncWebDAVNow()
			}
		}
	}
}
