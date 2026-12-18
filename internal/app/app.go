package app

import (
	"context"
	"log"
	"sync"
	"sync/atomic"
	"time"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"pintodo/internal/domain"
	"pintodo/internal/platform"
	"pintodo/internal/reminder"
	"pintodo/internal/storage"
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

type App struct {
	ctx          context.Context
	deps         Deps
	store        *storage.Store
	appDir       string
	settingsPath string

	mu           sync.RWMutex
	settings     domain.Settings
	dataPath     string
	warning      string
	hotkeyStatus platform.HotkeyResult
	pendingActs  []platform.IPCAction
	edgePreview  bool
	ready        bool

	svc       *domain.Service
	scheduler *reminder.Scheduler
	quitting  atomic.Bool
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
	a := &App{
		deps:         deps,
		store:        st,
		appDir:       appDir,
		settingsPath: settingsPath,
		settings:     cfg,
		dataPath:     dataPath,
		warning:      warn,
		svc:          svc,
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

	if a.deps.Notifier != nil {
		go func() {
			if err := a.deps.Notifier.Init(); err != nil {
				log.Printf("app: notifier init error: %v", err)
			}
		}()
	}

	cfg := a.InitialSettings()
	if a.deps.AutoStarter != nil {
		if err := a.deps.AutoStarter.Sync(cfg.AutoStart); err != nil {
			log.Printf("app: autostart sync error: %v", err)
		}
	}

	if a.deps.Tray != nil {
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
