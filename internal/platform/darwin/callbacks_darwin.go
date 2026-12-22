//go:build darwin

package darwin

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Cocoa -framework Carbon -framework CoreGraphics -framework UniformTypeIdentifiers
#include "bridge_darwin.h"
*/
import "C"
import "pintodo/internal/domain"

//export pintodoDarwinOnBoundsChanged
func pintodoDarwinOnBoundsChanged(x, y, w, h C.int) {
	activeWindowMu.RLock()
	win := activeWindow
	activeWindowMu.RUnlock()
	if win != nil {
		go win.handleNativeBoundsChanged(domain.WindowBounds{
			X:      int(x),
			Y:      int(y),
			Width:  int(w),
			Height: int(h),
		})
	}
}

//export pintodoDarwinOnPowerResume
func pintodoDarwinOnPowerResume() {
	activeWindowMu.RLock()
	win := activeWindow
	activeWindowMu.RUnlock()
	if win != nil {
		go win.handlePowerResume()
	}
}

//export pintodoDarwinOnThemeChanged
func pintodoDarwinOnThemeChanged(isDark C.int) {
	activeWindowMu.RLock()
	win := activeWindow
	activeWindowMu.RUnlock()
	if win != nil {
		go win.handleThemeChanged(isDark != 0)
	}
}

//export pintodoDarwinOnTrayAction
func pintodoDarwinOnTrayAction(action C.int) {
	activeTrayMu.RLock()
	tr := activeTray
	activeTrayMu.RUnlock()
	if tr != nil {
		go tr.handleAction(int(action))
	}
}

//export pintodoDarwinOnHotkey
func pintodoDarwinOnHotkey(id C.int) {
	activeHotkeyMu.RLock()
	hk := activeHotkey
	activeHotkeyMu.RUnlock()
	if hk != nil {
		go hk.handlePressed(int(id))
	}
}
