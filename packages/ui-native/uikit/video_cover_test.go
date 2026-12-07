package uikit

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestVideoCoverPlayReceivesPointerAbovePoster(t *testing.T) {
	opened := false
	view := ui.NewTester(func() {
		ui.Column().Style(style.Width(style.Percent(100)), style.Height(style.Percent(100))).Children(func() {
			(Kit{}).VideoCover(ui.Current(), "Play video", func() bool { return false }, func(*ui.Context) {
				ui.Box().Style(style.Width(style.Percent(100)), style.Height(style.Percent(100)), style.Cursor(style.CursorPointer),
					style.Background(style.Hex("#346bb8")))
			}, func() { opened = true })
		})
	}, 480, 360)
	if err := view.Click("Play video"); err != nil {
		t.Fatal(err)
	}
	if !opened {
		t.Fatal("the poster intercepted the Play button pointer event")
	}
}
