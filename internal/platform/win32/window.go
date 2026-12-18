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
	"unsafe"

	"golang.org/x/sys/windows/registry"

	"pintodo/internal/domain"
	"pintodo/internal/platform"
)

const subclassID = uintptr(0x50494E54) // "PINT"

// Window implements platform.WindowController on Windows 11 (24H2/25H2 build 26200+).
type Window struct {
	mu             sync.RWMutex
	hwnd           uintptr
	pinMode        domain.PinMode
	positionLocked bool
	collapsed      bool
	collapseStyle  domain.CollapseStyle
	edgePreview    bool
	capsuleBounds  domain.WindowBounds
	userHidden     bool
	cb             platform.WindowCallbacks

	wmTaskbarCreated uint32
	subclassProc     uintptr
	winEventProc     uintptr
	hookThreadID     uint32
	hookStopOnce     sync.Once
}

var (
	activeWindowMu sync.RWMutex
	activeWindow   *Window
)

func NewWindow() *Window {
	return &Window{
		pinMode: domain.PinModeDesktop,
	}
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
	w.cb = cb
	msg, _, _ := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(utf16Ptr("TaskbarCreated"))))
	w.wmTaskbarCreated = uint32(msg)
	w.mu.Unlock()

	activeWindowMu.Lock()
	activeWindow = w
	activeWindowMu.Unlock()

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

	// Clamp saved bounds to nearest active monitor work area and apply position/size.
	bounds := initial.Bounds
	if initial.Collapsed {
		if initial.CollapseStyle == domain.CollapseStyleCapsule {
			capBounds, _ := ComputeCapsuleBounds(bounds, initial.DockSide)
			bounds = capBounds
			w.mu.Lock()
			w.capsuleBounds = capBounds
			w.mu.Unlock()
		} else {
			dpi := getWindowDPI(hwnd)
			bounds.Height = int(mulDiv(collapsedLogicalH, dpi, 96))
		}
	}
	clamped := ClampBoundsToWorkArea(bounds, initial.Collapsed, initial.CollapseStyle)
	procSetWindowPos.Call(
		hwnd,
		0,
		uintptr(int32(clamped.X)),
		uintptr(int32(clamped.Y)),
		uintptr(int32(clamped.Width)),
		uintptr(int32(clamped.Height)),
		SWP_NOZORDER|SWP_NOACTIVATE|SWP_FRAMECHANGED,
	)

	if err := w.ApplyPinMode(initial.PinMode); err != nil {
		return err
	}

	// Start lightweight foreground event watchdog for Win+D resilience on Win11 24H2/25H2.
	w.startWinDWatchdog()
	return nil
}

func (w *Window) ApplyPinMode(mode domain.PinMode) error {
	w.mu.Lock()
	hwnd := w.hwnd
	w.pinMode = mode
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

	// PinModeDesktop: remove topmost, attach desktop owner via GWLP_HWNDPARENT (NOT SetParent),
	// then drop to HWND_BOTTOM (which stops directly above the desktop owner).
	procSetWindowPos.Call(
		hwnd,
		HWND_NOTOPMOST,
		0, 0, 0, 0,
		SWP_NOMOVE|SWP_NOSIZE|SWP_NOACTIVATE,
	)
	if owner := findDesktopOwner(); owner != 0 {
		procSetWindowLongPtrW.Call(hwnd, intToUintptr(GWLP_HWNDPARENT), owner)
	}
	procSetWindowPos.Call(
		hwnd,
		HWND_BOTTOM,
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

func (w *Window) SetCollapsed(collapsed bool, style domain.CollapseStyle, expandedBounds domain.WindowBounds, dockSide string) (domain.WindowBounds, string, error) {
	w.mu.Lock()
	hwnd := w.hwnd
	w.collapsed = collapsed
	w.collapseStyle = style
	w.edgePreview = false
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
	if outSide != "left" && outSide != "right" {
		outSide = "right"
	}

	if collapsed {
		if style == domain.CollapseStyleCapsule {
			target, outSide = ComputeCapsuleBounds(cur, outSide)
			w.mu.Lock()
			w.capsuleBounds = target
			w.mu.Unlock()
		} else {
			dpi := getWindowDPI(hwnd)
			target.Height = int(mulDiv(collapsedLogicalH, dpi, 96))
		}
	} else {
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
		target = ClampBoundsToWorkArea(target, false, style)
	}

	procSetWindowPos.Call(
		hwnd,
		0,
		uintptr(int32(target.X)),
		uintptr(int32(target.Y)),
		uintptr(int32(target.Width)),
		uintptr(int32(target.Height)),
		SWP_NOZORDER|SWP_NOACTIVATE,
	)
	return target, outSide, nil
}

func (w *Window) SetEdgePreview(open bool, expandedBounds domain.WindowBounds, dockSide string) (domain.WindowBounds, error) {
	w.mu.Lock()
	hwnd := w.hwnd
	collapsed := w.collapsed
	style := w.collapseStyle
	capBounds := w.capsuleBounds
	w.edgePreview = open && collapsed && style == domain.CollapseStyleCapsule
	w.mu.Unlock()

	if hwnd == 0 || !collapsed || style != domain.CollapseStyleCapsule {
		return w.GetBounds()
	}

	var target domain.WindowBounds
	if open {
		if cur, err := w.GetBounds(); err == nil && cur.Width <= 80 {
			capBounds = cur
			w.mu.Lock()
			w.capsuleBounds = capBounds
			w.mu.Unlock()
		}
		target = ComputeEdgePreviewBounds(capBounds, expandedBounds, dockSide)
	} else {
		if capBounds.Width == 0 {
			capBounds, _ = ComputeCapsuleBounds(expandedBounds, dockSide)
		}
		target = capBounds
	}

	procSetWindowPos.Call(
		hwnd,
		0,
		uintptr(int32(target.X)),
		uintptr(int32(target.Y)),
		uintptr(int32(target.Width)),
		uintptr(int32(target.Height)),
		SWP_NOZORDER|SWP_NOACTIVATE,
	)
	return target, nil
}

func (w *Window) AnchorToCorner(corner domain.AnchorCorner) (domain.WindowBounds, error) {
	w.mu.RLock()
	hwnd := w.hwnd
	w.mu.RUnlock()
	if hwnd == 0 {
		return domain.WindowBounds{}, errors.New("window not attached")
	}
	cur, err := w.GetBounds()
	if err != nil {
		return domain.WindowBounds{}, err
	}
	target := ComputeAnchoredBounds(cur, corner)
	procSetWindowPos.Call(
		hwnd,
		0,
		uintptr(int32(target.X)),
		uintptr(int32(target.Y)),
		uintptr(int32(target.Width)),
		uintptr(int32(target.Height)),
		SWP_NOZORDER|SWP_NOACTIVATE,
	)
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
	w.userHidden = false
	w.mu.Unlock()
	if hwnd == 0 {
		return
	}

	if iconic, _, _ := procIsIconic.Call(hwnd); iconic != 0 {
		procShowWindow.Call(hwnd, SW_RESTORE)
	} else {
		procShowWindow.Call(hwnd, SW_SHOW)
	}

	if mode == domain.PinModeTopmost {
		procSetWindowPos.Call(hwnd, HWND_TOPMOST, 0, 0, 0, 0, SWP_NOMOVE|SWP_NOSIZE|SWP_SHOWWINDOW)
	}
	procSetForegroundWindow.Call(hwnd)
}

func (w *Window) Hide() {
	w.mu.Lock()
	hwnd := w.hwnd
	w.userHidden = true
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
	preview := w.edgePreview
	w.mu.RUnlock()
	if hwnd == 0 {
		return domain.WindowBounds{}, nil
	}
	cur, err := w.GetBounds()
	if err != nil {
		return domain.WindowBounds{}, err
	}
	clamped := ClampBoundsToWorkArea(cur, collapsed && !preview, style)
	if clamped != cur {
		procSetWindowPos.Call(
			hwnd,
			0,
			uintptr(int32(clamped.X)),
			uintptr(int32(clamped.Y)),
			uintptr(int32(clamped.Width)),
			uintptr(int32(clamped.Height)),
			SWP_NOZORDER|SWP_NOACTIVATE,
		)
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
	w.hookStopOnce.Do(func() {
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

	// Windows 11 rounded corners.
	corner := int32(DWMWCP_ROUND)
	procDwmSetWindowAttribute.Call(hwnd, DWMWA_WINDOW_CORNER_PREFERENCE, uintptr(unsafe.Pointer(&corner)), unsafe.Sizeof(corner))

	// Use SetWindowCompositionAttribute Acrylic blur so blur stays active even when unfocused.
	applied := false
	if procSetWindowCompositionAttribute.Find() == nil {
		policy := ACCENT_POLICY{
			AccentState:   ACCENT_ENABLE_ACRYLICBLURBEHIND,
			AccentFlags:   2,          // ACCENT_FLAG_DRAW_ALL_BORDERS
			GradientColor: 0x01000000, // minimal 1/255 alpha so CSS controls tint & opacity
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
	// Ensure our desktop-owned widget stays visible and cleanly anchored above the desktop after Win+D.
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
	collapseStyle := w.collapseStyle
	edgePreview := w.edgePreview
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

	case msgID == WM_WINDOWPOSCHANGING:
		if mode == domain.PinModeDesktop && lParam != 0 {
			wp := (*WINDOWPOS)(unsafe.Pointer(lParam))
			wp.HwndInsertAfter = HWND_BOTTOM
			wp.Flags &^= SWP_NOZORDER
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
		if collapsed && !edgePreview {
			if collapseStyle == domain.CollapseStyleCapsule && isResizeHit(hit) {
				return HTCLIENT
			}
			if isVerticalResizeHit(hit) {
				return HTCLIENT
			}
		}
		return hit

	case msgID == WM_EXITSIZEMOVE:
		r, _, _ := procDefSubclassProc.Call(hwnd, msg, wParam, lParam)
		if cb.OnBoundsChanged != nil {
			if bounds, err := w.GetBounds(); err == nil {
				go cb.OnBoundsChanged(bounds)
			}
		}
		return r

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

// findDesktopOwner locates the desktop host window on both Windows 11 24H2/25H2 (Progman directly
// hosting SHELLDLL_DefView) and raised-WorkerW wallpaper setups.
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
