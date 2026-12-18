//go:build windows

package win32

import (
	"unsafe"

	"pintodo/internal/domain"
)

const (
	minLogicalWidth        = 300
	minLogicalHeight       = 260
	collapsedLogicalH      = 44
	capsuleLogicalW        = 24
	capsuleLogicalH        = 116
	topCapsuleLogicalW     = 136
	topCapsuleLogicalH     = 22
	edgeSnapThresholdDip   = 14
	anchorMarginPx         = 16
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

// DetectEdgeDock checks whether the dragged window touches the left, right, or top edge of
// its monitor's work area (within edgeSnapThresholdDip). Returns ("left"|"right"|"top"|"", snappedBounds).
func DetectEdgeDock(b domain.WindowBounds) (string, domain.WindowBounds) {
	m := getMonitorMetricsForBounds(b)
	if !m.ok {
		return "", b
	}
	threshold := int(mulDiv(edgeSnapThresholdDip, m.dpi, 96))
	snapped := b

	distLeft := b.X - int(m.work.Left)
	distRight := int(m.work.Right) - (b.X + b.Width)
	distTop := b.Y - int(m.work.Top)

	// Prefer left/right over top if user drags into a top corner.
	if distLeft <= threshold {
		snapped.X = int(m.work.Left)
		return "left", ClampBoundsToWorkArea(snapped, false, domain.CollapseStyleBar, "left")
	}
	if distRight <= threshold {
		snapped.X = int(m.work.Right) - b.Width
		return "right", ClampBoundsToWorkArea(snapped, false, domain.CollapseStyleBar, "right")
	}
	if distTop <= threshold {
		snapped.Y = int(m.work.Top)
		return "top", ClampBoundsToWorkArea(snapped, false, domain.CollapseStyleBar, "top")
	}
	return "", b
}

// ClampBoundsToWorkArea ensures the widget stays cleanly inside the nearest active monitor's
// work area (excluding the taskbar), adapting minimum sizes to that monitor's DPI.
func ClampBoundsToWorkArea(b domain.WindowBounds, collapsed bool, style domain.CollapseStyle, dockSide string) domain.WindowBounds {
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
		if dockSide == "top" {
			w = int(mulDiv(topCapsuleLogicalW, m.dpi, 96))
			h = int(mulDiv(topCapsuleLogicalH, m.dpi, 96))
		} else {
			w = int(mulDiv(capsuleLogicalW, m.dpi, 96))
			h = int(mulDiv(capsuleLogicalH, m.dpi, 96))
		}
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
	return ClampBoundsToWorkArea(out, false, domain.CollapseStyleBar, "")
}

// ComputeCapsuleBounds docks the compact edge capsule flush to the specified or nearest screen edge.
func ComputeCapsuleBounds(cur domain.WindowBounds, preferredSide string) (domain.WindowBounds, string) {
	m := getMonitorMetricsForBounds(cur)
	if !m.ok {
		side := preferredSide
		if side != "left" && side != "right" && side != "top" {
			side = "right"
		}
		if side == "top" {
			return domain.WindowBounds{X: cur.X, Y: cur.Y, Width: topCapsuleLogicalW, Height: topCapsuleLogicalH}, side
		}
		return domain.WindowBounds{X: cur.X, Y: cur.Y, Width: capsuleLogicalW, Height: capsuleLogicalH}, side
	}

	side := preferredSide
	if side != "left" && side != "right" && side != "top" {
		centerX := cur.X + cur.Width/2
		midX := int(m.work.Left+m.work.Right) / 2
		if centerX < midX {
			side = "left"
		} else {
			side = "right"
		}
	}

	if side == "top" {
		w := int(mulDiv(topCapsuleLogicalW, m.dpi, 96))
		h := int(mulDiv(topCapsuleLogicalH, m.dpi, 96))
		x := cur.X + (cur.Width-w)/2
		pad := int(mulDiv(12, m.dpi, 96))
		minX := int(m.work.Left) + pad
		maxX := int(m.work.Right) - w - pad
		if x < minX {
			x = minX
		}
		if x > maxX {
			x = maxX
		}
		return domain.WindowBounds{X: x, Y: int(m.work.Top), Width: w, Height: h}, "top"
	}

	w := int(mulDiv(capsuleLogicalW, m.dpi, 96))
	h := int(mulDiv(capsuleLogicalH, m.dpi, 96))
	x := int(m.work.Right) - w
	if side == "left" {
		x = int(m.work.Left)
	}
	y := cur.Y + (cur.Height-h)/4
	if cur.Height <= h+20 {
		y = cur.Y
	}
	pad := int(mulDiv(12, m.dpi, 96))
	minY := int(m.work.Top) + pad
	maxY := int(m.work.Bottom) - h - pad
	if y < minY {
		y = minY
	}
	if y > maxY {
		y = maxY
	}
	return domain.WindowBounds{X: x, Y: y, Width: w, Height: h}, side
}

// ComputeEdgePreviewBounds slides out a full-size interactive card flush with the docked screen edge.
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

	var out domain.WindowBounds
	switch dockSide {
	case "left":
		out = domain.WindowBounds{
			X:      int(m.work.Left),
			Y:      expanded.Y,
			Width:  w,
			Height: h,
		}
	case "top":
		out = domain.WindowBounds{
			X:      expanded.X,
			Y:      int(m.work.Top),
			Width:  w,
			Height: h,
		}
	default: // right
		out = domain.WindowBounds{
			X:      int(m.work.Right) - w,
			Y:      expanded.Y,
			Width:  w,
			Height: h,
		}
	}
	return ClampBoundsToWorkArea(out, false, domain.CollapseStyleBar, dockSide)
}
