// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package controls

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ImageViewport is a pannable image viewport. Its zero value fits the image
// to the available space and tracks viewport resizes.
type ImageViewport struct {
	zoom, fit     float32
	width, height float32
	pan, grab     ui.Point
	dragging      bool
	revision      *ui.Signal[uint64]
}

func (v *ImageViewport) changes() *ui.Signal[uint64] {
	if v.revision == nil {
		v.revision = ui.NewSignal(uint64(0))
	}
	return v.revision
}

func (v *ImageViewport) changed() {
	revision := v.changes()
	revision.Set(revision.Peek() + 1)
}

func (v *ImageViewport) factor() float32 {
	if v.zoom > 0 {
		return v.zoom
	}
	return v.fit
}

func (v *ImageViewport) zoomAt(factor, x, y float32) {
	before := v.factor()
	if before <= 0 {
		return
	}
	v.zoom = max(0.1, min(8, factor))
	ratio := v.zoom / before
	v.pan.X = (x-v.width/2)*(1-ratio) + v.pan.X*ratio
	v.pan.Y = (y-v.height/2)*(1-ratio) + v.pan.Y*ratio
	v.changed()
}

func pinPan(value, view, size float32) float32 {
	limit := (size - view) / 2
	if limit < 0 {
		limit = (view+size)/2 - min(24, view, size)
	}
	return max(-limit, min(limit, value))
}

// FitZoom is the unrounded scale that fits the image to the current viewport.
func (v *ImageViewport) FitZoom() float32 {
	v.changes().Get()
	return v.fit
}

// Zoom reports the rendered scale and whether it follows the viewport.
func (v *ImageViewport) Zoom() (scale float32, fit bool) {
	v.changes().Get()
	return v.factor(), v.zoom == 0
}

// SetZoom preserves the viewport center. A scale of zero fits the image.
func (v *ImageViewport) SetZoom(scale float32) {
	if scale == 0 {
		v.zoom, v.pan = 0, ui.Point{}
		v.changed()
		return
	}
	if math.IsNaN(float64(scale)) {
		return
	}
	if v.factor() <= 0 {
		v.zoom = max(0.1, min(8, scale))
		v.changed()
		return
	}
	v.zoomAt(scale, v.width/2, v.height/2)
}

// ViewportSize reports the dimensions of the last drawn image viewport.
func (v *ImageViewport) ViewportSize() (width, height float32) { return v.width, v.height }

// ZoomControls renders zoom in, zoom out, fit and actual size controls.
func (v *ImageViewport) ZoomControls(c *ui.Context, a ViewerZoomLabels) {
	ui.Row().Style(style.Width(style.Percent(100)), style.Height(24), style.Gap(4)).Children(func() {
		button := func(text, label string) ui.Element {
			return (Kit{}).Button(c, ButtonOptions{Label: label, visualLabel: func() string { return text }}).Style(style.Height(24), style.Padding(0, 7), style.FontSize(12), style.Radius(6)).Label(label).Tooltip(label)
		}
		factor := func() float32 {
			scale, _ := v.Zoom()
			return max(0.1, min(8, scale))
		}
		button("−", a.Out).Style(style.Width(26)).Disabled(func() bool { return factor() <= .1 }).
			OnClick(func() { v.SetZoom(factor() * .8) })
		ui.Text(func() string {
			scale, fit := v.Zoom()
			if fit {
				return a.FitLabel
			}
			return fmt.Sprintf("%.0f%%", 100*scale)
		}).Style(style.FontSize(12), style.Width(38))
		button("+", a.In).Style(style.Width(26)).Disabled(func() bool { return factor() >= 8 }).
			OnClick(func() { v.SetZoom(factor() * 1.25) })
		button(a.FitLabel, a.Fit).OnClick(func() { v.SetZoom(0) })
		button("100%", a.Actual).OnClick(func() { v.SetZoom(1) })
	})
}

// Draw places the image in a clipped viewport with drag, wheel and pinch support.
func (v *ImageViewport) Draw(_ *ui.Context, bitmap *ui.Bitmap, label string) {
	w, h := bitmap.Size()
	viewport := ui.Box().Style(style.Width(style.Percent(100)), style.Height(style.Percent(100))).Label(label)
	viewport.OnScroll(func(event ui.ScrollEvent) bool {
		if event.DY == 0 {
			return false
		}
		multiplier := float32(1.2)
		if event.DY > 0 {
			multiplier = 1 / multiplier
		}
		v.zoomAt(v.factor()*multiplier, event.X, event.Y)
		return true
	}).OnPinch(func(event ui.Pinch) {
		if event.Scale > 0 {
			v.zoomAt(v.factor()*event.Scale, event.X, event.Y)
		}
	}).OnPointer(func(event ui.PointerEvent) {
		if event.Button != 0 {
			return
		}
		switch event.Kind {
		case ui.PointerPress:
			v.dragging = true
			v.grab = ui.Point{X: event.X - v.pan.X, Y: event.Y - v.pan.Y}
		case ui.PointerMove:
			if v.dragging {
				v.pan = ui.Point{X: event.X - v.grab.X, Y: event.Y - v.grab.Y}
				v.changed()
			}
		case ui.PointerRelease, ui.PointerCancel:
			v.dragging = false
		}
	})
	size := viewport.Size()
	ui.Watch(size.Get, func(bounds, _ ui.Size) {
		v.width, v.height = bounds.Width, bounds.Height
		v.fit = min(1, bounds.Width/float32(w), bounds.Height/float32(h))
		v.changed()
	})
	ui.Watch(v.changes().Get, func(_, _ uint64) {
		v.pan.X = pinPan(v.pan.X, v.width, float32(w)*v.factor())
		v.pan.Y = pinPan(v.pan.Y, v.height, float32(h)*v.factor())
		viewport.Repaint()
	})
	viewport.Draw(func(p *ui.Painter, r ui.Rect) {
		factor := v.zoom
		if factor <= 0 {
			factor = min(1, r.W/float32(w), r.H/float32(h))
		}
		width := max(1, float32(math.Round(float64(float32(w)*factor))))
		height := max(1, float32(math.Round(float64(float32(h)*factor))))
		dst := ui.Rect{
			X: r.X + (r.W-width)/2 + pinPan(v.pan.X, r.W, width),
			Y: r.Y + (r.H-height)/2 + pinPan(v.pan.Y, r.H, height),
			W: width, H: height,
		}
		p.Clip(r, 0, func() { p.ImageRegion(bitmap, ui.Rect{}, dst, ui.ImageOptions{}) })
	})
}

// Magnification binds a toolbar to the viewport without copying the image state.
func (v *ImageViewport) Magnification(labels ViewerZoomLabels) *ViewerMagnification {
	return &ViewerMagnification{Labels: labels, Change: v.SetZoom,
		Scale: func() float32 { scale, _ := v.Zoom(); return scale },
		Fit:   func() bool { _, fit := v.Zoom(); return fit }}
}
