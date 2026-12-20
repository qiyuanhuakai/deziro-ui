// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// FormCommand describes a host action. An optional SVG decorates its label.
type FormCommand struct {
	Label    string
	Icon     *ui.SVG
	Disabled bool
	Run      func()
}

// Footer arranges independent groups of actions and links around a caption.
func (k *Form) Footer(c *ui.Context, caption string, compact bool, buttons, linksList []FormCommand) {
	actions := func(gap float32) {
		if len(buttons) == 0 {
			return
		}
		ui.Row().Style(s.Gap(gap), s.Wrap(true), s.Justify(s.Center)).Children(func() {
			for _, item := range buttons {
				k.footerButton(c, item)
			}
		})
	}
	links := func() {
		if len(linksList) == 0 {
			return
		}
		ui.Row().Style(s.Gap(10), s.Wrap(true), s.Justify(s.Center)).Children(func() {
			for _, item := range linksList {
				k.footerLink(c, item)
			}
		})
	}
	version := func() {
		if caption != "" {
			formText(c, caption, k.look.Caption)
		}
	}
	if compact {
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Wrap(true), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
			actions(8)
			ui.Row().Style(s.Gap(10), s.Wrap(true), s.Align(s.Center)).Children(func() {
				version()
				links()
			})
		})
		return
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(16), s.Align(s.Center), s.Margin(16, 0, 32)).Children(func() {
		actions(12)
		ui.Column().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
			version()
			links()
		})
	})
}

func (k *Form) footerPaint(button ui.Element, style theme.WidgetStyle, hover, pressed *theme.WidgetStyle) {
	if hover != nil {
		button.Style(widgetpaint.State(s.Hover, *hover))
	}
	if pressed != nil {
		button.Style(widgetpaint.State(s.Pressed, *pressed))
	}
	widgetpaint.Animate(button, style, k.look.TransitionMs)
}

func (k *Form) footerButton(c *ui.Context, item FormCommand) {
	label, symbol, disabled, run := item.Label, item.Icon, item.Disabled, item.Run
	style := k.look.FooterButton
	button := ui.ButtonBase().Label(label).Disabled(disabled).Style(s.Height(style.Height), s.Cursor(formCursor(disabled)))
	k.footerPaint(button, style, k.look.FooterButtonHover, k.look.FooterButtonPressed)
	if ms := k.look.TransitionMs; ms > 0 {
		button.Style(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: time.Duration(ms) * time.Millisecond}, Pose: true}))
	}
	widgetpaint.Paint(button, style).Style(s.X(style.TranslateX), s.Y(style.TranslateY))
	button.Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			if symbol != nil {
				ui.Icon(symbol).Style(s.Width(16), s.Height(16), s.TextColor(widgetpaint.Color(style.Text)))
			}
			formText(c, label, style).Style(s.SingleLine(true))
		})
	})
	if run != nil {
		button.OnClick(run)
	}
}

func (k *Form) footerLink(c *ui.Context, item FormCommand) {
	label, symbol, run := item.Label, item.Icon, item.Run
	style := k.look.FooterLink
	button := ui.ButtonBase().Label(label).Disabled(item.Disabled).Style(s.Height(style.Height), s.Cursor(formCursor(item.Disabled)))
	k.footerPaint(button, style, k.look.FooterLinkHover, k.look.FooterLinkPressed)
	button.Style(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 120 * time.Millisecond}, Opacity: true}))
	widgetpaint.Paint(button, style)
	button.Children(func() {
		ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
			if symbol != nil {
				ui.Icon(symbol).Style(s.Width(12), s.Height(12), s.TextColor(widgetpaint.Color(style.Text)))
			}
			formText(c, label, style).Style(s.Underline(true), s.SingleLine(true))
		})
	})
	if run != nil {
		button.OnClick(run)
	}
}
