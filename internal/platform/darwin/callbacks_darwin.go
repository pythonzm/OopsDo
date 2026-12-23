//go:build darwin

package darwin

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Cocoa -framework Carbon -framework CoreGraphics -framework UniformTypeIdentifiers
#include "bridge_darwin.h"
*/
import "C"
import "oopsdo/internal/domain"

//export oopsdoDarwinOnBoundsChanged
func oopsdoDarwinOnBoundsChanged(x, y, w, h C.int) {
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

//export oopsdoDarwinOnPowerResume
func oopsdoDarwinOnPowerResume() {
	activeWindowMu.RLock()
	win := activeWindow
	activeWindowMu.RUnlock()
	if win != nil {
		go win.handlePowerResume()
	}
}

//export oopsdoDarwinOnThemeChanged
func oopsdoDarwinOnThemeChanged(isDark C.int) {
	activeWindowMu.RLock()
	win := activeWindow
	activeWindowMu.RUnlock()
	if win != nil {
		go win.handleThemeChanged(isDark != 0)
	}
}

//export oopsdoDarwinOnTrayAction
func oopsdoDarwinOnTrayAction(action C.int) {
	activeTrayMu.RLock()
	tr := activeTray
	activeTrayMu.RUnlock()
	if tr != nil {
		go tr.handleAction(int(action))
	}
}

//export oopsdoDarwinOnHotkey
func oopsdoDarwinOnHotkey(id C.int) {
	activeHotkeyMu.RLock()
	hk := activeHotkey
	activeHotkeyMu.RUnlock()
	if hk != nil {
		go hk.handlePressed(int(id))
	}
}
