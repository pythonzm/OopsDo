//go:build darwin

package darwin

/*
#include "bridge_darwin.h"
*/
import "C"

import (
	"errors"
	"sync"
	"unsafe"

	"pintodo/internal/domain"
	"pintodo/internal/platform"
)

type Tray struct {
	mu      sync.RWMutex
	pinMode domain.PinMode
	locked  bool
	locale  string
	cb      platform.TrayCallbacks
}

var (
	activeTrayMu sync.RWMutex
	activeTray   *Tray
)

func NewTray() *Tray {
	return &Tray{
		pinMode: domain.PinModeDesktop,
		locale:  "zh",
	}
}

func (t *Tray) Start(iconPNG []byte, cb platform.TrayCallbacks) error {
	t.mu.Lock()
	t.cb = cb
	pinMode := t.pinMode
	locked := t.locked
	locale := t.locale
	t.mu.Unlock()

	activeTrayMu.Lock()
	activeTray = t
	activeTrayMu.Unlock()

	var ptr *C.uchar
	var length C.int
	if len(iconPNG) > 0 {
		ptr = (*C.uchar)(unsafe.Pointer(&iconPNG[0]))
		length = C.int(len(iconPNG))
	}
	if C.pintodo_tray_start(ptr, length) == 0 {
		return errors.New("failed to create macOS status bar item")
	}
	t.pushNativeState(pinMode, locked, locale)
	return nil
}

func (t *Tray) UpdateState(pinMode domain.PinMode, locked bool) {
	t.mu.Lock()
	t.pinMode = pinMode
	t.locked = locked
	locale := t.locale
	t.mu.Unlock()
	t.pushNativeState(pinMode, locked, locale)
}

func (t *Tray) SetLocale(locale string) {
	if locale != "en" {
		locale = "zh"
	}
	t.mu.Lock()
	t.locale = locale
	pinMode := t.pinMode
	locked := t.locked
	t.mu.Unlock()
	t.pushNativeState(pinMode, locked, locale)
}

func (t *Tray) Recreate() {}

func (t *Tray) Stop() {
	C.pintodo_tray_stop()
	activeTrayMu.Lock()
	if activeTray == t {
		activeTray = nil
	}
	activeTrayMu.Unlock()
}

func (t *Tray) pushNativeState(pinMode domain.PinMode, locked bool, locale string) {
	top := 0
	if pinMode == domain.PinModeTopmost {
		top = 1
	}
	lck := 0
	if locked {
		lck = 1
	}
	en := 0
	if locale == "en" {
		en = 1
	}
	C.pintodo_tray_update(C.int(top), C.int(lck), C.int(en))
}

func (t *Tray) handleAction(action int) {
	t.mu.RLock()
	cb := t.cb
	t.mu.RUnlock()

	switch action {
	case 1:
		if cb.OnShow != nil {
			cb.OnShow()
		}
	case 2:
		if cb.OnTogglePin != nil {
			cb.OnTogglePin()
		}
	case 3:
		if cb.OnToggleLock != nil {
			cb.OnToggleLock()
		}
	case 4:
		if cb.OnOpenSettings != nil {
			cb.OnOpenSettings()
		}
	case 5:
		if cb.OnQuit != nil {
			cb.OnQuit()
		}
	}
}
