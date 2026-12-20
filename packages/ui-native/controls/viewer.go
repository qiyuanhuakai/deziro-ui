// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package controls

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/viewertoolbar"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// Viewer binds the authored controls to this window. Icon is optional and
// can provide a custom glyph for any caller-defined command.
type Viewer struct {
	look theme.ViewerAppearance
	Icon func(name string) *ui.SVG
}

func NewViewer(look theme.ViewerAppearance, font string) *Viewer {
	if font = strings.TrimSpace(font); font != "" {
		for _, slot := range []*theme.WidgetStyle{&look.Title, &look.Actual} {
			*slot = widgetpaint.WithHost(*slot, font, nil)
		}
	}
	return &Viewer{look: look}
}

func (v *Viewer) Toolbar(c *ui.Context, options ViewerToolbarOptions) ui.Element {
	return drawViewerToolbar(c, options, v.appearance(), v.Icon)
}

func (v *Viewer) Action(symbol *ui.SVG, label string, active, disabled bool) ui.Element {
	return viewertoolbar.Button(label, "", symbol, func() bool { return active }, func() bool { return disabled }, v.appearance())
}

func (v *Viewer) appearance() viewertoolbar.Appearance {
	label := func(widget theme.WidgetStyle) func(ui.Element) ui.Element {
		return func(element ui.Element) ui.Element { return element.Style(widgetpaint.Text(widget)) }
	}
	caption := func(widget theme.WidgetStyle) func(string) string {
		if widget.Uppercase {
			return strings.ToUpper
		}
		return func(s string) string { return s }
	}
	part := func(widget theme.WidgetStyle) viewertoolbar.Part {
		return viewertoolbar.Part{
			Width: widget.Width, Height: widget.Height, Radius: widget.Radius, BorderWidth: widget.BorderWidth,
			Fill: widgetpaint.Color(widget.Fill), Border: widgetpaint.Color(widget.Border),
		}
	}
	return viewertoolbar.Appearance{
		Panel: func(element ui.Element) ui.Element { return widgetpaint.Paint(element, v.look.Panel) },
		Title: label(v.look.Title), Actual: label(v.look.Actual),
		Caption: caption(v.look.Title), ActualCaption: caption(v.look.Actual),
		Button: v.paintViewerButton,
		Track:  part(v.look.Track), Thumb: part(v.look.Thumb),
	}
}

func (v *Viewer) paintViewerButton(button ui.Element, actual bool, active func() bool) {
	button.Style(s.Dynamic(func() s.Attr {
		appearance, hover, pressed := v.look.Button, v.look.ButtonHover, v.look.ButtonPressed
		if actual {
			appearance, hover, pressed = v.look.Actual, v.look.ActualHover, v.look.ActualPressed
		} else if active() {
			appearance, hover, pressed = v.look.Selected, v.look.SelectedHover, v.look.SelectedPressed
		}
		attrs := []s.Attr{widgetpaint.Attrs(appearance), s.MinWidth(appearance.Width), s.Height(appearance.Height),
			s.X(appearance.TranslateX), s.Y(appearance.TranslateY), s.TextColor(widgetpaint.Color(appearance.Text))}
		if hover != nil {
			attrs = append(attrs, s.Hover(widgetpaint.Attrs(*hover)))
		}
		if pressed != nil {
			attrs = append(attrs, s.Pressed(widgetpaint.Attrs(*pressed)))
		}
		return s.Of(attrs...)
	}))
	if duration := time.Duration(v.look.TransitionMs) * time.Millisecond; duration > 0 {
		button.Style(ui.Animate(&ui.Transition{Colors: true, Pose: true, Animation: ui.Animation{Duration: duration}}))
	}
}
