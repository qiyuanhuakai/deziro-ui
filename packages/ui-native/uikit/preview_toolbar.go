package uikit

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
)

type PreviewToolbarOptions struct {
	Title, PinLabel, CloseLabel, OpacityLabel string
	DragLabel                                 string
	Pinned, PinPending                        bool
	Opacity                                   *ui.Signal[float64]
	Image                                     *PreviewImage
	ImageLabels                               ImageZoomLabels
	OnPin, OnClose                            func()
	OnOpacityChange                           func(float64)
}

// ViewerToolbarOptions lets the caller choose the window actions and which
// controls are available. A nil opacity or zoom omits that control.
type ViewerToolbarOptions struct {
	Title, DragLabel, OpacityLabel string
	Movable                        bool
	Actions                        []ViewerToolbarAction
	Opacity                        *ui.Signal[float64]
	Zoom                           *ViewerMagnification
	OnOpacityChange                func(float64)
}

type ViewerToolbarAction struct {
	Label            string
	Icon             string
	Active, Disabled bool
	DisabledWhen     func() bool
	Run              func()
}

type ViewerMagnification struct {
	Labels ImageZoomLabels
	Scale  func() float32
	Fit    func() bool
	Change func(scale float32)
}

var (
	previewGrip  = icon("GripHorizontal")
	previewBlend = icon("Blend")
	previewPlus  = icon("Plus")
	previewMinus = icon("Minus")
	previewFit   = icon("Scan")
)

// PreviewToolbar preserves the compact and pinned preview composition for
// callers of the compatibility kit.
func (k Kit) PreviewToolbar(c *ui.Context, options PreviewToolbarOptions) ui.Element {
	pinLabel, run := options.PinLabel, options.OnPin
	if options.Pinned {
		pinLabel, run = options.CloseLabel, options.OnClose
	}
	view := ViewerToolbarOptions{
		Title: options.Title, DragLabel: options.DragLabel, Movable: options.Pinned,
		OpacityLabel: options.OpacityLabel, Opacity: options.Opacity, OnOpacityChange: options.OnOpacityChange,
		Actions: []ViewerToolbarAction{{Label: pinLabel, Icon: "pin", Active: options.Pinned,
			Disabled: options.PinPending, Run: run}},
	}
	if !options.Pinned {
		view.Actions = append(view.Actions, ViewerToolbarAction{Label: options.CloseLabel, Icon: "close", Run: options.OnClose})
	}
	if options.Image != nil {
		view.Zoom = &ViewerMagnification{
			Labels: options.ImageLabels, Change: options.Image.SetZoom,
			Scale: func() float32 { scale, _ := options.Image.Zoom(); return scale },
			Fit:   func() bool { _, fit := options.Image.Zoom(); return fit },
		}
	}
	return k.ViewerToolbar(c, view)
}

// ViewerToolbar renders caller-supplied actions and controls in the themed
// window toolbar. The optional magnification row stacks in narrow windows.
func (k Kit) ViewerToolbar(c *ui.Context, options ViewerToolbarOptions) ui.Element {
	viewport := c.Size()
	stackZoom := func() bool { return options.Zoom != nil && viewport.Get().Width <= 420 }
	drawRow := func() {
		title := ui.Row().Style(s.MinWidth(20), s.Grow(1), s.Shrink(1), s.Gap(6), s.Align(s.Center), s.AlignSelf(s.Stretch), s.Overflow(s.Clip))
		if options.Movable {
			title.DragWindow().Tooltip(options.DragLabel)
		}
		title.Children(func() {
			style := k.style("previewToolbarTitle")
			ui.Icon(previewGrip).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted)).PassThrough(true)
			text(c, options.Title, style).Style(s.SingleLine(true), s.MinWidth(0), s.Shrink(1)).PassThrough(true)
		})
		if options.Opacity != nil {
			k.previewOpacity(c, options)
		}
		if options.Zoom != nil {
			ui.Show(func() bool { return !stackZoom() }, func() { k.viewerMagnification(c, *options.Zoom) })
		}
		ui.Row().Style(s.Shrink(0), s.Gap(6), s.Align(s.Center)).Children(func() {
			for _, action := range options.Actions {
				if action.Label == "" {
					continue
				}
				symbol := headerIcons[action.Icon]
				if action.Icon == "close" {
					symbol = closeIcon
				}
				button := k.previewButton(c, action.Label, action.Label, symbol, func() bool { return action.Active },
					func() bool { return action.Disabled || action.DisabledWhen != nil && action.DisabledWhen() })
				if action.Run != nil {
					button.OnClick(action.Run)
				}
			}
		})
	}
	toolbar := ui.Column().Style(s.Width(s.Percent(100)), s.MinWidth(0), s.Gap(6)).Role(ui.RoleToolbar).Label(options.Title)
	paint(toolbar, k.style("previewToolbar")).Children(func() {
		ui.Row().Style(s.Width(s.Percent(100)), s.Gap(4), s.Align(s.Center)).Children(drawRow)
		if options.Zoom != nil {
			ui.Show(stackZoom, func() {
				ui.Row().Style(s.Width(s.Percent(100)), s.Justify(s.End)).Children(func() { k.viewerMagnification(c, *options.Zoom) })
			})
		}
	})
	return toolbar
}

// PreviewAction draws a toolbar icon in compact or floating previews.
func (k Kit) PreviewAction(c *ui.Context, name, label string, active, disabled bool) ui.Element {
	return k.previewButton(c, label, "", headerIcons[name], func() bool { return active }, func() bool { return disabled })
}

func (k Kit) previewButton(c *ui.Context, label, value string, symbol *ui.SVG, active, disabled func() bool) ui.Element {
	widget := func() string {
		if symbol == nil {
			return "previewToolbarActual"
		}
		if active() {
			return "previewToolbarActive"
		}
		return "previewToolbarButton"
	}
	button := ui.ButtonBase().Label(label).Tooltip(label).AccessSelected(active).Disabled(disabled).FocusRing(true).
		Style(s.Cursor(func() s.CursorShape { return actionCursor(disabled()) }))
	button.Style(s.Dynamic(func() s.Attr {
		name := widget()
		appearance := k.style(name)
		attrs := []s.Attr{widgetPaint(appearance), s.MinWidth(appearance.Width), s.Height(appearance.Height),
			s.X(appearance.TranslateX), s.Y(appearance.TranslateY), s.TextColor(styleColor(appearance.Text))}
		if _, ok := k.widgets[name+"Hover"]; ok {
			attrs = append(attrs, s.Hover(widgetPaint(k.style(name+"Hover"))))
		}
		if _, ok := k.widgets[name+"Pressed"]; ok {
			attrs = append(attrs, s.Pressed(widgetPaint(k.style(name+"Pressed"))))
		}
		return s.Of(attrs...)
	}))
	if duration := time.Duration(k.palette().TransitionMs) * time.Millisecond; duration > 0 {
		button.Style(ui.Animate(&ui.Transition{Colors: true, Pose: true, Animation: ui.Animation{Duration: duration}}))
	}
	button.Children(func() {
		if symbol != nil {
			ui.Icon(symbol).Style(s.Width(14), s.Height(14)).PassThrough(true)
		} else {
			text(c, value, k.style("previewToolbarActual"))
		}
	})
	return button
}

func (k Kit) previewOpacity(c *ui.Context, options ViewerToolbarOptions) {
	trackStyle, thumbStyle := k.style("previewOpacityTrack"), k.style("previewOpacityThumb")
	ui.Row().Style(s.Grow(1), s.MinWidth(90), s.MaxWidth(220), s.Gap(6), s.Align(s.Center)).Children(func() {
		ui.Icon(previewBlend).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
		slider := ui.SliderBase(options.Opacity, 0, 100, ui.SliderOptions{Step: 1}).
			Style(s.Grow(1), s.MinWidth(40), s.MaxWidth(160), s.Height(18), s.PaddingX(thumbStyle.Width/2)).
			FocusRing(true).Label(options.OpacityLabel).Tooltip(options.OpacityLabel)
		before := options.Opacity.Peek()
		ui.Watch(options.Opacity.Get, func(value, _ float64) {
			slider.Repaint()
			if value != before {
				before = value
				if options.OnOpacityChange != nil {
					options.OnOpacityChange(value)
				}
			}
		})
		slider.Draw(func(p *ui.Painter, r ui.Rect) {
			track := ui.Rect{X: r.X, Y: r.Y + (r.H-trackStyle.Height)/2, W: r.W, H: trackStyle.Height}
			p.Fill(track, styleColor(trackStyle.Fill), trackStyle.Radius)
			p.Border(track, styleColor(trackStyle.Border), trackStyle.BorderWidth, trackStyle.Radius)
			thumb := ui.Rect{X: r.X + max(0, r.W-thumbStyle.Width)*float32(options.Opacity.Peek()/100),
				Y: r.Y + (r.H-thumbStyle.Height)/2, W: thumbStyle.Width, H: thumbStyle.Height}
			p.Fill(thumb, styleColor(thumbStyle.Fill), thumbStyle.Radius)
			p.Border(thumb, styleColor(thumbStyle.Border), thumbStyle.BorderWidth, thumbStyle.Radius)
		})
		ui.Row().Style(s.Width(32), s.Shrink(0), s.Justify(s.End)).Children(func() {
			styledText(ui.Text(func() string { return fmt.Sprintf("%.0f%%", options.Opacity.Get()) }), k.style("previewToolbarTitle"))
		})
	})
}

func (k Kit) viewerMagnification(c *ui.Context, zoom ViewerMagnification) {
	ui.Row().Style(s.Shrink(0), s.Gap(4), s.Align(s.Center)).Children(func() {
		scale := func() float32 {
			if zoom.Scale == nil {
				return 1
			}
			return controls.BoundMagnification(zoom.Scale())
		}
		fitted := func() bool { return zoom.Fit != nil && zoom.Fit() }
		unselected := func() bool { return false }
		disabled := func() bool { return zoom.Change == nil }
		labels := zoom.Labels
		k.previewButton(c, labels.Out, "", previewMinus, unselected, func() bool { return scale() <= .1 || disabled() }).
			OnClick(func() { zoom.Change(controls.BoundMagnification(scale() * .8)) })
		ui.Row().Style(s.Width(35), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			styledText(ui.Text(func() string {
				if fitted() {
					return labels.FitLabel
				}
				return fmt.Sprintf("%.0f%%", float64(scale())*100)
			}), k.style("previewToolbarTitle"))
		})
		k.previewButton(c, labels.In, "", previewPlus, unselected, func() bool { return scale() >= 8 || disabled() }).
			OnClick(func() { zoom.Change(controls.BoundMagnification(scale() * 1.25)) })
		k.previewButton(c, labels.Fit, "", previewFit, fitted, disabled).OnClick(func() { zoom.Change(0) })
		k.previewButton(c, labels.Actual, "100%", nil, unselected, disabled).OnClick(func() { zoom.Change(1) })
	})
}
