package platform

import "pintodo/internal/domain"

type IPCAction struct {
	Action  string `json:"action"` // "open" | "snooze" | "complete" | "reload" | "agent_notify"
	TaskID  string `json:"taskId,omitempty"`
	Minutes int    `json:"minutes,omitempty"`
}

type WindowCallbacks struct {
	OnBoundsChanged      func(bounds domain.WindowBounds)
	OnEdgeDockedChanged  func(docked bool, side string, expandedBounds domain.WindowBounds)
	OnEdgeHiddenChanged  func(hidden bool)
	OnPowerResume        func()
	OnSystemThemeChanged func(isDark bool)
	OnTaskbarCreated     func()
}

type WindowController interface {
	Attach(windowTitle string, initial domain.Settings, cb WindowCallbacks) error
	ApplyPinMode(mode domain.PinMode) error
	SetPositionLocked(locked bool)
	SetAutoEdgeHide(enabled bool)
	SetEdgeHold(hold bool)
	UndockEdge(expandedBounds domain.WindowBounds) (domain.WindowBounds, error)
	SetCollapsed(collapsed bool, style domain.CollapseStyle, expandedBounds domain.WindowBounds, dockSide string) (domain.WindowBounds, string, error)
	SetEdgePreview(open bool, expandedBounds domain.WindowBounds, dockSide string) (domain.WindowBounds, error)
	AnchorToCorner(corner domain.AnchorCorner) (domain.WindowBounds, error)
	SetDarkMode(dark bool)
	ShowAndFocus()
	Hide()
	GetBounds() (domain.WindowBounds, error)
	ClampToWorkArea() (domain.WindowBounds, error)
	IsSystemDarkTheme() bool
	Close()
}

type ShellOpener interface {
	OpenLink(target string) error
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
	SetLocale(locale string)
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
	SetLocale(locale string)
	NotifyTask(task domain.Task, listName string) error
	NotifyMissedSummary(tasks []domain.Task) error
	NotifyFocusFinished(title, body string) error
}
