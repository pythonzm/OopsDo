//go:build windows

package win32

import (
	"unsafe"

	"pintodo/internal/domain"
)

const (
	minLogicalWidth    = 300
	minLogicalHeight   = 260
	collapsedLogicalH  = 44
)

// ClampBoundsToWorkArea ensures the widget stays cleanly inside the nearest active monitor's
// work area (excluding the taskbar), adapting minimum sizes to that monitor's DPI.
func ClampBoundsToWorkArea(b domain.WindowBounds, collapsed bool) domain.WindowBounds {
	rect := RECT{
		Left:   int32(b.X),
		Top:    int32(b.Y),
		Right:  int32(b.X + b.Width),
		Bottom: int32(b.Y + b.Height),
	}

	hMon, _, _ := procMonitorFromRect.Call(uintptr(unsafe.Pointer(&rect)), MONITOR_DEFAULTTONEAREST)
	if hMon == 0 {
		return b
	}

	var mi MONITORINFO
	mi.CbSize = uint32(unsafe.Sizeof(mi))
	r, _, _ := procGetMonitorInfoW.Call(hMon, uintptr(unsafe.Pointer(&mi)))
	if r == 0 {
		return b
	}

	dpi := int32(96)
	if procGetDpiForMonitor.Find() == nil {
		var dx, dy uint32
		hr, _, _ := procGetDpiForMonitor.Call(hMon, MDT_EFFECTIVE_DPI, uintptr(unsafe.Pointer(&dx)), uintptr(unsafe.Pointer(&dy)))
		if hr == 0 && dx > 0 {
			dpi = int32(dx)
		}
	}

	workW := int(mi.RcWork.Right - mi.RcWork.Left)
	workH := int(mi.RcWork.Bottom - mi.RcWork.Top)
	if workW <= 0 || workH <= 0 {
		return b
	}

	minW := int(mulDiv(minLogicalWidth, dpi, 96))
	minH := int(mulDiv(minLogicalHeight, dpi, 96))
	if collapsed {
		minH = int(mulDiv(collapsedLogicalH, dpi, 96))
	}

	w := b.Width
	h := b.Height
	if w < minW {
		w = minW
	}
	if w > workW {
		w = workW
	}
	if collapsed {
		h = minH
	} else {
		if h < minH {
			h = minH
		}
		if h > workH {
			h = workH
		}
	}

	x := b.X
	y := b.Y
	minX := int(mi.RcWork.Left)
	maxX := int(mi.RcWork.Right) - w
	minY := int(mi.RcWork.Top)
	maxY := int(mi.RcWork.Bottom) - h

	if x < minX {
		x = minX
	}
	if x > maxX {
		x = maxX
	}
	if y < minY {
		y = minY
	}
	if y > maxY {
		y = maxY
	}

	return domain.WindowBounds{
		X:      x,
		Y:      y,
		Width:  w,
		Height: h,
	}
}
