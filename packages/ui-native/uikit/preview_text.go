package uikit

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PreviewText wraps plain clipboard content and allows the preview to scroll.
func PreviewText(_ *ui.Context, value string) ui.Element {
	body := ui.ScrollView().Style(style.Width(style.Percent(100)), style.Grow(1), style.MinHeight(0))
	body.Children(func() {
		ui.Text(value).Style(style.Width(style.Percent(100)), style.LineHeight(1.5))
	})
	return body
}
