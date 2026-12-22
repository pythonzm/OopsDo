//go:build darwin

package darwin

/*
#include "bridge_darwin.h"
*/
import "C"

import (
	"fmt"
	"strings"
	"sync"

	"pintodo/internal/domain"
	"pintodo/internal/platform"
)

const (
	hotkeyIDQuickAdd  = 1
	hotkeyIDTogglePin = 2

	// Carbon EventHotKey modifier masks
	carbonCmdKey     = 1 << 8  // 0x0100
	carbonShiftKey   = 1 << 9  // 0x0200
	carbonOptionKey  = 1 << 11 // 0x0800
	carbonControlKey = 1 << 12 // 0x1000
)

type HotkeyManager struct {
	mu sync.RWMutex
	cb platform.HotkeyCallbacks
}

var (
	activeHotkeyMu sync.RWMutex
	activeHotkey   *HotkeyManager
)

func NewHotkeyManager() *HotkeyManager {
	return &HotkeyManager{}
}

func (h *HotkeyManager) Start(cfg domain.HotkeyConfig, cb platform.HotkeyCallbacks) platform.HotkeyResult {
	h.mu.Lock()
	h.cb = cb
	h.mu.Unlock()

	activeHotkeyMu.Lock()
	activeHotkey = h
	activeHotkeyMu.Unlock()

	C.pintodo_hotkey_install_handler()
	return h.apply(cfg)
}

func (h *HotkeyManager) Update(cfg domain.HotkeyConfig) platform.HotkeyResult {
	return h.apply(cfg)
}

func (h *HotkeyManager) Stop() {
	C.pintodo_hotkey_cleanup()
	activeHotkeyMu.Lock()
	if activeHotkey == h {
		activeHotkey = nil
	}
	activeHotkeyMu.Unlock()
}

func (h *HotkeyManager) handlePressed(id int) {
	h.mu.RLock()
	cb := h.cb
	h.mu.RUnlock()

	switch id {
	case hotkeyIDQuickAdd:
		if cb.OnQuickAdd != nil {
			cb.OnQuickAdd()
		}
	case hotkeyIDTogglePin:
		if cb.OnTogglePin != nil {
			cb.OnTogglePin()
		}
	}
}

func (h *HotkeyManager) apply(cfg domain.HotkeyConfig) platform.HotkeyResult {
	C.pintodo_hotkey_unregister(hotkeyIDQuickAdd)
	C.pintodo_hotkey_unregister(hotkeyIDTogglePin)

	var res platform.HotkeyResult
	if err := registerCarbonCombo(hotkeyIDQuickAdd, cfg.QuickAdd); err != nil {
		res.QuickAddErr = err.Error()
	}
	if err := registerCarbonCombo(hotkeyIDTogglePin, cfg.TogglePin); err != nil {
		res.TogglePinErr = err.Error()
	}
	return res
}

func registerCarbonCombo(id int, combo string) error {
	trimmed := strings.TrimSpace(combo)
	if trimmed == "" {
		return nil
	}
	mods, keyCode, err := parseCarbonCombo(trimmed)
	if err != nil {
		return err
	}
	if C.pintodo_hotkey_register(C.int(id), C.uint(mods), C.uint(keyCode)) == 0 {
		return fmt.Errorf("shortcut %s is already in use by another app", trimmed)
	}
	return nil
}

func parseCarbonCombo(combo string) (uint32, uint32, error) {
	parts := strings.Split(combo, "+")
	var mods uint32
	var keyCode uint32
	hasKey := false

	for _, raw := range parts {
		tok := strings.ToUpper(strings.TrimSpace(raw))
		if tok == "" {
			continue
		}
		switch tok {
		case "CTRL", "CONTROL":
			mods |= carbonControlKey
		case "ALT", "OPT", "OPTION":
			mods |= carbonOptionKey
		case "SHIFT":
			mods |= carbonShiftKey
		case "CMD", "COMMAND", "WIN", "META", "SUPER":
			mods |= carbonCmdKey
		default:
			kc, ok := tokenToCarbonKeyCode(tok)
			if !ok {
				return 0, 0, fmt.Errorf("unsupported key: %s", tok)
			}
			keyCode = kc
			hasKey = true
		}
	}
	if mods == 0 || !hasKey {
		return 0, 0, fmt.Errorf("shortcut must include a modifier and a key")
	}
	return mods, keyCode, nil
}

// Standard ANSI macOS virtual key codes (HIToolbox/Events.h).
var carbonKeyMap = map[string]uint32{
	"A": 0x00, "S": 0x01, "D": 0x02, "F": 0x03, "H": 0x04, "G": 0x05,
	"Z": 0x06, "X": 0x07, "C": 0x08, "V": 0x09, "B": 0x0B, "Q": 0x0C,
	"W": 0x0D, "E": 0x0E, "R": 0x0F, "Y": 0x10, "T": 0x11,
	"1": 0x12, "2": 0x13, "3": 0x14, "4": 0x15, "6": 0x16, "5": 0x17,
	"=": 0x18, "EQUAL": 0x18, "9": 0x19, "7": 0x1A, "-": 0x1B, "MINUS": 0x1B,
	"8": 0x1C, "0": 0x1D, "O": 0x1F, "U": 0x20, "I": 0x22, "P": 0x23,
	"L": 0x25, "J": 0x26, "K": 0x28, "N": 0x2D, "M": 0x2E,
	"`": 0x32, "BACKQUOTE": 0x32,
	"RETURN": 0x24, "ENTER": 0x24, "TAB": 0x30, "SPACE": 0x31,
	"DELETE": 0x33, "ESC": 0x35, "ESCAPE": 0x35,
	"F1": 0x7A, "F2": 0x78, "F3": 0x63, "F4": 0x76, "F5": 0x60, "F6": 0x61,
	"F7": 0x62, "F8": 0x64, "F9": 0x65, "F10": 0x6D, "F11": 0x67, "F12": 0x6F,
	"HOME": 0x73, "PAGEUP": 0x74, "END": 0x77, "PAGEDOWN": 0x79,
	"LEFT": 0x7B, "RIGHT": 0x7C, "DOWN": 0x7D, "UP": 0x7E,
}

func tokenToCarbonKeyCode(tok string) (uint32, bool) {
	kc, ok := carbonKeyMap[tok]
	return kc, ok
}
