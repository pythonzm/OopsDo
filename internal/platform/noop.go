package platform

import "pintodo/internal/domain"

type NoopWindow struct {
	bounds domain.WindowBounds
}

func (n *NoopWindow) Attach(_ string, initial domain.Settings, _ WindowCallbacks) error {
	n.bounds = initial.Bounds
	return nil
}
func (n *NoopWindow) ApplyPinMode(domain.PinMode) error { return nil }
func (n *NoopWindow) SetPositionLocked(bool)            {}
func (n *NoopWindow) SetAutoEdgeHide(bool)              {}
func (n *NoopWindow) SetEdgeHold(bool)                  {}
func (n *NoopWindow) UndockEdge(expandedBounds domain.WindowBounds) (domain.WindowBounds, error) {
	n.bounds = expandedBounds
	return n.bounds, nil
}
func (n *NoopWindow) SetCollapsed(collapsed bool, style domain.CollapseStyle, expandedBounds domain.WindowBounds, dockSide string) (domain.WindowBounds, string, error) {
	if collapsed {
		if style == domain.CollapseStyleCapsule {
			n.bounds.Width = 40
			n.bounds.Height = 144
		} else {
			n.bounds.Height = 44
		}
	} else {
		n.bounds = expandedBounds
	}
	if dockSide == "" {
		dockSide = "right"
	}
	return n.bounds, dockSide, nil
}
func (n *NoopWindow) SetEdgePreview(open bool, expandedBounds domain.WindowBounds, _ string) (domain.WindowBounds, error) {
	if open {
		return expandedBounds, nil
	}
	return n.bounds, nil
}
func (n *NoopWindow) AnchorToCorner(_ domain.AnchorCorner) (domain.WindowBounds, error) {
	return n.bounds, nil
}
func (n *NoopWindow) SetDarkMode(bool)                        {}
func (n *NoopWindow) ShowAndFocus()                           {}
func (n *NoopWindow) Hide()                                   {}
func (n *NoopWindow) GetBounds() (domain.WindowBounds, error) { return n.bounds, nil }
func (n *NoopWindow) ClampToWorkArea() (domain.WindowBounds, error) {
	return n.bounds, nil
}
func (n *NoopWindow) IsSystemDarkTheme() bool { return true }
func (n *NoopWindow) Close()                  {}

type NoopShellOpener struct{}

func (NoopShellOpener) OpenLink(string) error { return nil }

type NoopTray struct{}

func (NoopTray) Start([]byte, TrayCallbacks) error { return nil }
func (NoopTray) UpdateState(domain.PinMode, bool)  {}
func (NoopTray) SetLocale(string)                  {}
func (NoopTray) Recreate()                         {}
func (NoopTray) Stop()                             {}

type NoopHotkeys struct{}

func (NoopHotkeys) Start(domain.HotkeyConfig, HotkeyCallbacks) HotkeyResult { return HotkeyResult{} }
func (NoopHotkeys) Update(domain.HotkeyConfig) HotkeyResult                 { return HotkeyResult{} }
func (NoopHotkeys) Stop()                                                   {}

type NoopAutoStarter struct{}

func (NoopAutoStarter) SetEnabled(bool) error { return nil }
func (NoopAutoStarter) Sync(bool) error       { return nil }

type NoopNotifier struct{}

func (NoopNotifier) Init() error                              { return nil }
func (NoopNotifier) SetLocale(string)                         {}
func (NoopNotifier) NotifyTask(domain.Task, string) error     { return nil }
func (NoopNotifier) NotifyMissedSummary([]domain.Task) error  { return nil }
func (NoopNotifier) NotifyFocusFinished(string, string) error { return nil }
