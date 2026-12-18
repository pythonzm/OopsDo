//go:build windows

package win32

import (
	"unsafe"

	"pintodo/internal/domain"
)

const (
	minLogicalWidth   = 300
	minLogicalHeight  = 260
	collapsedLogicalH = 44
	capsuleLogicalW   = 40
	capsuleLogicalH   = 148
	anchorMarginPx    = 16
)

type monitorMetrics struct {
	work RECT
	dpi  int32
	ok   bool
}

func getMonitorMetricsForBounds(b domain.WindowBounds) monitorMetrics {
	rect := RECT{
		Left:   int32(b.X),
		Top:    int32(b.Y),
		Right:  int32(b.X + b.Width),
		Bottom: int32(b.Y + b.Height),
	}
	hMon, _, _ := procMonitorFromRect.Call(uintptr(unsafe.Pointer(&rect)), MONITOR_DEFAULTTONEAREST)
	if hMon == 0 {
		return monitorMetrics{}
	}
	var mi MONITORINFO
	mi.CbSize = uint32(unsafe.Sizeof(mi))
	if r, _, _ := procGetMonitorInfoW.Call(hMon, uintptr(unsafe.Pointer(&mi))); r == 0 {
		return monitorMetrics{}
	}
	dpi := int32(96)
	if procGetDpiForMonitor.Find() == nil {
		var dx, dy uint32
		hr, _, _ := procGetDpiForMonitor.Call(hMon, MDT_EFFECTIVE_DPI, uintptr(unsafe.Pointer(&dx)), uintptr(unsafe.Pointer(&dy)))
		if hr == 0 && dx > 0 {
			dpi = int32(dx)
		}
	}
	return monitorMetrics{work: mi.RcWork, dpi: dpi, ok: true}
}

// ClampBoundsToWorkArea ensures the widget stays cleanly inside the nearest active monitor's
// work area (excluding the taskbar), adapting minimum sizes to that monitor's DPI.
func ClampBoundsToWorkArea(b domain.WindowBounds, collapsed bool, style domain.CollapseStyle) domain.WindowBounds {
	m := getMonitorMetricsForBounds(b)
	if !m.ok {
		return b
	}

	workW := int(m.work.Right - m.work.Left)
	workH := int(m.work.Bottom - m.work.Top)
	if workW <= 0 || workH <= 0 {
		return b
	}

	w := b.Width
	h := b.Height

	if collapsed && style == domain.CollapseStyleCapsule {
		w = int(mulDiv(capsuleLogicalW, m.dpi, 96))
		h = int(mulDiv(capsuleLogicalH, m.dpi, 96))
	} else {
		minW := int(mulDiv(minLogicalWidth, m.dpi, 96))
		if w < minW {
			w = minW
		}
		if w > workW {
			w = workW
		}
		if collapsed {
			h = int(mulDiv(collapsedLogicalH, m.dpi, 96))
		} else {
			minH := int(mulDiv(minLogicalHeight, m.dpi, 96))
			if h < minH {
				h = minH
			}
			if h > workH {
				h = workH
			}
		}
	}

	x := b.X
	y := b.Y
	minX := int(m.work.Left)
	maxX := int(m.work.Right) - w
	minY := int(m.work.Top)
	maxY := int(m.work.Bottom) - h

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

// ComputeAnchoredBounds aligns bounds cleanly to a corner or center of the current monitor's work area.
func ComputeAnchoredBounds(cur domain.WindowBounds, corner domain.AnchorCorner) domain.WindowBounds {
	m := getMonitorMetricsForBounds(cur)
	if !m.ok {
		return cur
	}
	margin := int(mulDiv(anchorMarginPx, m.dpi, 96))
	out := cur

	switch corner {
	case domain.AnchorTopLeft:
		out.X = int(m.work.Left) + margin
		out.Y = int(m.work.Top) + margin
	case domain.AnchorTopRight:
		out.X = int(m.work.Right) - cur.Width - margin
		out.Y = int(m.work.Top) + margin
	case domain.AnchorBottomLeft:
		out.X = int(m.work.Left) + margin
		out.Y = int(m.work.Bottom) - cur.Height - margin
	case domain.AnchorBottomRight:
		out.X = int(m.work.Right) - cur.Width - margin
		out.Y = int(m.work.Bottom) - cur.Height - margin
	case domain.AnchorCenter:
		out.X = int(m.work.Left) + (int(m.work.Right-m.work.Left)-cur.Width)/2
		out.Y = int(m.work.Top) + (int(m.work.Bottom-m.work.Top)-cur.Height)/2
	}
	return ClampBoundsToWorkArea(out, false, domain.CollapseStyleBar)
}

// ComputeCapsuleBounds docks the compact edge capsule flush to the nearest left/right monitor edge.
func ComputeCapsuleBounds(cur domain.WindowBounds, preferredSide string) (domain.WindowBounds, string) {
	m := getMonitorMetricsForBounds(cur)
	if !m.ok {
		side := preferredSide
		if side != "left" && side != "right" {
			side = "right"
		}
		return domain.WindowBounds{X: cur.X, Y: cur.Y, Width: capsuleLogicalW, Height: capsuleLogicalH}, side
	}

	side := preferredSide
	centerX := cur.X + cur.Width/2
	midX := int(m.work.Left+m.work.Right) / 2
	if centerX < midX {
		side = "left"
	} else {
		side = "right"
	}

	w := int(mulDiv(capsuleLogicalW, m.dpi, 96))
	h := int(mulDiv(capsuleLogicalH, m.dpi, 96))
	x := int(m.work.Right) - w
	if side == "left" {
		x = int(m.work.Left)
	}
	y := cur.Y
	minY := int(m.work.Top) + int(mulDiv(12, m.dpi, 96))
	maxY := int(m.work.Bottom) - h - int(mulDiv(12, m.dpi, 96))
	if y < minY {
		y = minY
	}
	if y > maxY {
		y = maxY
	}
	return domain.WindowBounds{X: x, Y: y, Width: w, Height: h}, side
}

// ComputeEdgePreviewBounds slides out a full-size interactive preview card anchored to the same edge.
func ComputeEdgePreviewBounds(capsule domain.WindowBounds, expanded domain.WindowBounds, dockSide string) domain.WindowBounds {
	m := getMonitorMetricsForBounds(capsule)
	if !m.ok {
		return expanded
	}
	w := expanded.Width
	h := expanded.Height
	if w < int(mulDiv(minLogicalWidth, m.dpi, 96)) {
		w = int(mulDiv(360, m.dpi, 96))
	}
	if h < int(mulDiv(minLogicalHeight, m.dpi, 96)) {
		h = int(mulDiv(540, m.dpi, 96))
	}
	gap := int(mulDiv(8, m.dpi, 96))
	x := int(m.work.Right) - w - gap
	if dockSide == "left" {
		x = int(m.work.Left) + gap
	}
	out := domain.WindowBounds{
		X:      x,
		Y:      capsule.Y,
		Width:  w,
		Height: h,
	}
	return ClampBoundsToWorkArea(out, false, domain.CollapseStyleBar)
}
