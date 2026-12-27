// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/modescope"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// Toggle preserves checkbox accessibility while drawing a switch.
func (k *Form) Toggle(c *ui.Context, on *ui.Signal[bool], label string) ui.Element {
	current := modescope.Follow(c, k)
	rowStyle := k.look.Row
	switchStyle := k.look.Switch
	row := ui.CheckboxBase(on).Label(label).FocusRing(true).
		Style(s.Width(s.Fill), s.MinHeight(rowStyle.Height), s.Gap(10), s.Align(s.Center), s.Cursor(s.CursorPointer))
	widgetpaint.PaintFunc(row, func() theme.WidgetStyle { return current().look.Row })
	row.Children(func() {
		k.Label(c, label).Style(s.Grow(1), s.Wrap(true), s.Dynamic(func() s.Attr { return widgetpaint.Text(current().look.Label) })).PassThrough(true)
		track := ui.Box().Style(s.Width(switchStyle.Width), s.Height(switchStyle.Height), s.NoShrink(true)).PassThrough(true)
		k.SwitchFace(track, on.Get)
	})
	return row
}

// ToggleField keeps the help action independent from the checkbox.
func (k *Form) ToggleField(c *ui.Context, field FormRowOptions, on *ui.Signal[bool], label, helpLabel, description string, disabled func() bool) ui.Element {
	switchStyle := k.look.Switch
	var control ui.Element
	locked := func() bool { return disabled != nil && disabled() }
	k.Row(c, field).Children(func() {
		k.InlineLabel(c, label, helpLabel, description)
		ui.Box().Style(s.Width(switchStyle.Width), s.Height(switchStyle.Height), s.MarginStart(12), s.NoShrink(true)).Children(func() {
			control = ui.CheckboxBase(on).Label(label).Disabled(locked).FocusRing(true).DimDisabled(false).
				Style(s.Width(s.Fill), s.Height(s.Fill), s.Cursor(s.CursorPointer), s.Disabled(s.Cursor(s.CursorDefault)))
			control.Children(func() {
				face := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Left(0)).PassThrough(true)
				k.SwitchFace(face, on.Get)
				face.Style(s.When(locked, s.Opacity(k.look.SwitchDisabled.Opacity)))
			})
		})
	})
	return control
}

// SwitchFace paints a visual indicator for an existing accessible toggle.
func (k *Form) SwitchFace(track ui.Element, on func() bool) {
	current := modescope.Follow(ui.Current(), k)
	skin := func(off, checked theme.WidgetStyle) theme.WidgetStyle {
		if on() {
			return checked
		}
		return off
	}
	track.Style(s.Dynamic(func() s.Attr { look := &current().look; return widgetpaint.Attrs(skin(look.Track, look.TrackOn)) }))
	widgetpaint.Animate(track, theme.WidgetStyle{}, k.look.TransitionMs)
	track.Children(func() {
		thumb := ui.Box().PassThrough(true).Style(s.Position(s.Absolute), s.Left(0), s.Dynamic(func() s.Attr {
			look := &current().look
			style := skin(look.Thumb, look.ThumbOn)
			return s.Of(s.Top(style.Top), s.X(style.Left), s.Width(style.Width), s.Height(style.Height), widgetpaint.Attrs(style))
		}))
		if duration := time.Duration(k.look.TransitionMs) * time.Millisecond; duration > 0 {
			thumb.Style(ui.Animate(&ui.Transition{Pose: true, Colors: true, Animation: ui.Animation{Duration: duration}}))
		}
		for _, right := range []bool{false, true} {
			faceStyle := func() theme.WidgetStyle {
				look := &current().look
				if right {
					return skin(look.Right, look.RightOn)
				}
				return skin(look.Left, look.LeftOn)
			}
			element := ui.Box().PassThrough(true).Style(s.Position(s.Absolute), s.Align(s.Center), s.Justify(s.Center),
				s.Dynamic(func() s.Attr {
					face := faceStyle()
					return s.Of(s.Left(face.Left), s.Top(face.Top), s.Width(face.Width), s.Height(face.Height), widgetpaint.Attrs(face))
				})).Hidden(func() bool { face := faceStyle(); return face.Width <= 0 || face.Height <= 0 })
			widgetpaint.Animate(element, theme.WidgetStyle{}, k.look.TransitionMs)
			element.Children(func() {
				ui.Text(func() string { return faceStyle().Caption }).PassThrough(true).
					Style(s.Dynamic(func() s.Attr { return widgetpaint.Text(faceStyle()) }))
			})
		}
	})
}
