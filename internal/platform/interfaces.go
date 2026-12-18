package platform

import "pintodo/internal/domain"

type IPCAction struct {
	Action  string `json:"action"` // "open" | "snooze" | "complete"
	TaskID  string `json:"taskId,omitempty"`
	Minutes int    `json:"minutes,omitempty"`
}

type WindowCallbacks struct {
	OnBoundsChanged      func(bounds domain.WindowBounds)
	OnPowerResume        func()
	OnSystemThemeChanged func(isDark bool)
	OnTaskbarCreated     func()
}

type WindowController interface {
	Attach(windowTitle string, initial domain.Settings, cb WindowCallbacks) error
	ApplyPinMode(mode domain.PinMode) error
	SetPositionLocked(locked bool)
	SetCollapsed(collapsed bool, expandedHeight int) (domain.WindowBounds, error)
	SetDarkMode(dark bool)
	ShowAndFocus()
	Hide()
	GetBounds() (domain.WindowBounds, error)
	ClampToWorkArea() (domain.WindowBounds, error)
	IsSystemDarkTheme() bool
	Close()
}

type TrayCallbacks struct {
	OnShow         func()
	OnTogglePin    func()
	OnToggleLock   func()
	OnOpenSettings func()
	OnQuit         func()
}

type TrayController interface {
	Start(iconICO []byte, cb TrayCallbacks) error
	UpdateState(pinMode domain.PinMode, locked bool)
	Recreate()
	Stop()
}

type HotkeyCallbacks struct {
	OnQuickAdd  func()
	OnTogglePin func()
}

type HotkeyResult struct {
	QuickAddErr  string `json:"quickAddErr,omitempty"`
	TogglePinErr string `json:"togglePinErr,omitempty"`
}

type HotkeyManager interface {
	Start(cfg domain.HotkeyConfig, cb HotkeyCallbacks) HotkeyResult
	Update(cfg domain.HotkeyConfig) HotkeyResult
	Stop()
}

type AutoStarter interface {
	SetEnabled(enabled bool) error
	Sync(enabled bool) error
}

type Notifier interface {
	Init() error
	NotifyTask(task domain.Task, listName string) error
	NotifyMissedSummary(tasks []domain.Task) error
}
