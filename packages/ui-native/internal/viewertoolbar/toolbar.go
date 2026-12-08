package viewertoolbar

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/glyphs"
)

type Options struct {
	Title, DragLabel, OpacityLabel string
	Movable                        bool
	Actions                        []Action
	Opacity                        *ui.Signal[float64]
	Zoom                           *Magnification
	OnOpacityChange                func(float64)
}

type Action struct {
	Label            string
	Icon             *ui.SVG
	Active, Disabled bool
	DisabledWhen     func() bool
	Run              func()
}

type ZoomLabels struct {
	In, Out, Actual, Fit, FitLabel string
}

type Magnification struct {
	Labels ZoomLabels
	Scale  func() float32
	Fit    func() bool
	Change func(scale float32)
	Bound  func(scale float32) float32
}

type Part struct {
	Width, Height, Radius, BorderWidth float32
	Fill, Border                       s.Color
}

type Appearance struct {
	Panel, Title, Actual   func(ui.Element) ui.Element
	Caption, ActualCaption func(string) string
	Button                 func(button ui.Element, actual bool, active func() bool)
	Track, Thumb           Part
}

var (
	previewGrip  = glyphs.Load("GripHorizontal")
	previewBlend = glyphs.Load("Blend")
	previewPlus  = glyphs.Load("Plus")
	previewMinus = glyphs.Load("Minus")
	previewFit   = glyphs.Load("Scan")
)

// ViewerToolbar renders caller-supplied actions and controls in the themed
// window toolbar. The optional magnification row stacks in narrow windows.
func Draw(c *ui.Context, options Options, appearance Appearance) ui.Element {
	viewport := c.Size()
	stackZoom := func() bool { return options.Zoom != nil && viewport.Get().Width <= 420 }
	drawRow := func() {
		title := ui.Row().Style(s.MinWidth(20), s.Grow(1), s.Shrink(1), s.Gap(6), s.Align(s.Center), s.AlignSelf(s.Stretch), s.Overflow(s.Clip))
		if options.Movable {
			title.DragWindow().Tooltip(options.DragLabel)
		}
		title.Children(func() {
			ui.Icon(previewGrip).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted)).PassThrough(true)
			appearance.Title(ui.Text(appearance.Caption(options.Title))).Style(s.SingleLine(true), s.MinWidth(0), s.Shrink(1)).PassThrough(true)
		})
		if options.Opacity != nil {
			opacity(options, appearance)
		}
		if options.Zoom != nil {
			ui.Show(func() bool { return !stackZoom() }, func() { magnification(*options.Zoom, appearance) })
		}
		ui.Row().Style(s.Shrink(0), s.Gap(6), s.Align(s.Center)).Children(func() {
			for _, action := range options.Actions {
				if action.Label == "" {
					continue
				}
				button := Button(action.Label, action.Label, action.Icon, func() bool { return action.Active },
					func() bool { return action.Disabled || action.DisabledWhen != nil && action.DisabledWhen() }, appearance)
				if action.Run != nil {
					button.OnClick(action.Run)
				}
			}
		})
	}
	toolbar := ui.Column().Style(s.Width(s.Percent(100)), s.MinWidth(0), s.Gap(6)).Role(ui.RoleToolbar).Label(options.Title)
	appearance.Panel(toolbar).Children(func() {
		ui.Row().Style(s.Width(s.Percent(100)), s.Gap(4), s.Align(s.Center)).Children(drawRow)
		if options.Zoom != nil {
			ui.Show(stackZoom, func() {
				ui.Row().Style(s.Width(s.Percent(100)), s.Justify(s.End)).Children(func() { magnification(*options.Zoom, appearance) })
			})
		}
	})
	return toolbar
}

// Button provides the shared accessibility and content of a viewer action.
func Button(label, value string, symbol *ui.SVG, active, disabled func() bool, appearance Appearance) ui.Element {
	button := ui.ButtonBase().Label(label).Tooltip(label).AccessSelected(active).Disabled(disabled).FocusRing(true).
		Style(s.Cursor(func() s.CursorShape {
			if disabled() {
				return s.CursorDefault
			}
			return s.CursorPointer
		}))
	appearance.Button(button, symbol == nil, active)
	button.Children(func() {
		if symbol != nil {
			ui.Icon(symbol).Style(s.Width(14), s.Height(14)).PassThrough(true)
		} else {
			appearance.Actual(ui.Text(appearance.ActualCaption(value)))
		}
	})
	return button
}

func opacity(options Options, appearance Appearance) {
	trackStyle, thumbStyle := appearance.Track, appearance.Thumb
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
			p.Fill(track, trackStyle.Fill, trackStyle.Radius)
			p.Border(track, trackStyle.Border, trackStyle.BorderWidth, trackStyle.Radius)
			thumb := ui.Rect{X: r.X + max(0, r.W-thumbStyle.Width)*float32(options.Opacity.Peek()/100),
				Y: r.Y + (r.H-thumbStyle.Height)/2, W: thumbStyle.Width, H: thumbStyle.Height}
			p.Fill(thumb, thumbStyle.Fill, thumbStyle.Radius)
			p.Border(thumb, thumbStyle.Border, thumbStyle.BorderWidth, thumbStyle.Radius)
		})
		ui.Row().Style(s.Width(32), s.Shrink(0), s.Justify(s.End)).Children(func() {
			appearance.Title(ui.Text(func() string { return fmt.Sprintf("%.0f%%", options.Opacity.Get()) }))
		})
	})
}

func magnification(zoom Magnification, appearance Appearance) {
	ui.Row().Style(s.Shrink(0), s.Gap(4), s.Align(s.Center)).Children(func() {
		scale := func() float32 {
			if zoom.Scale == nil {
				return 1
			}
			return zoom.Bound(zoom.Scale())
		}
		fitted := func() bool { return zoom.Fit != nil && zoom.Fit() }
		unselected := func() bool { return false }
		disabled := func() bool { return zoom.Change == nil }
		labels := zoom.Labels
		Button(labels.Out, "", previewMinus, unselected, func() bool { return scale() <= .1 || disabled() }, appearance).
			OnClick(func() { zoom.Change(zoom.Bound(scale() * .8)) })
		ui.Row().Style(s.Width(35), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			appearance.Title(ui.Text(func() string {
				if fitted() {
					return labels.FitLabel
				}
				return fmt.Sprintf("%.0f%%", float64(scale())*100)
			}))
		})
		Button(labels.In, "", previewPlus, unselected, func() bool { return scale() >= 8 || disabled() }, appearance).
			OnClick(func() { zoom.Change(zoom.Bound(scale() * 1.25)) })
		Button(labels.Fit, "", previewFit, fitted, disabled, appearance).OnClick(func() { zoom.Change(0) })
		Button(labels.Actual, "100%", nil, unselected, disabled, appearance).OnClick(func() { zoom.Change(1) })
	})
}
