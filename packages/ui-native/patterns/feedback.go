// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// Feedback draws progress and transient messages in the caller’s window.
type Feedback struct{ look theme.FeedbackAppearance }

func NewFeedback(look theme.FeedbackAppearance, font string, opacity func() int) *Feedback {
	if font != "" || opacity != nil {
		for _, part := range []*theme.WidgetStyle{
			&look.Progress,
			&look.ProgressMessage,
			&look.ProgressLabel,
			&look.ProgressTrack,
			&look.ProgressFill,
			&look.ProgressError,
			&look.ProgressClose,
			&look.ProgressDone,
			&look.ProgressStatus,
			&look.Toast,
		} {
			*part = widgetpaint.WithHost(*part, font, opacity)
		}
	}
	return &Feedback{look: look}
}

func captionButton(c *ui.Context, label string, look theme.WidgetStyle, transition int) ui.Element {
	button := ui.ButtonBase().Label(label).Style(s.Cursor(s.CursorPointer), s.Height(look.Height))
	widgetpaint.Paint(button, widgetpaint.Interactive(c, button, look, false, transition))
	button.Children(func() { formText(c, label, look) })
	return button
}

// ProgressToast shows a fraction, a completion mark for done, or a dismiss action for error.
func (k *Feedback) ProgressToast(c *ui.Context, message string, progress float64, status, dismissLabel string, dismiss func()) {
	style := k.look.Progress
	switch status {
	case "error":
		style = k.look.ProgressError
		progress = 0
	case "done":
		style = k.look.ProgressDone
		progress = 1
	}
	progress = min(1, max(0, progress))
	ui.Overlay(func() {
		card := widgetpaint.Paint(ui.Column().Style(s.Position(s.Absolute), s.Top(60), s.Right(16), s.Width(style.Width), s.Height(style.Height), s.Gap(6)), style)
		card.Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				formText(c, message, k.look.ProgressMessage).Style(s.Grow(1))
				switch status {
				case "error":
					captionButton(c, "×", k.look.ProgressClose, k.look.TransitionMs).Label(dismissLabel).OnClick(dismiss)
				case "done":
					formText(c, "✓", k.look.ProgressStatus)
				default:
					formText(c, fmt.Sprintf("%.0f%%", progress*100), k.look.ProgressLabel)
				}
			})
			track := k.look.ProgressTrack
			ui.Box().Style(s.Height(track.Height), s.Background(widgetpaint.Color(track.Fill)), s.Radius(track.Radius)).Draw(func(p *ui.Painter, r ui.Rect) {
				if progress > 0 {
					r.W *= float32(progress)
					p.Fill(r, widgetpaint.Color(k.look.ProgressFill.Fill), track.Radius)
				}
			})
		})
	})
}

func (k *Feedback) Toast(c *ui.Context, message string) {
	style := k.look.Toast
	size := c.Size()
	ui.Overlay(func() {
		widgetpaint.Paint(ui.Row().Style(s.Position(s.Absolute), s.Top(60), s.Left(func() float32 { return (size.Get().Width - style.Width) / 2 }),
			s.Width(style.Width), s.Height(style.Height), s.Align(s.Center), s.Justify(s.Center)), style).
			Children(func() { formText(c, message, style) })
	})
}
