//go:build windows

package win32

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows/registry"

	"pintodo/internal/domain"
	"pintodo/internal/platform"
)

const subclassID = uintptr(0x50494E54) // "PINT"

// Window implements platform.WindowController on Windows 11 (24H2/25H2 build 26200+).
type Window struct {
	mu              sync.RWMutex
	hwnd            uintptr
	pinMode         domain.PinMode
	positionLocked  bool
	collapsed       bool
	collapseStyle   domain.CollapseStyle
	autoEdgeHide    bool
	edgeDocked      bool
	edgeHidden      bool
	edgeHold        bool
	isFocused       bool
	inSizeMove      bool
	moveEnded       bool
	selfMovingUntil time.Time
	dockSide        string
	expandedBounds  domain.WindowBounds
	capsuleBounds   domain.WindowBounds
	userHidden      bool
	cb              platform.WindowCallbacks

	wmTaskbarCreated uint32
	subclassProc     uintptr
	winEventProc     uintptr
	hookThreadID     uint32
	edgeStopCh       chan struct{}
	closeOnce        sync.Once
}

var (
	activeWindowMu sync.RWMutex
	activeWindow   *Window
)

// EnablePerMonitorV2DPI ensures crisp 1:1 native text/icon rendering on scaled Windows 11 displays
// even if launched without an embedded manifest.
func EnablePerMonitorV2DPI() {
	if procSetProcessDpiAwarenessContext.Find() == nil {
		procSetProcessDpiAwarenessContext.Call(DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2)
	}
}

func NewWindow() *Window {
	return &Window{
		pinMode:      domain.PinModeDesktop,
		autoEdgeHide: true,
		dockSide:     "right",
		edgeStopCh:   make(chan struct{}),
	}
}

func (w *Window) setWindowPosManaged(hwnd, insertAfter uintptr, b domain.WindowBounds, flags uintptr) {
	w.mu.Lock()
	w.selfMovingUntil = time.Now().Add(350 * time.Millisecond)
	w.mu.Unlock()
	procSetWindowPos.Call(
		hwnd,
		insertAfter,
		uintptr(int32(b.X)),
		uintptr(int32(b.Y)),
		uintptr(int32(b.Width)),
		uintptr(int32(b.Height)),
		flags,
	)
}

func (w *Window) Attach(windowTitle string, initial domain.Settings, cb platform.WindowCallbacks) error {
	hwnd := findAppHWND(windowTitle)
	if hwnd == 0 {
		return errors.New("could not locate PinTodo top-level HWND")
	}

	w.mu.Lock()
	w.hwnd = hwnd
	w.pinMode = initial.PinMode
	w.positionLocked = initial.PositionLocked
	w.collapsed = initial.Collapsed
	w.collapseStyle = initial.CollapseStyle
	w.autoEdgeHide = initial.AutoEdgeHide
	w.edgeDocked = initial.EdgeDocked && initial.AutoEdgeHide
	w.dockSide = initial.DockSide
	if w.dockSide != "left" && w.dockSide != "right" && w.dockSide != "top" {
		w.dockSide = "right"
	}
	w.expandedBounds = initial.ExpandedBounds
	w.cb = cb
	msg, _, _ := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(utf16Ptr("TaskbarCreated"))))
	w.wmTaskbarCreated = uint32(msg)
	w.mu.Unlock()

	activeWindowMu.Lock()
	activeWindow = w
	activeWindowMu.Unlock()

	// Strip WS_SYSMENU / MINIMIZEBOX / MAXIMIZEBOX so DWM never draws a ghost close 'x' in the top-right corner.
	style, _, _ := procGetWindowLongPtrW.Call(hwnd, intToUintptr(GWL_STYLE))
	style &^= (WS_SYSMENU | WS_MINIMIZEBOX | WS_MAXIMIZEBOX)
	procSetWindowLongPtrW.Call(hwnd, intToUintptr(GWL_STYLE), style)

	// Hide from Taskbar and Alt+Tab while remaining a true top-level window.
	exStyle, _, _ := procGetWindowLongPtrW.Call(hwnd, intToUintptr(GWL_EXSTYLE))
	exStyle = (exStyle | WS_EX_TOOLWINDOW) &^ WS_EX_APPWINDOW
	procSetWindowLongPtrW.Call(hwnd, intToUintptr(GWL_EXSTYLE), exStyle)

	// Install WndProc subclass via comctl32 (chains cleanly with Wails v2).
	w.subclassProc = syscall.NewCallback(windowSubclassProc)
	procSetWindowSubclass.Call(hwnd, w.subclassProc, subclassID, 0)

	// Apply Win11 rounded corners + unfocused Acrylic frosted-glass blur.
	w.applyBackdropAndCorners()
	w.SetDarkMode(w.resolveDark(initial.Theme))

	// Determine startup geometry (normal, collapsed bar, collapsed capsule, or edge-docked capsule).
	startAsCapsule := (initial.Collapsed && initial.CollapseStyle == domain.CollapseStyleCapsule) ||
		(initial.EdgeDocked && initial.AutoEdgeHide && !initial.Collapsed)

	var target domain.WindowBounds
	if startAsCapsule {
		ref := initial.ExpandedBounds
		if ref.Width < 300 || ref.Height < 260 {
			ref = initial.Bounds
		}
		capBounds, side := ComputeCapsuleBounds(ref, w.dockSide)
		target = capBounds
		w.mu.Lock()
		w.dockSide = side
		w.capsuleBounds = capBounds
		w.edgeHidden = true
		w.mu.Unlock()
	} else {
		bounds := initial.Bounds
		if initial.Collapsed {
			dpi := getWindowDPI(hwnd)
			bounds.Height = int(mulDiv(collapsedLogicalH, dpi, 96))
		}
		target = ClampBoundsToWorkArea(bounds, initial.Collapsed, initial.CollapseStyle, w.dockSide)
		if !initial.Collapsed {
			w.mu.Lock()
			w.expandedBounds = target
			w.mu.Unlock()
		}
	}

	w.setWindowPosManaged(hwnd, 0, target, SWP_NOZORDER|SWP_NOACTIVATE|SWP_FRAMECHANGED)

	if err := w.ApplyPinMode(initial.PinMode); err != nil {
		return err
	}

	// Start Win+D foreground watchdog and unified drag/edge auto-hide watcher.
	w.startWinDWatchdog()
	go w.edgeAndDragWatcherLoop(target)
	return nil
}

func (w *Window) ApplyPinMode(mode domain.PinMode) error {
	w.mu.Lock()
	hwnd := w.hwnd
	w.pinMode = mode
	focused := w.isFocused
	w.mu.Unlock()
	if hwnd == 0 {
		return nil
	}

	if mode == domain.PinModeTopmost {
		procSetWindowLongPtrW.Call(hwnd, intToUintptr(GWLP_HWNDPARENT), 0)
		procSetWindowPos.Call(
			hwnd,
			HWND_TOPMOST,
			0, 0, 0, 0,
			SWP_NOMOVE|SWP_NOSIZE|SWP_NOACTIVATE|SWP_FRAMECHANGED,
		)
		return nil
	}

	// PinModeDesktop: remove topmost, bind desktop owner via GWLP_HWNDPARENT (Win+D immune).
	// If unfocused, settle beneath regular windows; if currently focused, stay readable until blur.
	procSetWindowPos.Call(
		hwnd,
		HWND_NOTOPMOST,
		0, 0, 0, 0,
		SWP_NOMOVE|SWP_NOSIZE|SWP_NOACTIVATE,
	)
	if owner := findDesktopOwner(); owner != 0 {
		procSetWindowLongPtrW.Call(hwnd, intToUintptr(GWLP_HWNDPARENT), owner)
	}
	zTarget := HWND_BOTTOM
	if focused {
		zTarget = HWND_TOP
	}
	procSetWindowPos.Call(
		hwnd,
		zTarget,
		0, 0, 0, 0,
		SWP_NOMOVE|SWP_NOSIZE|SWP_NOACTIVATE|SWP_FRAMECHANGED,
	)
	return nil
}

func (w *Window) SetPositionLocked(locked bool) {
	w.mu.Lock()
	w.positionLocked = locked
	w.mu.Unlock()
}

func (w *Window) SetAutoEdgeHide(enabled bool) {
	w.mu.Lock()
	w.autoEdgeHide = enabled
	wasDocked := w.edgeDocked
	wasHidden := w.edgeHidden
	exp := w.expandedBounds
	side := w.dockSide
	hwnd := w.hwnd
	cb := w.cb
	if !enabled && wasDocked {
		w.edgeDocked = false
		w.edgeHidden = false
	}
	w.mu.Unlock()

	if !enabled && wasDocked && hwnd != 0 {
		if wasHidden {
			target := ClampBoundsToWorkArea(exp, false, domain.CollapseStyleBar, side)
			w.setWindowPosManaged(hwnd, 0, target, SWP_NOZORDER|SWP_NOACTIVATE)
		}
		if cb.OnEdgeHiddenChanged != nil {
			go cb.OnEdgeHiddenChanged(false)
		}
		if cb.OnEdgeDockedChanged != nil {
			go cb.OnEdgeDockedChanged(false, side, exp)
		}
	}
}

func (w *Window) SetEdgeHold(hold bool) {
	w.mu.Lock()
	w.edgeHold = hold
	w.mu.Unlock()
}

func (w *Window) UndockEdge(expandedBounds domain.WindowBounds) (domain.WindowBounds, error) {
	w.mu.Lock()
	hwnd := w.hwnd
	side := w.dockSide
	if expandedBounds.Width < 300 || expandedBounds.Height < 260 {
		expandedBounds = w.expandedBounds
	}
	w.edgeDocked = false
	w.edgeHidden = false
	w.collapsed = false
	cb := w.cb
	w.mu.Unlock()

	if hwnd == 0 {
		return expandedBounds, nil
	}

	dpi := getWindowDPI(hwnd)
	nudge := int(mulDiv(32, dpi, 96))
	target := expandedBounds
	switch side {
	case "left":
		target.X += nudge
	case "right":
		target.X -= nudge
	case "top":
		target.Y += nudge
	}
	target = ClampBoundsToWorkArea(target, false, domain.CollapseStyleBar, "")

	w.mu.Lock()
	w.expandedBounds = target
	w.mu.Unlock()

	w.setWindowPosManaged(hwnd, 0, target, SWP_NOZORDER|SWP_NOACTIVATE)
	if cb.OnEdgeHiddenChanged != nil {
		go cb.OnEdgeHiddenChanged(false)
	}
	return target, nil
}

func (w *Window) SetCollapsed(collapsed bool, style domain.CollapseStyle, expandedBounds domain.WindowBounds, dockSide string) (domain.WindowBounds, string, error) {
	w.mu.Lock()
	hwnd := w.hwnd
	w.collapsed = collapsed
	w.collapseStyle = style
	if collapsed {
		w.edgeDocked = false
	}
	if expandedBounds.Width >= 300 && expandedBounds.Height >= 260 {
		w.expandedBounds = expandedBounds
	}
	cb := w.cb
	w.mu.Unlock()
	if hwnd == 0 {
		return domain.WindowBounds{}, dockSide, nil
	}

	cur, err := w.GetBounds()
	if err != nil {
		return domain.WindowBounds{}, dockSide, err
	}

	target := cur
	outSide := dockSide
	if outSide != "left" && outSide != "right" && outSide != "top" {
		outSide = "right"
	}

	if collapsed {
		if style == domain.CollapseStyleCapsule {
			target, outSide = ComputeCapsuleBounds(cur, "")
			w.mu.Lock()
			w.dockSide = outSide
			w.capsuleBounds = target
			w.edgeHidden = true
			w.mu.Unlock()
		} else {
			dpi := getWindowDPI(hwnd)
			target.Height = int(mulDiv(collapsedLogicalH, dpi, 96))
			w.mu.Lock()
			w.edgeHidden = false
			w.mu.Unlock()
		}
	} else {
		w.mu.Lock()
		w.edgeHidden = false
		w.mu.Unlock()

		if style == domain.CollapseStyleCapsule && expandedBounds.Width >= 300 && expandedBounds.Height >= 260 {
			target = expandedBounds
		} else {
			if expandedBounds.Height >= 260 {
				target.Height = expandedBounds.Height
			} else {
				target.Height = 540
			}
			if target.Width < 300 {
				if expandedBounds.Width >= 300 {
					target.Width = expandedBounds.Width
				} else {
					target.Width = 360
				}
			}
		}
		target = ClampBoundsToWorkArea(target, false, style, outSide)
	}

	w.setWindowPosManaged(hwnd, 0, target, SWP_NOZORDER|SWP_NOACTIVATE)
	if cb.OnEdgeHiddenChanged != nil {
		w.mu.RLock()
		h := w.edgeHidden
		w.mu.RUnlock()
		go cb.OnEdgeHiddenChanged(h)
	}
	return target, outSide, nil
}

func (w *Window) SetEdgePreview(open bool, expandedBounds domain.WindowBounds, dockSide string) (domain.WindowBounds, error) {
	w.mu.Lock()
	hwnd := w.hwnd
	mode := w.pinMode
	focused := w.isFocused
	eligible := w.edgeDocked || (w.collapsed && w.collapseStyle == domain.CollapseStyleCapsule)
	if !eligible || hwnd == 0 {
		w.mu.Unlock()
		return w.GetBounds()
	}
	if expandedBounds.Width >= 300 && expandedBounds.Height >= 260 {
		w.expandedBounds = expandedBounds
	}
	if dockSide == "left" || dockSide == "right" || dockSide == "top" {
		w.dockSide = dockSide
	}
	side := w.dockSide
	exp := w.expandedBounds
	capBounds := w.capsuleBounds
	w.edgeHidden = !open
	cb := w.cb
	w.mu.Unlock()

	var target domain.WindowBounds
	zAfter := uintptr(0)
	flags := uintptr(SWP_NOZORDER | SWP_NOACTIVATE)

	if open {
		if capBounds.Width == 0 {
			capBounds, _ = ComputeCapsuleBounds(exp, side)
		}
		target = ComputeEdgePreviewBounds(capBounds, exp, side)
		// Bring revealed card cleanly above regular windows so it isn't half-obscured during hover preview.
		if mode == domain.PinModeDesktop {
			zAfter = HWND_TOP
			flags = SWP_NOACTIVATE
		}
	} else {
		capBounds, _ = ComputeCapsuleBounds(exp, side)
		w.mu.Lock()
		w.capsuleBounds = capBounds
		w.mu.Unlock()
		target = capBounds
		if mode == domain.PinModeDesktop && !focused {
			zAfter = HWND_BOTTOM
			flags = SWP_NOACTIVATE
		}
	}

	if cb.OnEdgeHiddenChanged != nil {
		go cb.OnEdgeHiddenChanged(!open)
	}
	w.setWindowPosManaged(hwnd, zAfter, target, flags)
	return target, nil
}

func (w *Window) AnchorToCorner(corner domain.AnchorCorner) (domain.WindowBounds, error) {
	w.mu.Lock()
	hwnd := w.hwnd
	w.edgeDocked = false
	w.edgeHidden = false
	w.collapsed = false
	exp := w.expandedBounds
	cb := w.cb
	w.mu.Unlock()

	if hwnd == 0 {
		return domain.WindowBounds{}, errors.New("window not attached")
	}
	cur, err := w.GetBounds()
	if err != nil {
		return domain.WindowBounds{}, err
	}
	if cur.Width < 300 || cur.Height < 260 {
		cur = exp
	}
	target := ComputeAnchoredBounds(cur, corner)

	w.mu.Lock()
	w.expandedBounds = target
	w.mu.Unlock()

	w.setWindowPosManaged(hwnd, 0, target, SWP_NOZORDER|SWP_NOACTIVATE)
	if cb.OnEdgeHiddenChanged != nil {
		go cb.OnEdgeHiddenChanged(false)
	}
	return target, nil
}

func (w *Window) SetDarkMode(dark bool) {
	w.mu.RLock()
	hwnd := w.hwnd
	w.mu.RUnlock()
	if hwnd == 0 {
		return
	}
	var val int32
	if dark {
		val = 1
	}
	procDwmSetWindowAttribute.Call(hwnd, DWMWA_USE_IMMERSIVE_DARK_MODE, uintptr(unsafe.Pointer(&val)), unsafe.Sizeof(val))
}

func (w *Window) ShowAndFocus() {
	w.mu.Lock()
	hwnd := w.hwnd
	mode := w.pinMode
	edgeHidden := w.edgeHidden
	exp := w.expandedBounds
	side := w.dockSide
	w.userHidden = false
	w.isFocused = true
	w.mu.Unlock()
	if hwnd == 0 {
		return
	}

	if edgeHidden {
		_, _ = w.SetEdgePreview(true, exp, side)
	}

	if iconic, _, _ := procIsIconic.Call(hwnd); iconic != 0 {
		procShowWindow.Call(hwnd, SW_RESTORE)
	} else {
		procShowWindow.Call(hwnd, SW_SHOW)
	}

	if mode == domain.PinModeTopmost {
		procSetWindowPos.Call(hwnd, HWND_TOPMOST, 0, 0, 0, 0, SWP_NOMOVE|SWP_NOSIZE|SWP_SHOWWINDOW)
	} else {
		procSetWindowPos.Call(hwnd, HWND_TOP, 0, 0, 0, 0, SWP_NOMOVE|SWP_NOSIZE|SWP_SHOWWINDOW)
	}
	procSetForegroundWindow.Call(hwnd)
}

func (w *Window) Hide() {
	w.mu.Lock()
	hwnd := w.hwnd
	w.userHidden = true
	w.isFocused = false
	w.mu.Unlock()
	if hwnd == 0 {
		return
	}
	procShowWindow.Call(hwnd, SW_HIDE)
}

func (w *Window) GetBounds() (domain.WindowBounds, error) {
	w.mu.RLock()
	hwnd := w.hwnd
	w.mu.RUnlock()
	if hwnd == 0 {
		return domain.WindowBounds{}, errors.New("window not attached")
	}
	var r RECT
	ok, _, err := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	if ok == 0 {
		return domain.WindowBounds{}, fmt.Errorf("GetWindowRect: %w", err)
	}
	return domain.WindowBounds{
		X:      int(r.Left),
		Y:      int(r.Top),
		Width:  int(r.Right - r.Left),
		Height: int(r.Bottom - r.Top),
	}, nil
}

func (w *Window) ClampToWorkArea() (domain.WindowBounds, error) {
	w.mu.RLock()
	hwnd := w.hwnd
	collapsed := w.collapsed
	style := w.collapseStyle
	edgeHidden := w.edgeHidden
	side := w.dockSide
	w.mu.RUnlock()
	if hwnd == 0 {
		return domain.WindowBounds{}, nil
	}
	cur, err := w.GetBounds()
	if err != nil {
		return domain.WindowBounds{}, err
	}
	effStyle := style
	if edgeHidden {
		effStyle = domain.CollapseStyleCapsule
	}
	clamped := ClampBoundsToWorkArea(cur, collapsed || edgeHidden, effStyle, side)
	if clamped != cur {
		w.setWindowPosManaged(hwnd, 0, clamped, SWP_NOZORDER|SWP_NOACTIVATE)
	}
	return clamped, nil
}

func (w *Window) IsSystemDarkTheme() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, registry.QUERY_VALUE)
	if err != nil {
		return true
	}
	defer k.Close()
	v, _, err := k.GetIntegerValue("AppsUseLightTheme")
	if err != nil {
		return true
	}
	return v == 0
}

func (w *Window) Close() {
	w.closeOnce.Do(func() {
		close(w.edgeStopCh)
		w.mu.RLock()
		tid := w.hookThreadID
		hwnd := w.hwnd
		proc := w.subclassProc
		w.mu.RUnlock()
		if tid != 0 {
			procPostThreadMessageW.Call(uintptr(tid), 0x0012 /* WM_QUIT */, 0, 0)
		}
		if hwnd != 0 && proc != 0 {
			procRemoveWindowSubclass.Call(hwnd, proc, subclassID)
		}
	})
}

// edgeAndDragWatcherLoop combines two rock-solid Win32 checks every 100ms:
// 1) Detects user-initiated drag/resize completion even if Wails bypasses WM_EXITSIZEMOVE.
// 2) Drives cursor-based auto-hide and auto-reveal for edge-docked / capsule modes.
func (w *Window) edgeAndDragWatcherLoop(initialBounds domain.WindowBounds) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	lastBounds := initialBounds
	userMovePending := false
	var outsideSince time.Time

	for {
		select {
		case <-w.edgeStopCh:
			return
		case <-ticker.C:
		}

		w.mu.Lock()
		hwnd := w.hwnd
		userHidden := w.userHidden
		dragging := w.inSizeMove
		moveEnded := w.moveEnded
		if moveEnded {
			w.moveEnded = false
		}
		selfMoving := time.Now().Before(w.selfMovingUntil)
		active := (w.edgeDocked && w.autoEdgeHide) || (w.collapsed && w.collapseStyle == domain.CollapseStyleCapsule)
		hidden := w.edgeHidden
		hold := w.edgeHold
		exp := w.expandedBounds
		side := w.dockSide
		w.mu.Unlock()

		if hwnd == 0 || userHidden {
			outsideSince = time.Time{}
			userMovePending = false
			continue
		}

		cur, err := w.GetBounds()
		if err != nil {
			continue
		}
		lbtnDown := isLeftButtonDown()

		// Track user drag/resize completion reliably regardless of how Wails initiates window drag.
		if selfMoving {
			lastBounds = cur
			userMovePending = false
		} else if cur != lastBounds || moveEnded {
			lastBounds = cur
			userMovePending = true
			outsideSince = time.Time{}
		}

		if userMovePending && !lbtnDown && !dragging {
			userMovePending = false
			w.handleMoveResizeFinished()
			if updated, err := w.GetBounds(); err == nil {
				lastBounds = updated
			}
			outsideSince = time.Time{}
			continue
		}

		if !active || dragging || lbtnDown {
			outsideSince = time.Time{}
			continue
		}

		var pt POINT
		if ok, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt))); ok == 0 {
			continue
		}

		const margin = 4
		inside := int(pt.X) >= cur.X-margin && int(pt.X) <= cur.X+cur.Width+margin &&
			int(pt.Y) >= cur.Y-margin && int(pt.Y) <= cur.Y+cur.Height+margin

		if hidden {
			outsideSince = time.Time{}
			if inside {
				_, _ = w.SetEdgePreview(true, exp, side)
			}
			continue
		}

		if inside || hold {
			outsideSince = time.Time{}
			continue
		}
		if outsideSince.IsZero() {
			outsideSince = time.Now()
			continue
		}
		if time.Since(outsideSince) >= 340*time.Millisecond {
			outsideSince = time.Time{}
			_, _ = w.SetEdgePreview(false, exp, side)
		}
	}
}

func (w *Window) handleMoveResizeFinished() {
	bounds, err := w.GetBounds()
	if err != nil {
		return
	}

	w.mu.RLock()
	hwnd := w.hwnd
	autoEdge := w.autoEdgeHide
	collapsed := w.collapsed
	wasDocked := w.edgeDocked
	wasHidden := w.edgeHidden
	oldSide := w.dockSide
	oldExp := w.expandedBounds
	cb := w.cb
	w.mu.RUnlock()

	// If user dragged the small capsule directly along the screen edge, keep expanded size intact.
	if wasHidden {
		newCap, side := ComputeCapsuleBounds(bounds, "")
		exp := oldExp
		if side == "top" {
			exp.X = newCap.X
		} else {
			exp.Y = newCap.Y
		}
		w.mu.Lock()
		w.dockSide = side
		w.capsuleBounds = newCap
		w.expandedBounds = exp
		w.mu.Unlock()
		w.setWindowPosManaged(hwnd, 0, newCap, SWP_NOZORDER|SWP_NOACTIVATE)
		if cb.OnEdgeDockedChanged != nil {
			cb.OnEdgeDockedChanged(true, side, exp)
		}
		return
	}

	if autoEdge && !collapsed {
		side, snapped := DetectEdgeDock(bounds)
		if side != "" {
			if snapped != bounds && hwnd != 0 {
				w.setWindowPosManaged(hwnd, 0, snapped, SWP_NOZORDER|SWP_NOACTIVATE)
			}
			capBounds, _ := ComputeCapsuleBounds(snapped, side)
			w.mu.Lock()
			w.edgeDocked = true
			w.edgeHidden = false
			w.dockSide = side
			w.expandedBounds = snapped
			w.capsuleBounds = capBounds
			w.mu.Unlock()
			if cb.OnEdgeDockedChanged != nil {
				cb.OnEdgeDockedChanged(true, side, snapped)
			}
			return
		}

		// User dragged away from the edge: undock cleanly.
		if wasDocked {
			w.mu.Lock()
			w.edgeDocked = false
			w.edgeHidden = false
			w.expandedBounds = bounds
			w.mu.Unlock()
			if cb.OnEdgeHiddenChanged != nil {
				cb.OnEdgeHiddenChanged(false)
			}
			if cb.OnEdgeDockedChanged != nil {
				cb.OnEdgeDockedChanged(false, oldSide, bounds)
			}
			return
		}
	}

	if !collapsed {
		w.mu.Lock()
		w.expandedBounds = bounds
		w.mu.Unlock()
	}
	if cb.OnBoundsChanged != nil {
		cb.OnBoundsChanged(bounds)
	}
}

func (w *Window) resolveDark(theme domain.ThemeMode) bool {
	switch theme {
	case domain.ThemeDark:
		return true
	case domain.ThemeLight:
		return false
	default:
		return w.IsSystemDarkTheme()
	}
}

func (w *Window) applyBackdropAndCorners() {
	w.mu.RLock()
	hwnd := w.hwnd
	w.mu.RUnlock()
	if hwnd == 0 {
		return
	}

	corner := int32(DWMWCP_ROUND)
	procDwmSetWindowAttribute.Call(hwnd, DWMWA_WINDOW_CORNER_PREFERENCE, uintptr(unsafe.Pointer(&corner)), unsafe.Sizeof(corner))

	applied := false
	if procSetWindowCompositionAttribute.Find() == nil {
		policy := ACCENT_POLICY{
			AccentState:   ACCENT_ENABLE_ACRYLICBLURBEHIND,
			AccentFlags:   2,
			GradientColor: 0x01000000,
		}
		data := WINDOWCOMPOSITIONATTRIBDATA{
			Attribute:  WCA_ACCENT_POLICY,
			Data:       uintptr(unsafe.Pointer(&policy)),
			SizeOfData: uint32(unsafe.Sizeof(policy)),
		}
		if r, _, _ := procSetWindowCompositionAttribute.Call(hwnd, uintptr(unsafe.Pointer(&data))); r != 0 {
			applied = true
		}
	}
	if !applied {
		backdrop := int32(DWMSBT_TRANSIENTWINDOW)
		procDwmSetWindowAttribute.Call(hwnd, DWMWA_SYSTEMBACKDROP_TYPE, uintptr(unsafe.Pointer(&backdrop)), unsafe.Sizeof(backdrop))
	}
}

func (w *Window) startWinDWatchdog() {
	w.winEventProc = syscall.NewCallback(winEventForegroundProc)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		tid, _, _ := procGetCurrentThreadId.Call()
		w.mu.Lock()
		w.hookThreadID = uint32(tid)
		w.mu.Unlock()

		hook, _, _ := procSetWinEventHook.Call(
			EVENT_SYSTEM_FOREGROUND,
			EVENT_SYSTEM_FOREGROUND,
			0,
			w.winEventProc,
			0,
			0,
			WINEVENT_OUTOFCONTEXT,
		)
		if hook != 0 {
			defer procUnhookWinEvent.Call(hook)
		}

		var msg MSG
		for {
			r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			if int32(r) <= 0 {
				break
			}
			procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
			procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
		}
	}()
}

func winEventForegroundProc(_, _ uintptr, hwnd uintptr, _, _, _, _ uintptr) uintptr {
	activeWindowMu.RLock()
	w := activeWindow
	activeWindowMu.RUnlock()
	if w == nil || hwnd == 0 {
		return 0
	}

	cls := getClassName(hwnd)
	if cls != "Progman" && cls != "WorkerW" {
		return 0
	}

	w.mu.RLock()
	myHwnd := w.hwnd
	mode := w.pinMode
	hidden := w.userHidden
	w.mu.RUnlock()

	if myHwnd == 0 || mode != domain.PinModeDesktop || hidden {
		return 0
	}
	if iconic, _, _ := procIsIconic.Call(myHwnd); iconic != 0 {
		procShowWindow.Call(myHwnd, SW_SHOWNOACTIVATE)
	} else if vis, _, _ := procIsWindowVisible.Call(myHwnd); vis == 0 {
		procShowWindow.Call(myHwnd, SW_SHOWNOACTIVATE)
	}
	procSetWindowPos.Call(myHwnd, HWND_BOTTOM, 0, 0, 0, 0, SWP_NOMOVE|SWP_NOSIZE|SWP_NOACTIVATE|SWP_SHOWWINDOW)
	return 0
}

func windowSubclassProc(hwnd, msg, wParam, lParam, uIdSubclass, dwRefData uintptr) uintptr {
	activeWindowMu.RLock()
	w := activeWindow
	activeWindowMu.RUnlock()
	if w == nil {
		r, _, _ := procDefSubclassProc.Call(hwnd, msg, wParam, lParam)
		return r
	}

	w.mu.RLock()
	mode := w.pinMode
	locked := w.positionLocked
	collapsed := w.collapsed
	edgeHidden := w.edgeHidden
	taskbarMsg := w.wmTaskbarCreated
	cb := w.cb
	w.mu.RUnlock()

	msgID := uint32(msg)
	switch {
	case taskbarMsg != 0 && msgID == taskbarMsg:
		go func() {
			if mode == domain.PinModeDesktop {
				_ = w.ApplyPinMode(domain.PinModeDesktop)
			}
			if cb.OnTaskbarCreated != nil {
				cb.OnTaskbarCreated()
			}
		}()

	case msgID == WM_GETMINMAXINFO:
		r, _, _ := procDefSubclassProc.Call(hwnd, msg, wParam, lParam)
		if lParam != 0 {
			mmi := (*MINMAXINFO)(unsafe.Pointer(lParam))
			// Override Windows default SM_CXMINTRACK (~136px) so edge capsule can shrink cleanly to 24px wide / 22px tall.
			if edgeHidden || collapsed {
				mmi.PtMinTrackSize.X = 16
				mmi.PtMinTrackSize.Y = 16
			}
		}
		return r

	case msgID == WM_MOUSEACTIVATE:
		w.mu.Lock()
		w.isFocused = true
		w.mu.Unlock()

	case msgID == WM_ACTIVATE:
		activeState := wParam & 0xFFFF
		if activeState != WA_INACTIVE {
			w.mu.Lock()
			w.isFocused = true
			w.mu.Unlock()
		} else {
			w.mu.Lock()
			w.isFocused = false
			stillDragging := w.inSizeMove
			hoverPreview := w.edgeDocked && !w.edgeHidden
			w.mu.Unlock()
			// When user clicks back to another app in Desktop-Pinned mode, settle cleanly back to the desktop layer.
			if mode == domain.PinModeDesktop && !stillDragging && !hoverPreview {
				go func() {
					time.Sleep(40 * time.Millisecond)
					w.mu.RLock()
					shouldSink := w.pinMode == domain.PinModeDesktop && !w.isFocused && !w.inSizeMove && !(w.edgeDocked && !w.edgeHidden)
					h := w.hwnd
					w.mu.RUnlock()
					if shouldSink && h != 0 {
						procSetWindowPos.Call(h, HWND_BOTTOM, 0, 0, 0, 0, SWP_NOMOVE|SWP_NOSIZE|SWP_NOACTIVATE)
					}
				}()
			}
		}

	case msgID == WM_SYSCOMMAND:
		if locked {
			cmd := wParam & 0xFFF0
			if cmd == SC_MOVE || cmd == SC_SIZE {
				return 0
			}
		}

	case msgID == WM_NCHITTEST:
		hit, _, _ := procDefSubclassProc.Call(hwnd, msg, wParam, lParam)
		if locked && isMoveOrResizeHit(hit) {
			return HTCLIENT
		}
		if edgeHidden && isResizeHit(hit) {
			return HTCLIENT
		}
		if collapsed && !edgeHidden && isVerticalResizeHit(hit) {
			return HTCLIENT
		}
		return hit

	case msgID == WM_ENTERSIZEMOVE:
		w.mu.Lock()
		w.inSizeMove = true
		w.isFocused = true
		w.mu.Unlock()
		if mode == domain.PinModeDesktop {
			procSetWindowPos.Call(hwnd, HWND_TOP, 0, 0, 0, 0, SWP_NOMOVE|SWP_NOSIZE|SWP_NOACTIVATE)
		}

	case msgID == WM_EXITSIZEMOVE:
		w.mu.Lock()
		w.inSizeMove = false
		w.moveEnded = true
		w.mu.Unlock()

	case msgID == WM_POWERBROADCAST:
		if wParam == PBT_APMRESUMEAUTOMATIC || wParam == PBT_APMRESUMESUSPEND {
			if cb.OnPowerResume != nil {
				go cb.OnPowerResume()
			}
		}

	case msgID == WM_DISPLAYCHANGE:
		go func() {
			if bounds, err := w.ClampToWorkArea(); err == nil && cb.OnBoundsChanged != nil {
				cb.OnBoundsChanged(bounds)
			}
		}()

	case msgID == WM_SETTINGCHANGE:
		if lParam != 0 {
			param := windowsUTF16PtrToString((*uint16)(unsafe.Pointer(lParam)))
			if strings.EqualFold(param, "ImmersiveColorSet") {
				isDark := w.IsSystemDarkTheme()
				if cb.OnSystemThemeChanged != nil {
					go cb.OnSystemThemeChanged(isDark)
				}
			}
		}
	}

	r, _, _ := procDefSubclassProc.Call(hwnd, msg, wParam, lParam)
	return r
}

func isLeftButtonDown() bool {
	state, _, _ := procGetAsyncKeyState.Call(VK_LBUTTON)
	return (state & 0x8000) != 0
}

func isMoveOrResizeHit(hit uintptr) bool {
	switch hit {
	case HTCAPTION, HTLEFT, HTRIGHT, HTTOP, HTBOTTOM, HTTOPLEFT, HTTOPRIGHT, HTBOTTOMLEFT, HTBOTTOMRIGHT:
		return true
	default:
		return false
	}
}

func isResizeHit(hit uintptr) bool {
	switch hit {
	case HTLEFT, HTRIGHT, HTTOP, HTBOTTOM, HTTOPLEFT, HTTOPRIGHT, HTBOTTOMLEFT, HTBOTTOMRIGHT:
		return true
	default:
		return false
	}
}

func isVerticalResizeHit(hit uintptr) bool {
	switch hit {
	case HTTOP, HTBOTTOM, HTTOPLEFT, HTTOPRIGHT, HTBOTTOMLEFT, HTBOTTOMRIGHT:
		return true
	default:
		return false
	}
}

func findDesktopOwner() uintptr {
	progman, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(utf16Ptr("Progman"))), 0)
	if progman != 0 {
		defView, _, _ := procFindWindowExW.Call(progman, 0, uintptr(unsafe.Pointer(utf16Ptr("SHELLDLL_DefView"))), 0)
		if defView != 0 {
			return progman
		}
	}

	var found uintptr
	enumCB := syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		if getClassName(hwnd) != "WorkerW" {
			return 1
		}
		defView, _, _ := procFindWindowExW.Call(hwnd, 0, uintptr(unsafe.Pointer(utf16Ptr("SHELLDLL_DefView"))), 0)
		if defView != 0 {
			found = hwnd
			return 0
		}
		return 1
	})
	procEnumWindows.Call(enumCB, 0)
	if found != 0 {
		return found
	}
	return progman
}

func findAppHWND(title string) uintptr {
	if title != "" {
		if h, _, _ := procFindWindowW.Call(0, uintptr(unsafe.Pointer(utf16Ptr(title)))); h != 0 {
			return h
		}
	}
	myPID := uint32(os.Getpid())
	var found uintptr
	enumCB := syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		var pid uint32
		procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if pid != myPID {
			return 1
		}
		if title == "" || getWindowText(hwnd) == title {
			found = hwnd
			return 0
		}
		return 1
	})
	procEnumWindows.Call(enumCB, 0)
	return found
}

func windowsUTF16PtrToString(p *uint16) string {
	if p == nil {
		return ""
	}
	var buf []uint16
	for i := uintptr(0); i < 256; i++ {
		ch := *(*uint16)(unsafe.Pointer(uintptr(unsafe.Pointer(p)) + i*2))
		if ch == 0 {
			break
		}
		buf = append(buf, ch)
	}
	return syscall.UTF16ToString(buf)
}
