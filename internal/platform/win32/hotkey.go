//go:build windows

package win32

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"unsafe"

	"pintodo/internal/domain"
	"pintodo/internal/platform"
)

const (
	hotkeyIDQuickAdd  = 1
	hotkeyIDTogglePin = 2

	wmHotkeyUpdate = WM_APP + 20
	wmHotkeyStop   = WM_APP + 21
)

type hotkeyUpdateReq struct {
	cfg  domain.HotkeyConfig
	resp chan platform.HotkeyResult
}

type HotkeyManager struct {
	mu       sync.Mutex
	threadID uint32
	reqCh    chan hotkeyUpdateReq
	cb       platform.HotkeyCallbacks
	stopOnce sync.Once
	doneCh   chan struct{}
}

func NewHotkeyManager() *HotkeyManager {
	return &HotkeyManager{
		reqCh:  make(chan hotkeyUpdateReq, 1),
		doneCh: make(chan struct{}),
	}
}

func (h *HotkeyManager) Start(cfg domain.HotkeyConfig, cb platform.HotkeyCallbacks) platform.HotkeyResult {
	h.mu.Lock()
	h.cb = cb
	h.mu.Unlock()

	initRes := make(chan platform.HotkeyResult, 1)
	go h.loop(cfg, initRes)
	return <-initRes
}

func (h *HotkeyManager) Update(cfg domain.HotkeyConfig) platform.HotkeyResult {
	h.mu.Lock()
	tid := h.threadID
	h.mu.Unlock()
	if tid == 0 {
		return platform.HotkeyResult{}
	}
	resp := make(chan platform.HotkeyResult, 1)
	h.reqCh <- hotkeyUpdateReq{cfg: cfg, resp: resp}
	procPostThreadMessageW.Call(uintptr(tid), wmHotkeyUpdate, 0, 0)
	return <-resp
}

func (h *HotkeyManager) Stop() {
	h.stopOnce.Do(func() {
		h.mu.Lock()
		tid := h.threadID
		h.mu.Unlock()
		if tid != 0 {
			procPostThreadMessageW.Call(uintptr(tid), wmHotkeyStop, 0, 0)
			<-h.doneCh
		}
	})
}

func (h *HotkeyManager) loop(initial domain.HotkeyConfig, initRes chan<- platform.HotkeyResult) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(h.doneCh)

	tid, _, _ := procGetCurrentThreadId.Call()
	h.mu.Lock()
	h.threadID = uint32(tid)
	h.mu.Unlock()

	initRes <- h.applyBindings(initial)

	var msg MSG
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		switch msg.Message {
		case WM_HOTKEY:
			h.mu.Lock()
			cb := h.cb
			h.mu.Unlock()
			switch msg.WParam {
			case hotkeyIDQuickAdd:
				if cb.OnQuickAdd != nil {
					go cb.OnQuickAdd()
				}
			case hotkeyIDTogglePin:
				if cb.OnTogglePin != nil {
					go cb.OnTogglePin()
				}
			}
		case wmHotkeyUpdate:
			select {
			case req := <-h.reqCh:
				req.resp <- h.applyBindings(req.cfg)
			default:
			}
		case wmHotkeyStop:
			procUnregisterHotKey.Call(0, hotkeyIDQuickAdd)
			procUnregisterHotKey.Call(0, hotkeyIDTogglePin)
			return
		}
	}

	procUnregisterHotKey.Call(0, hotkeyIDQuickAdd)
	procUnregisterHotKey.Call(0, hotkeyIDTogglePin)
}

func (h *HotkeyManager) applyBindings(cfg domain.HotkeyConfig) platform.HotkeyResult {
	procUnregisterHotKey.Call(0, hotkeyIDQuickAdd)
	procUnregisterHotKey.Call(0, hotkeyIDTogglePin)

	var res platform.HotkeyResult
	if err := registerCombo(hotkeyIDQuickAdd, cfg.QuickAdd); err != nil {
		res.QuickAddErr = err.Error()
	}
	if err := registerCombo(hotkeyIDTogglePin, cfg.TogglePin); err != nil {
		res.TogglePinErr = err.Error()
	}
	return res
}

func registerCombo(id uintptr, combo string) error {
	trimmed := strings.TrimSpace(combo)
	if trimmed == "" {
		return nil
	}
	mods, vk, err := parseHotkeyCombo(trimmed)
	if err != nil {
		return err
	}
	ok, _, callErr := procRegisterHotKey.Call(0, id, uintptr(mods|MOD_NOREPEAT), uintptr(vk))
	if ok == 0 {
		return fmt.Errorf("快捷键 %s 已被其他应用占用 (%v)", trimmed, callErr)
	}
	return nil
}

func parseHotkeyCombo(combo string) (uint32, uint32, error) {
	parts := strings.Split(combo, "+")
	var mods uint32
	var vk uint32

	for _, raw := range parts {
		tok := strings.ToUpper(strings.TrimSpace(raw))
		if tok == "" {
			continue
		}
		switch tok {
		case "CTRL", "CONTROL":
			mods |= MOD_CONTROL
		case "ALT":
			mods |= MOD_ALT
		case "SHIFT":
			mods |= MOD_SHIFT
		case "WIN", "META", "SUPER":
			mods |= MOD_WIN
		default:
			code, ok := tokenToVK(tok)
			if !ok {
				return 0, 0, fmt.Errorf("不支持的按键: %s", tok)
			}
			vk = code
		}
	}
	if mods == 0 || vk == 0 {
		return 0, 0, fmt.Errorf("快捷键必须包含修饰键与主键（如 Ctrl+Alt+N）")
	}
	return mods, vk, nil
}

func tokenToVK(tok string) (uint32, bool) {
	if len(tok) == 1 {
		ch := tok[0]
		if ch >= 'A' && ch <= 'Z' {
			return uint32(ch), true
		}
		if ch >= '0' && ch <= '9' {
			return uint32(ch), true
		}
	}
	if strings.HasPrefix(tok, "F") && len(tok) >= 2 {
		if n, err := strconv.Atoi(tok[1:]); err == nil && n >= 1 && n <= 24 {
			return uint32(0x70 + (n - 1)), true
		}
	}
	switch tok {
	case "SPACE":
		return 0x20, true
	case "ENTER", "RETURN":
		return 0x0D, true
	case "TAB":
		return 0x09, true
	case "ESC", "ESCAPE":
		return 0x1B, true
	case "UP":
		return 0x26, true
	case "DOWN":
		return 0x28, true
	case "LEFT":
		return 0x25, true
	case "RIGHT":
		return 0x27, true
	case "INSERT":
		return 0x2D, true
	case "DELETE":
		return 0x2E, true
	case "HOME":
		return 0x24, true
	case "END":
		return 0x23, true
	case "PAGEUP":
		return 0x21, true
	case "PAGEDOWN":
		return 0x22, true
	case "`", "BACKQUOTE":
		return 0xC0, true
	case "-", "MINUS":
		return 0xBD, true
	case "=", "EQUAL":
		return 0xBB, true
	}
	return 0, false
}
