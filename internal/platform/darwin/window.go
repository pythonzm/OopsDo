//go:build darwin

package darwin

/*
#include <stdlib.h>
#include "bridge_darwin.h"
*/
import "C"

import (
	"errors"
	"sync"
	"time"
	"unsafe"

	"pintodo/internal/domain"
	"pintodo/internal/platform"
)

const (
	minLogicalWidth      = 300
	minLogicalHeight     = 260
	collapsedLogicalH    = 44
	capsuleLogicalW      = 24
	capsuleLogicalH      = 116
	topCapsuleLogicalW   = 136
	topCapsuleLogicalH   = 22
	edgeSnapThresholdPts = 22
	anchorMarginPts      = 16
)

type workArea struct {
	X, Y, W, H int
	ok         bool
}

type Window struct {
	mu              sync.RWMutex
	attached        bool
	pinMode         domain.PinMode
	positionLocked  bool
	collapsed       bool
	collapseStyle   domain.CollapseStyle
	autoEdgeHide    bool
	edgeDocked      bool
	edgeHidden      bool
	edgeHold        bool
	selfMovingUntil time.Time
	dockSide        string
	expandedBounds  domain.WindowBounds
	capsuleBounds   domain.WindowBounds
	cb              platform.WindowCallbacks

	stopCh    chan struct{}
	closeOnce sync.Once
}

var (
	activeWindowMu sync.RWMutex
	activeWindow   *Window
)

func NewWindow() *Window {
	return &Window{
		pinMode:      domain.PinModeDesktop,
		autoEdgeHide: true,
		dockSide:     "right",
		stopCh:       make(chan struct{}),
	}
}

func (w *Window) setBoundsManaged(b domain.WindowBounds) {
	w.mu.Lock()
	w.selfMovingUntil = time.Now().Add(350 * time.Millisecond)
	w.mu.Unlock()
	C.pintodo_win_set_bounds(C.int(b.X), C.int(b.Y), C.int(b.Width), C.int(b.Height))
}

func (w *Window) Attach(windowTitle string, initial domain.Settings, cb platform.WindowCallbacks) error {
	w.mu.Lock()
	w.pinMode = initial.PinMode
	w.positionLocked = initial.PositionLocked
	w.collapsed = initial.Collapsed
	w.collapseStyle = initial.CollapseStyle
	w.autoEdgeHide = initial.AutoEdgeHide
	w.edgeDocked = initial.EdgeDocked && initial.AutoEdgeHide
	w.dockSide = initial.DockSide
	if w.dockSide != "left" && w.dockSide != "right" && w.dockSide != "top" {
		w.dockSide = "right"
	}
	w.expandedBounds = initial.ExpandedBounds
	w.cb = cb
	w.mu.Unlock()

	activeWindowMu.Lock()
	activeWindow = w
	activeWindowMu.Unlock()

	cTitle := C.CString(windowTitle)
	defer C.free(unsafe.Pointer(cTitle))

	isTopmost := 0
	if initial.PinMode == domain.PinModeTopmost {
		isTopmost = 1
	}
	locked := 0
	if initial.PositionLocked {
		locked = 1
	}
	dark := 0
	if w.resolveDark(initial.Theme) {
		dark = 1
	}

	if C.pintodo_win_attach(cTitle, C.int(isTopmost), C.int(locked), C.int(dark)) == 0 {
		return errors.New("could not locate PinTodo NSWindow")
	}

	w.mu.Lock()
	w.attached = true
	w.mu.Unlock()

	startAsCapsule := (initial.Collapsed && initial.CollapseStyle == domain.CollapseStyleCapsule) ||
		(initial.EdgeDocked && initial.AutoEdgeHide && !initial.Collapsed)

	var target domain.WindowBounds
	if startAsCapsule {
		ref := initial.ExpandedBounds
		if ref.Width < minLogicalWidth || ref.Height < minLogicalHeight {
			ref = initial.Bounds
		}
		capBounds, side := computeCapsuleBounds(ref, w.dockSide)
		target = capBounds
		w.mu.Lock()
		w.dockSide = side
		w.capsuleBounds = capBounds
		w.edgeHidden = true
		w.mu.Unlock()
	} else {
		bounds := initial.Bounds
		if initial.Collapsed {
			bounds.Height = collapsedLogicalH
		}
		target = clampBoundsToWorkArea(bounds, initial.Collapsed, initial.CollapseStyle, w.dockSide)
		if !initial.Collapsed {
			w.mu.Lock()
			w.expandedBounds = target
			w.mu.Unlock()
		}
	}

	w.setBoundsManaged(target)
	go w.edgeAndDragWatcherLoop(target)
	return nil
}

func (w *Window) ApplyPinMode(mode domain.PinMode) error {
	w.mu.Lock()
	w.pinMode = mode
	attached := w.attached
	w.mu.Unlock()
	if !attached {
		return nil
	}
	if mode == domain.PinModeTopmost {
		C.pintodo_win_set_pin_mode(1)
	} else {
		C.pintodo_win_set_pin_mode(0)
	}
	return nil
}

func (w *Window) SetPositionLocked(locked bool) {
	w.mu.Lock()
	w.positionLocked = locked
	attached := w.attached
	w.mu.Unlock()
	if !attached {
		return
	}
	if locked {
		C.pintodo_win_set_locked(1)
	} else {
		C.pintodo_win_set_locked(0)
	}
}

func (w *Window) SetAutoEdgeHide(enabled bool) {
	w.mu.Lock()
	w.autoEdgeHide = enabled
	if !enabled {
		w.edgeDocked = false
		if w.edgeHidden && !w.collapsed {
			w.edgeHidden = false
			exp := w.expandedBounds
			cb := w.cb
			w.mu.Unlock()
			w.setBoundsManaged(clampBoundsToWorkArea(exp, false, domain.CollapseStyleBar, ""))
			if cb.OnEdgeHiddenChanged != nil {
				go cb.OnEdgeHiddenChanged(false)
			}
			return
		}
	}
	w.mu.Unlock()
}

func (w *Window) SetEdgeHold(hold bool) {
	w.mu.Lock()
	w.edgeHold = hold
	w.mu.Unlock()
}

func (w *Window) UndockEdge(expandedBounds domain.WindowBounds) (domain.WindowBounds, error) {
	w.mu.Lock()
	w.edgeDocked = false
	w.edgeHidden = false
	w.collapsed = false
	if expandedBounds.Width >= minLogicalWidth && expandedBounds.Height >= minLogicalHeight {
		w.expandedBounds = expandedBounds
	}
	exp := w.expandedBounds
	cb := w.cb
	w.mu.Unlock()

	target := clampBoundsToWorkArea(exp, false, domain.CollapseStyleBar, "")
	w.setBoundsManaged(target)
	if cb.OnEdgeHiddenChanged != nil {
		go cb.OnEdgeHiddenChanged(false)
	}
	return target, nil
}

func (w *Window) SetCollapsed(collapsed bool, style domain.CollapseStyle, expandedBounds domain.WindowBounds, dockSide string) (domain.WindowBounds, string, error) {
	w.mu.Lock()
	w.collapsed = collapsed
	w.collapseStyle = style
	if collapsed {
		w.edgeDocked = false
	}
	if expandedBounds.Width >= minLogicalWidth && expandedBounds.Height >= minLogicalHeight {
		w.expandedBounds = expandedBounds
	}
	cb := w.cb
	w.mu.Unlock()

	cur, err := w.GetBounds()
	if err != nil {
		cur = expandedBounds
	}
	outSide := dockSide
	if outSide != "left" && outSide != "right" && outSide != "top" {
		outSide = "right"
	}

	var target domain.WindowBounds
	if collapsed {
		if style == domain.CollapseStyleCapsule {
			target, outSide = computeCapsuleBounds(cur, "")
			w.mu.Lock()
			w.dockSide = outSide
			w.capsuleBounds = target
			w.edgeHidden = true
			w.mu.Unlock()
		} else {
			target = cur
			target.Height = collapsedLogicalH
			w.mu.Lock()
			w.edgeHidden = false
			w.mu.Unlock()
		}
	} else {
		w.mu.Lock()
		w.edgeHidden = false
		w.mu.Unlock()
		if expandedBounds.Width >= minLogicalWidth && expandedBounds.Height >= minLogicalHeight {
			target = expandedBounds
		} else {
			target = cur
			if target.Width < minLogicalWidth {
				target.Width = 360
			}
			if target.Height < minLogicalHeight {
				target.Height = 540
			}
		}
		target = clampBoundsToWorkArea(target, false, style, outSide)
	}

	w.setBoundsManaged(target)
	if cb.OnEdgeHiddenChanged != nil {
		w.mu.RLock()
		h := w.edgeHidden
		w.mu.RUnlock()
		go cb.OnEdgeHiddenChanged(h)
	}
	return target, outSide, nil
}

func (w *Window) SetEdgePreview(open bool, expandedBounds domain.WindowBounds, dockSide string) (domain.WindowBounds, error) {
	w.mu.Lock()
	eligible := w.edgeDocked || (w.collapsed && w.collapseStyle == domain.CollapseStyleCapsule)
	if !eligible || !w.attached {
		w.mu.Unlock()
		return w.GetBounds()
	}
	if expandedBounds.Width >= minLogicalWidth && expandedBounds.Height >= minLogicalHeight {
		w.expandedBounds = expandedBounds
	}
	if dockSide == "left" || dockSide == "right" || dockSide == "top" {
		w.dockSide = dockSide
	}
	side := w.dockSide
	exp := w.expandedBounds
	capBounds := w.capsuleBounds
	w.edgeHidden = !open
	cb := w.cb
	w.mu.Unlock()

	var target domain.WindowBounds
	if open {
		if capBounds.Width == 0 {
			capBounds, _ = computeCapsuleBounds(exp, side)
		}
		target = computeEdgePreviewBounds(capBounds, exp, side)
	} else {
		capBounds, _ = computeCapsuleBounds(exp, side)
		w.mu.Lock()
		w.capsuleBounds = capBounds
		w.mu.Unlock()
		target = capBounds
	}

	if cb.OnEdgeHiddenChanged != nil {
		go cb.OnEdgeHiddenChanged(!open)
	}
	w.setBoundsManaged(target)
	return target, nil
}

func (w *Window) AnchorToCorner(corner domain.AnchorCorner) (domain.WindowBounds, error) {
	w.mu.Lock()
	w.edgeDocked = false
	w.edgeHidden = false
	w.collapsed = false
	exp := w.expandedBounds
	cb := w.cb
	w.mu.Unlock()

	cur, err := w.GetBounds()
	if err != nil || cur.Width < minLogicalWidth || cur.Height < minLogicalHeight {
		cur = exp
	}
	target := computeAnchoredBounds(cur, corner)
	w.mu.Lock()
	w.expandedBounds = target
	w.mu.Unlock()

	w.setBoundsManaged(target)
	if cb.OnEdgeHiddenChanged != nil {
		go cb.OnEdgeHiddenChanged(false)
	}
	return target, nil
}

func (w *Window) SetDarkMode(dark bool) {
	if dark {
		C.pintodo_win_set_dark_mode(1)
	} else {
		C.pintodo_win_set_dark_mode(0)
	}
}

func (w *Window) ShowAndFocus() {
	w.mu.RLock()
	isTopmost := w.pinMode == domain.PinModeTopmost
	edgeHidden := w.edgeHidden
	exp := w.expandedBounds
	side := w.dockSide
	w.mu.RUnlock()

	if edgeHidden {
		_, _ = w.SetEdgePreview(true, exp, side)
	}
	if isTopmost {
		C.pintodo_win_show_focus(1)
	} else {
		C.pintodo_win_show_focus(0)
	}
}

func (w *Window) Hide() {
	C.pintodo_win_hide()
}

func (w *Window) GetBounds() (domain.WindowBounds, error) {
	var x, y, width, height C.int
	if C.pintodo_win_get_bounds(&x, &y, &width, &height) == 0 {
		return domain.WindowBounds{}, errors.New("window not attached")
	}
	return domain.WindowBounds{
		X:      int(x),
		Y:      int(y),
		Width:  int(width),
		Height: int(height),
	}, nil
}

func (w *Window) ClampToWorkArea() (domain.WindowBounds, error) {
	cur, err := w.GetBounds()
	if err != nil {
		return domain.WindowBounds{}, err
	}
	w.mu.RLock()
	collapsed := w.collapsed
	style := w.collapseStyle
	side := w.dockSide
	w.mu.RUnlock()
	clamped := clampBoundsToWorkArea(cur, collapsed, style, side)
	if clamped != cur {
		w.setBoundsManaged(clamped)
	}
	return clamped, nil
}

func (w *Window) IsSystemDarkTheme() bool {
	return C.pintodo_win_is_system_dark() != 0
}

func (w *Window) Close() {
	w.closeOnce.Do(func() {
		close(w.stopCh)
		C.pintodo_win_detach()
		activeWindowMu.Lock()
		if activeWindow == w {
			activeWindow = nil
		}
		activeWindowMu.Unlock()
	})
}

func (w *Window) resolveDark(mode domain.ThemeMode) bool {
	switch mode {
	case domain.ThemeDark:
		return true
	case domain.ThemeLight:
		return false
	default:
		return w.IsSystemDarkTheme()
	}
}

func (w *Window) handleNativeBoundsChanged(b domain.WindowBounds) {
	w.mu.RLock()
	selfMoving := time.Now().Before(w.selfMovingUntil)
	edgeHidden := w.edgeHidden
	cb := w.cb
	w.mu.RUnlock()

	if selfMoving || edgeHidden {
		return
	}
	if b.Width >= minLogicalWidth && b.Height >= minLogicalHeight {
		w.mu.Lock()
		w.expandedBounds = b
		w.mu.Unlock()
	}
	if cb.OnBoundsChanged != nil {
		cb.OnBoundsChanged(b)
	}
}

func (w *Window) handlePowerResume() {
	w.mu.RLock()
	cb := w.cb
	w.mu.RUnlock()
	if cb.OnPowerResume != nil {
		cb.OnPowerResume()
	}
}

func (w *Window) handleThemeChanged(isDark bool) {
	w.mu.RLock()
	cb := w.cb
	w.mu.RUnlock()
	if cb.OnSystemThemeChanged != nil {
		cb.OnSystemThemeChanged(isDark)
	}
}

func (w *Window) edgeAndDragWatcherLoop(initial domain.WindowBounds) {
	ticker := time.NewTicker(90 * time.Millisecond)
	defer ticker.Stop()

	lastBounds := initial
	dragging := false
	var outsideSince time.Time

	for {
		select {
		case <-w.stopCh:
			return
		case <-ticker.C:
		}

		cur, err := w.GetBounds()
		if err != nil {
			continue
		}

		var mx, my, leftDown C.int
		C.pintodo_win_get_mouse(&mx, &my, &leftDown)
		mouseX, mouseY := int(mx), int(my)
		lbtn := leftDown != 0

		w.mu.RLock()
		selfMoving := time.Now().Before(w.selfMovingUntil)
		autoEdge := w.autoEdgeHide
		docked := w.edgeDocked
		hidden := w.edgeHidden
		collapsed := w.collapsed
		style := w.collapseStyle
		hold := w.edgeHold
		side := w.dockSide
		exp := w.expandedBounds
		cb := w.cb
		w.mu.RUnlock()

		if selfMoving {
			lastBounds = cur
			outsideSince = time.Time{}
			continue
		}

		// Detect end of user drag for edge docking.
		if lbtn && cur != lastBounds && !hidden {
			dragging = true
		} else if dragging && !lbtn {
			dragging = false
			if autoEdge && !collapsed && cur.Width >= minLogicalWidth && cur.Height >= minLogicalHeight {
				if detectedSide, snapped := detectEdgeDock(cur); detectedSide != "" {
					w.mu.Lock()
					w.edgeDocked = true
					w.dockSide = detectedSide
					w.expandedBounds = snapped
					w.mu.Unlock()
					if snapped != cur {
						w.setBoundsManaged(snapped)
					}
					if cb.OnEdgeDockedChanged != nil {
						go cb.OnEdgeDockedChanged(true, detectedSide, snapped)
					}
				} else if docked {
					w.mu.Lock()
					w.edgeDocked = false
					w.expandedBounds = cur
					w.mu.Unlock()
					if cb.OnEdgeDockedChanged != nil {
						go cb.OnEdgeDockedChanged(false, side, cur)
					}
				}
			}
		}
		lastBounds = cur

		eligible := (docked && autoEdge && !collapsed) || (collapsed && style == domain.CollapseStyleCapsule)
		if !eligible || dragging {
			outsideSince = time.Time{}
			continue
		}

		const pad = 12
		inside := mouseX >= cur.X-pad && mouseX <= cur.X+cur.Width+pad &&
			mouseY >= cur.Y-pad && mouseY <= cur.Y+cur.Height+pad

		if hidden {
			if inside {
				_, _ = w.SetEdgePreview(true, exp, side)
			}
			outsideSince = time.Time{}
		} else {
			if inside || hold || lbtn {
				outsideSince = time.Time{}
			} else {
				if outsideSince.IsZero() {
					outsideSince = time.Now()
				} else if time.Since(outsideSince) >= 420*time.Millisecond {
					_, _ = w.SetEdgePreview(false, exp, side)
					outsideSince = time.Time{}
				}
			}
		}
	}
}

// --- Screen geometry helpers (logical points, top-left origin) ---

func getWorkAreaForBounds(b domain.WindowBounds) workArea {
	var wx, wy, ww, wh C.int
	if C.pintodo_win_get_work_area(C.int(b.X), C.int(b.Y), C.int(b.Width), C.int(b.Height), &wx, &wy, &ww, &wh) == 0 {
		return workArea{}
	}
	return workArea{X: int(wx), Y: int(wy), W: int(ww), H: int(wh), ok: true}
}

func detectEdgeDock(b domain.WindowBounds) (string, domain.WindowBounds) {
	wa := getWorkAreaForBounds(b)
	if !wa.ok {
		return "", b
	}
	snapped := b
	distLeft := b.X - wa.X
	distRight := (wa.X + wa.W) - (b.X + b.Width)
	distTop := b.Y - wa.Y

	if distLeft <= edgeSnapThresholdPts {
		snapped.X = wa.X
		return "left", clampBoundsToWorkArea(snapped, false, domain.CollapseStyleBar, "left")
	}
	if distRight <= edgeSnapThresholdPts {
		snapped.X = wa.X + wa.W - b.Width
		return "right", clampBoundsToWorkArea(snapped, false, domain.CollapseStyleBar, "right")
	}
	if distTop <= edgeSnapThresholdPts {
		snapped.Y = wa.Y
		return "top", clampBoundsToWorkArea(snapped, false, domain.CollapseStyleBar, "top")
	}
	return "", b
}

func clampBoundsToWorkArea(b domain.WindowBounds, collapsed bool, style domain.CollapseStyle, dockSide string) domain.WindowBounds {
	wa := getWorkAreaForBounds(b)
	if !wa.ok || wa.W <= 0 || wa.H <= 0 {
		return b
	}
	w, h := b.Width, b.Height
	if collapsed && style == domain.CollapseStyleCapsule {
		if dockSide == "top" {
			w, h = topCapsuleLogicalW, topCapsuleLogicalH
		} else {
			w, h = capsuleLogicalW, capsuleLogicalH
		}
	} else {
		if w < minLogicalWidth {
			w = minLogicalWidth
		}
		if w > wa.W {
			w = wa.W
		}
		if collapsed {
			h = collapsedLogicalH
		} else {
			if h < minLogicalHeight {
				h = minLogicalHeight
			}
			if h > wa.H {
				h = wa.H
			}
		}
	}
	x, y := b.X, b.Y
	if x < wa.X {
		x = wa.X
	}
	if x > wa.X+wa.W-w {
		x = wa.X + wa.W - w
	}
	if y < wa.Y {
		y = wa.Y
	}
	if y > wa.Y+wa.H-h {
		y = wa.Y + wa.H - h
	}
	return domain.WindowBounds{X: x, Y: y, Width: w, Height: h}
}

func computeAnchoredBounds(cur domain.WindowBounds, corner domain.AnchorCorner) domain.WindowBounds {
	wa := getWorkAreaForBounds(cur)
	if !wa.ok {
		return cur
	}
	out := cur
	switch corner {
	case domain.AnchorTopLeft:
		out.X = wa.X + anchorMarginPts
		out.Y = wa.Y + anchorMarginPts
	case domain.AnchorTopRight:
		out.X = wa.X + wa.W - cur.Width - anchorMarginPts
		out.Y = wa.Y + anchorMarginPts
	case domain.AnchorBottomLeft:
		out.X = wa.X + anchorMarginPts
		out.Y = wa.Y + wa.H - cur.Height - anchorMarginPts
	case domain.AnchorBottomRight:
		out.X = wa.X + wa.W - cur.Width - anchorMarginPts
		out.Y = wa.Y + wa.H - cur.Height - anchorMarginPts
	case domain.AnchorCenter:
		out.X = wa.X + (wa.W-cur.Width)/2
		out.Y = wa.Y + (wa.H-cur.Height)/2
	}
	return clampBoundsToWorkArea(out, false, domain.CollapseStyleBar, "")
}

func computeCapsuleBounds(cur domain.WindowBounds, preferredSide string) (domain.WindowBounds, string) {
	wa := getWorkAreaForBounds(cur)
	side := preferredSide
	if side != "left" && side != "right" && side != "top" {
		if wa.ok && cur.X+cur.Width/2 < wa.X+wa.W/2 {
			side = "left"
		} else {
			side = "right"
		}
	}
	if !wa.ok {
		if side == "top" {
			return domain.WindowBounds{X: cur.X, Y: cur.Y, Width: topCapsuleLogicalW, Height: topCapsuleLogicalH}, side
		}
		return domain.WindowBounds{X: cur.X, Y: cur.Y, Width: capsuleLogicalW, Height: capsuleLogicalH}, side
	}
	if side == "top" {
		x := cur.X + (cur.Width-topCapsuleLogicalW)/2
		if x < wa.X+12 {
			x = wa.X + 12
		}
		if x > wa.X+wa.W-topCapsuleLogicalW-12 {
			x = wa.X + wa.W - topCapsuleLogicalW - 12
		}
		return domain.WindowBounds{X: x, Y: wa.Y, Width: topCapsuleLogicalW, Height: topCapsuleLogicalH}, "top"
	}
	x := wa.X + wa.W - capsuleLogicalW
	if side == "left" {
		x = wa.X
	}
	y := cur.Y + (cur.Height-capsuleLogicalH)/4
	if cur.Height <= capsuleLogicalH+20 {
		y = cur.Y
	}
	if y < wa.Y+12 {
		y = wa.Y + 12
	}
	if y > wa.Y+wa.H-capsuleLogicalH-12 {
		y = wa.Y + wa.H - capsuleLogicalH - 12
	}
	return domain.WindowBounds{X: x, Y: y, Width: capsuleLogicalW, Height: capsuleLogicalH}, side
}

func computeEdgePreviewBounds(capsule, expanded domain.WindowBounds, dockSide string) domain.WindowBounds {
	wa := getWorkAreaForBounds(capsule)
	if !wa.ok {
		return expanded
	}
	w, h := expanded.Width, expanded.Height
	if w < minLogicalWidth {
		w = 360
	}
	if h < minLogicalHeight {
		h = 540
	}
	var out domain.WindowBounds
	switch dockSide {
	case "left":
		out = domain.WindowBounds{X: wa.X, Y: expanded.Y, Width: w, Height: h}
	case "top":
		out = domain.WindowBounds{X: expanded.X, Y: wa.Y, Width: w, Height: h}
	default:
		out = domain.WindowBounds{X: wa.X + wa.W - w, Y: expanded.Y, Width: w, Height: h}
	}
	return clampBoundsToWorkArea(out, false, domain.CollapseStyleBar, dockSide)
}
