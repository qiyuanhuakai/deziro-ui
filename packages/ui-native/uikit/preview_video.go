package uikit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
)

type VideoLabels = controls.VideoLabels

func legacyVideoSurface() controls.VideoSurface {
	return controls.VideoSurface{Radius: 14,
		Surface:   s.Hex("#161d2a"),
		Canvas:    s.Hex("#080b10"),
		Text:      s.Hex("#f2f4fa"),
		Gradient:  s.Hex("#303f58"),
		Plate:     s.Hex("#202c42"),
		Border:    s.Hex("#637698"),
		Highlight: s.Hex("#33547e"),
		Accent:    s.Hex("#8cbdff"),
		Track:     s.Hex("#414f66"),
		Thumb:     s.Hex("#e6efff"),
	}
}
func (k Kit) PinnedVideo(c *ui.Context, player *ui.VideoPlayer, labels VideoLabels) {
	legacyVideoSurface().Player(c, player, labels)
}
func (k Kit) VideoCover(c *ui.Context, label string, loading func() bool, poster func(*ui.Context), onPlay func()) {
	legacyVideoSurface().Cover(c, label, loading, poster, onPlay)
}
