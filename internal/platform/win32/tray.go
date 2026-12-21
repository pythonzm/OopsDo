//go:build windows

package win32

import (
	"encoding/binary"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"pintodo/internal/domain"
	"pintodo/internal/platform"
)

const (
	wmTrayIcon     = WM_APP + 10
	wmTrayRecreate = WM_APP + 11
	wmTrayQuit     = WM_APP + 12

	trayMenuShow      = 1001
	trayMenuTogglePin = 1002
	trayMenuToggleLck = 1003
	trayMenuSettings  = 1004
	trayMenuQuit      = 1005

	trayIconID = 1
)

type Tray struct {
	mu       sync.RWMutex
	hwnd     uintptr
	hIcon    uintptr
	pinMode  domain.PinMode
	locked   bool
	locale   string
	cb       platform.TrayCallbacks
	wndProc  uintptr
	stopOnce sync.Once
	doneCh   chan struct{}
}

var (
	activeTrayMu sync.RWMutex
	activeTray   *Tray
)

func NewTray() *Tray {
	return &Tray{
		pinMode: domain.PinModeDesktop,
		locale:  "zh",
		doneCh:  make(chan struct{}),
	}
}

func (t *Tray) Start(iconICO []byte, cb platform.TrayCallbacks) error {
	t.mu.Lock()
	t.cb = cb
	t.mu.Unlock()

	activeTrayMu.Lock()
	activeTray = t
	activeTrayMu.Unlock()

	ready := make(chan error, 1)
	go t.runLoop(iconICO, ready)
	return <-ready
}

func (t *Tray) UpdateState(pinMode domain.PinMode, locked bool) {
	t.mu.Lock()
	t.pinMode = pinMode
	t.locked = locked
	t.mu.Unlock()
}

func (t *Tray) SetLocale(locale string) {
	if locale != "en" {
		locale = "zh"
	}
	t.mu.Lock()
	t.locale = locale
	hwnd := t.hwnd
	t.mu.Unlock()
	if hwnd != 0 {
		t.updateTooltip()
	}
}

func (t *Tray) Recreate() {
	t.mu.RLock()
	hwnd := t.hwnd
	t.mu.RUnlock()
	if hwnd != 0 {
		procPostMessageW.Call(hwnd, wmTrayRecreate, 0, 0)
	}
}

func (t *Tray) Stop() {
	t.stopOnce.Do(func() {
		t.mu.RLock()
		hwnd := t.hwnd
		t.mu.RUnlock()
		if hwnd != 0 {
			procPostMessageW.Call(hwnd, wmTrayQuit, 0, 0)
			<-t.doneCh
		}
	})
}

func (t *Tray) runLoop(iconICO []byte, ready chan<- error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(t.doneCh)

	hInst, _, _ := procGetModuleHandleW.Call(0)
	className := utf16Ptr("PinTodoTrayWindowClass")
	t.wndProc = syscall.NewCallback(trayWndProc)

	wc := WNDCLASSEXW{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEXW{})),
		LpfnWndProc:   t.wndProc,
		HInstance:     hInst,
		LpszClassName: className,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	hwnd, _, err := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(utf16Ptr("PinTodoTray"))),
		0,
		0, 0, 0, 0,
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		ready <- err
		return
	}

	hIcon := createIconFromICOBytes(iconICO)
	if hIcon == 0 {
		hIcon, _, _ = procLoadIconW.Call(0, IDI_APPLICATION)
	}

	t.mu.Lock()
	t.hwnd = hwnd
	t.hIcon = hIcon
	t.mu.Unlock()

	t.addNotifyIcon()
	ready <- nil

	var msg MSG
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}

	t.removeNotifyIcon()
	if hIcon != 0 {
		procDestroyIcon.Call(hIcon)
	}
}

func (t *Tray) addNotifyIcon() {
	t.mu.RLock()
	hwnd := t.hwnd
	hIcon := t.hIcon
	isEn := t.locale == "en"
	t.mu.RUnlock()
	if hwnd == 0 {
		return
	}

	var nid NOTIFYICONDATAW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = hwnd
	nid.UID = trayIconID
	nid.UFlags = NIF_MESSAGE | NIF_ICON | NIF_TIP | NIF_SHOWTIP
	nid.UCallbackMessage = wmTrayIcon
	nid.HIcon = hIcon
	tipStr := "PinTodo — 桌面待办"
	if isEn {
		tipStr = "PinTodo — Desktop Todo"
	}
	tip, _ := syscall.UTF16FromString(tipStr)
	copy(nid.SzTip[:], tip)

	procShellNotifyIconW.Call(NIM_ADD, uintptr(unsafe.Pointer(&nid)))
}

func (t *Tray) updateTooltip() {
	t.mu.RLock()
	hwnd := t.hwnd
	isEn := t.locale == "en"
	t.mu.RUnlock()
	if hwnd == 0 {
		return
	}
	var nid NOTIFYICONDATAW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = hwnd
	nid.UID = trayIconID
	nid.UFlags = NIF_TIP | NIF_SHOWTIP
	tipStr := "PinTodo — 桌面待办"
	if isEn {
		tipStr = "PinTodo — Desktop Todo"
	}
	tip, _ := syscall.UTF16FromString(tipStr)
	copy(nid.SzTip[:], tip)
	procShellNotifyIconW.Call(NIM_MODIFY, uintptr(unsafe.Pointer(&nid)))
}

func (t *Tray) removeNotifyIcon() {
	t.mu.RLock()
	hwnd := t.hwnd
	t.mu.RUnlock()
	if hwnd == 0 {
		return
	}
	var nid NOTIFYICONDATAW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = hwnd
	nid.UID = trayIconID
	procShellNotifyIconW.Call(NIM_DELETE, uintptr(unsafe.Pointer(&nid)))
}

func (t *Tray) showContextMenu() {
	t.mu.RLock()
	hwnd := t.hwnd
	pinMode := t.pinMode
	locked := t.locked
	isEn := t.locale == "en"
	cb := t.cb
	t.mu.RUnlock()

	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)

	appendMenuItem := func(flags uintptr, id uintptr, label string) {
		var textPtr uintptr
		if label != "" {
			textPtr = uintptr(unsafe.Pointer(utf16Ptr(label)))
		}
		procAppendMenuW.Call(menu, flags, id, textPtr)
	}

	lblShow := "显示 / 聚焦 PinTodo"
	lblTopmost := "始终置顶"
	lblLock := "锁定位置"
	lblSettings := "设置..."
	lblQuit := "退出 PinTodo"
	if isEn {
		lblShow = "Show / Focus PinTodo"
		lblTopmost = "Always on Top"
		lblLock = "Lock Position"
		lblSettings = "Settings..."
		lblQuit = "Quit PinTodo"
	}

	appendMenuItem(MF_STRING, trayMenuShow, lblShow)
	appendMenuItem(MF_SEPARATOR, 0, "")

	pinFlags := uintptr(MF_STRING)
	if pinMode == domain.PinModeTopmost {
		pinFlags |= MF_CHECKED
	}
	appendMenuItem(pinFlags, trayMenuTogglePin, lblTopmost)

	lockFlags := uintptr(MF_STRING)
	if locked {
		lockFlags |= MF_CHECKED
	}
	appendMenuItem(lockFlags, trayMenuToggleLck, lblLock)

	appendMenuItem(MF_SEPARATOR, 0, "")
	appendMenuItem(MF_STRING, trayMenuSettings, lblSettings)
	appendMenuItem(MF_STRING, trayMenuQuit, lblQuit)

	var pt POINT
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWindow.Call(hwnd)

	cmd, _, _ := procTrackPopupMenuEx.Call(
		menu,
		TPM_LEFTALIGN|TPM_BOTTOMALIGN|TPM_RETURNCMD|TPM_RIGHTBUTTON,
		uintptr(pt.X),
		uintptr(pt.Y),
		hwnd,
		0,
	)

	switch cmd {
	case trayMenuShow:
		if cb.OnShow != nil {
			go cb.OnShow()
		}
	case trayMenuTogglePin:
		if cb.OnTogglePin != nil {
			go cb.OnTogglePin()
		}
	case trayMenuToggleLck:
		if cb.OnToggleLock != nil {
			go cb.OnToggleLock()
		}
	case trayMenuSettings:
		if cb.OnOpenSettings != nil {
			go cb.OnOpenSettings()
		}
	case trayMenuQuit:
		if cb.OnQuit != nil {
			go cb.OnQuit()
		}
	}
}

func trayWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	activeTrayMu.RLock()
	t := activeTray
	activeTrayMu.RUnlock()

	if t != nil {
		switch uint32(msg) {
		case wmTrayIcon:
			ev := uint32(lParam & 0xFFFF)
			switch ev {
			case WM_LBUTTONUP:
				t.mu.RLock()
				cb := t.cb
				t.mu.RUnlock()
				if cb.OnShow != nil {
					go cb.OnShow()
				}
			case WM_RBUTTONUP, WM_CONTEXTMENU:
				t.showContextMenu()
			}
			return 0
		case wmTrayRecreate:
			t.addNotifyIcon()
			return 0
		case wmTrayQuit:
			procDestroyWindow.Call(hwnd)
			procPostQuitMessage.Call(0)
			return 0
		}
	}

	r, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
	return r
}

// createIconFromICOBytes parses a standard Windows .ico file header and creates an HICON
// without writing temporary files to disk.
func createIconFromICOBytes(ico []byte) uintptr {
	if len(ico) < 22 {
		return 0
	}
	count := int(binary.LittleEndian.Uint16(ico[4:6]))
	if count <= 0 || len(ico) < 6+count*16 {
		return 0
	}

	bestIdx := -1
	bestScore := -1
	for i := 0; i < count; i++ {
		base := 6 + i*16
		w := int(ico[base])
		if w == 0 {
			w = 256
		}
		size := int(binary.LittleEndian.Uint32(ico[base+8 : base+12]))
		off := int(binary.LittleEndian.Uint32(ico[base+12 : base+16]))
		if off < 0 || size <= 0 || off+size > len(ico) {
			continue
		}
		// Prefer 32x32 or 48x48 for sharp tray icons on high-DPI Windows 11.
		score := w
		if w == 32 || w == 48 {
			score = 1000 + w
		}
		if score > bestScore {
			bestScore = score
			bestIdx = i
		}
	}
	if bestIdx < 0 {
		return 0
	}

	base := 6 + bestIdx*16
	size := binary.LittleEndian.Uint32(ico[base+8 : base+12])
	off := binary.LittleEndian.Uint32(ico[base+12 : base+16])
	img := ico[off : off+size]

	hIcon, _, _ := procCreateIconFromResourceEx.Call(
		uintptr(unsafe.Pointer(&img[0])),
		uintptr(len(img)),
		1,          // TRUE = icon
		0x00030000, // standard icon resource version
		32,
		32,
		0,
	)
	return hIcon
}
