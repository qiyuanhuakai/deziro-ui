package uikit

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var videoIcons = map[string]*ui.SVG{
	"play": icon("Play"), "pause": icon("Pause"), "repeat": icon("Repeat"),
	"volume": icon("Volume2"), "muted": icon("VolumeX"),
}

type VideoLabels struct {
	Play, Pause, Progress, Mute, Unmute, Volume, Loop string
}

// PinnedVideo draws a playback viewport and controls within the preview surface.
func (k Kit) PinnedVideo(_ *ui.Context, player *ui.VideoPlayer, labels VideoLabels) {
	progress, volume := ui.NewSignal(player.Position().Seconds()), ui.NewSignal(player.Volume())
	muted, loop := ui.NewSignal(player.Muted()), ui.NewSignal(player.Loop())
	paintedPosition := progress.Peek()
	ui.Watch(func() float64 { return player.Position().Seconds() }, func(value, _ float64) {
		paintedPosition = value
		progress.Set(value)
	})
	ui.Watch(progress.Get, func(value, _ float64) {
		if value != paintedPosition {
			paintedPosition = value
			player.Seek(time.Duration(value * float64(time.Second)))
		}
	})
	ui.Watch(volume.Get, func(value, _ float64) {
		if value != player.Volume() {
			player.SetVolume(value).SetMuted(false)
			muted.Set(false)
		}
	})
	toggleMute := func() {
		next := !muted.Peek()
		player.SetMuted(next)
		muted.Set(next)
	}
	toggleLoop := func() {
		next := !loop.Peek()
		player.SetLoop(next)
		loop.Set(next)
	}
	ui.Column().Style(s.Width(s.Percent(100)), s.Grow(1), s.MinHeight(0), s.Radius(14), s.Overflow(s.Clip),
		s.Background(s.Hex("#161d2a"))).Children(func() {
		ui.Box().Style(s.Width(s.Percent(100)), s.Grow(1), s.MinHeight(76), s.Background(s.Hex("#080b10")),
			s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Video(player).Fit(ui.Contain).Style(s.Width(s.Percent(100)), s.Height(s.Percent(100)))
		})
		ui.Column().Style(s.Width(s.Percent(100)), s.Padding(3, 8, 6, 8)).Children(func() {
			videoSlider(progress, func() float64 { return player.Duration().Seconds() }, .1, labels.Progress).
				Style(s.Width(s.Percent(100)))
			ui.Row().Style(s.Width(s.Percent(100)), s.Gap(4), s.Align(s.Center)).Children(func() {
				unselected := func() bool { return false }
				playIcon := func() *ui.SVG {
					if player.IsPlaying() {
						return videoIcons["pause"]
					}
					return videoIcons["play"]
				}
				playLabel := func() string {
					if player.IsPlaying() {
						return labels.Pause
					}
					return labels.Play
				}
				videoButton(playIcon, playLabel, unselected, unselected, 31).OnClick(func() {
					if !player.Playing() {
						player.Play()
					} else {
						player.Pause()
					}
				})
				ui.Text(func() string { return videoClock(player.Position()) + " / " + videoClock(player.Duration()) }).
					Style(s.FontSize(11), s.TextColor(s.Hex("#f2f4fa")), s.Grow(1))
				videoButton(func() *ui.SVG {
					if muted.Get() {
						return videoIcons["muted"]
					}
					return videoIcons["volume"]
				}, func() string {
					if muted.Get() {
						return labels.Unmute
					}
					return labels.Mute
				}, muted.Get, unselected, 31).OnClick(toggleMute)
				videoSlider(volume, func() float64 { return 1 }, .05, labels.Volume).
					Style(s.Width(s.Percent(23)), s.MinWidth(28), s.MaxWidth(86))
				videoButton(func() *ui.SVG { return videoIcons["repeat"] }, func() string { return labels.Loop }, loop.Get, unselected, 31).
					OnClick(toggleLoop)
			})
		})
	})
}

// VideoCover shows the player before opening the underlying file.
func (k Kit) VideoCover(c *ui.Context, label string, loading func() bool, poster func(*ui.Context), onPlay func()) {
	ui.Box().Style(s.Width(s.Percent(100)), s.Grow(1), s.MinHeight(96), s.Radius(14), s.Align(s.Center),
		s.Justify(s.Center), s.Overflow(s.Clip),
		ui.GradientFill(ui.LinearGradient{From: s.Hex("#303f58"), To: s.Hex("#080b10"), Angle: 180})).Children(func() {
		if poster != nil {
			ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Width(s.Percent(100)), s.Height(s.Percent(100))).
				Children(func() { poster(c) })
		}
		videoButton(func() *ui.SVG { return videoIcons["play"] }, func() string { return label },
			func() bool { return false }, loading, 50).Style(s.ZIndex(1)).OnClick(onPlay)
	})
}

func videoButton(glyph func() *ui.SVG, label func() string, active, disabled func() bool, size float32) ui.Element {
	button := ui.ButtonBase().Label(label).Tooltip(label).FocusRing(true).AccessSelected(active).Disabled(disabled).
		Style(s.Width(size), s.Height(size), s.Cursor(func() s.CursorShape { return actionCursor(disabled()) }))
	base := s.Transparent
	if size > 32 {
		base = s.Hex("#202c42")
		button.Style(s.Radius(size/2), s.BorderWidth(1), s.BorderColor(s.Hex("#637698")))
	} else {
		button.Style(s.Radius(8))
	}
	highlight := s.Hex("#33547e")
	button.Style(s.Background(func() s.Color {
		if active() {
			return highlight
		}
		return base
	}), s.Hover(s.Background(highlight)), s.FocusVisible(s.Background(highlight)))
	button.Children(func() {
		ui.Icon(glyph).Style(s.Width(size/2), s.Height(size/2), s.TextColor(func() s.Color {
			if active() || disabled() {
				return s.Hex("#8cbdff")
			}
			return s.Hex("#f2f4fa")
		})).PassThrough(true)
	})
	return button
}

func videoClock(value time.Duration) string {
	seconds := int64(value.Seconds())
	if seconds >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", seconds/3600, seconds/60%60, seconds%60)
	}
	return fmt.Sprintf("%02d:%02d", seconds/60, seconds%60)
}

func videoSlider(value *ui.Signal[float64], maximum func() float64, step float64, label string) ui.Element {
	limit := func() float64 { return max(step, maximum()) }
	slider := ui.SliderBase(value, 0, limit, ui.SliderOptions{Step: step}).Style(s.Height(19), s.PaddingX(5)).
		Disabled(func() bool { return maximum() <= 0 }).FocusRing(true).Label(label).Tooltip(label)
	ui.Effect(func() {
		value.Get()
		limit()
		slider.Repaint()
	})
	return slider.Draw(func(p *ui.Painter, r ui.Rect) {
		fraction := ui.Untrack(func() float32 { return min(1, max(0, float32(value.Peek()/limit()))) })
		line := ui.Rect{X: r.X + 5, Y: r.Y + (r.H-3)/2, W: max(0, r.W-10), H: 3}
		p.Fill(line, s.Hex("#414f66"), 1.5)
		line.W *= fraction
		p.Fill(line, s.Hex("#8cbdff"), 1.5)
		knob := ui.Rect{X: r.X + line.W, Y: r.Y + (r.H-10)/2, W: 10, H: 10}
		p.Fill(knob, s.Hex("#e6efff"), 5)
	})
}
