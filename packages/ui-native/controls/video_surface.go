// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package controls

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var videoIcons = map[string]*ui.SVG{
	"play": Glyph("Play"), "pause": Glyph("Pause"), "repeat": Glyph("Repeat"),
	"volume": Glyph("Volume2"), "muted": Glyph("VolumeX"),
}

// VideoSurface keeps player paint local to a viewer. It never opens files or
// takes ownership of the decoder. The host owns the lifetime of the player.
type VideoSurface struct {
	Surface, Canvas, Text, Gradient                s.Color
	Plate, Border, Highlight, Accent, Track, Thumb s.Color
	Radius                                         float32
}

// VideoSurface resolves playback colors from this scope, including custom themes.
func (k Kit) VideoSurface(c *ui.Context) VideoSurface {
	p := k.Theme(c)
	return VideoSurface{
		Surface: p.Surface, Canvas: s.RGB(0, 0, 0), Text: p.Text, Gradient: p.SurfacePressed,
		Plate: p.Surface, Border: p.Border, Highlight: p.Selection, Accent: p.Accent, Track: p.Border, Thumb: p.Text,
		Radius: p.Radius,
	}
}

type VideoLabels struct {
	Play, Pause, Progress, Mute, Unmute, Volume, Loop string
}

// Player draws a playback viewport and controls within the preview surface.
func (v VideoSurface) Player(_ *ui.Context, player *ui.VideoPlayer, labels VideoLabels) {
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
	ui.Column().Style(s.Width(s.Percent(100)), s.Grow(1), s.MinHeight(0), s.Radius(v.Radius), s.Overflow(s.Clip),
		s.Background(v.Surface)).Children(func() {
		ui.Box().Style(s.Width(s.Percent(100)), s.Grow(1), s.MinHeight(76), s.Background(v.Canvas),
			s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Video(player).Fit(ui.Contain).Style(s.Width(s.Percent(100)), s.Height(s.Percent(100)))
		})
		ui.Column().Style(s.Width(s.Percent(100)), s.Padding(3, 8, 6, 8)).Children(func() {
			v.slider(progress, func() float64 { return player.Duration().Seconds() }, .1, labels.Progress).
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
				v.button(playIcon, playLabel, unselected, unselected, 31).OnClick(func() {
					if !player.Playing() {
						player.Play()
					} else {
						player.Pause()
					}
				})
				ui.Text(func() string { return videoClock(player.Position()) + " / " + videoClock(player.Duration()) }).
					Style(s.FontSize(11), s.TextColor(v.Text), s.Grow(1))
				v.button(func() *ui.SVG {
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
				v.slider(volume, func() float64 { return 1 }, .05, labels.Volume).
					Style(s.Width(s.Percent(23)), s.MinWidth(28), s.MaxWidth(86))
				v.button(func() *ui.SVG { return videoIcons["repeat"] }, func() string { return labels.Loop }, loop.Get, unselected, 31).
					OnClick(toggleLoop)
			})
		})
	})
}

// Cover shows the player before opening the underlying file.
func (v VideoSurface) Cover(c *ui.Context, label string, loading func() bool, poster func(*ui.Context), onPlay func()) {
	ui.Box().Style(s.Width(s.Percent(100)), s.Grow(1), s.MinHeight(96), s.Radius(v.Radius), s.Align(s.Center),
		s.Justify(s.Center), s.Overflow(s.Clip),
		ui.GradientFill(ui.LinearGradient{From: v.Gradient, To: v.Canvas, Angle: 180})).Children(func() {
		if loading == nil {
			loading = func() bool { return false }
		}
		if poster != nil {
			ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Width(s.Percent(100)), s.Height(s.Percent(100))).
				Children(func() { poster(c) })
		}
		v.button(func() *ui.SVG { return videoIcons["play"] }, func() string { return label },
			func() bool { return false }, loading, 50).Style(s.ZIndex(1)).OnClick(onPlay)
	})
}

func (v VideoSurface) button(glyph func() *ui.SVG, label func() string, active, disabled func() bool, size float32) ui.Element {
	button := ui.ButtonBase().Label(label).Tooltip(label).FocusRing(true).AccessSelected(active).Disabled(disabled).
		Style(s.Width(size), s.Height(size), s.Cursor(s.CursorPointer), s.Disabled(s.Cursor(s.CursorDefault)))
	base := s.Transparent
	if size > 32 {
		base = v.Plate
		button.Style(s.Radius(size/2), s.BorderWidth(1), s.BorderColor(v.Border))
	} else {
		button.Style(s.Radius(8))
	}
	highlight := v.Highlight
	button.Style(s.Background(func() s.Color {
		if active() {
			return highlight
		}
		return base
	}), s.Hover(s.Background(highlight)), s.FocusVisible(s.Background(highlight)))
	button.Children(func() {
		ui.Icon(glyph).Style(s.Width(size/2), s.Height(size/2), s.TextColor(func() s.Color {
			if active() || disabled() {
				return v.Accent
			}
			return v.Text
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

func (v VideoSurface) slider(value *ui.Signal[float64], maximum func() float64, step float64, label string) ui.Element {
	limit := func() float64 { return max(step, maximum()) }
	slider := ui.SliderBase(value, 0, limit, ui.SliderOptions{Step: step}).Style(s.Height(19), s.PaddingX(5)).
		Disabled(func() bool { return maximum() <= 0 }).Style(s.Cursor(s.CursorPointer), s.Disabled(s.Cursor(s.CursorDefault))).FocusRing(true).Label(label).Tooltip(label)
	ui.Effect(func() {
		value.Get()
		limit()
		slider.Repaint()
	})
	return slider.Draw(func(p *ui.Painter, r ui.Rect) {
		fraction := ui.Untrack(func() float32 { return min(1, max(0, float32(value.Peek()/limit()))) })
		line := ui.Rect{X: r.X + 5, Y: r.Y + (r.H-3)/2, W: max(0, r.W-10), H: 3}
		p.Fill(line, v.Track, 1.5)
		line.W *= fraction
		p.Fill(line, v.Accent, 1.5)
		knob := ui.Rect{X: r.X + line.W, Y: r.Y + (r.H-10)/2, W: 10, H: 10}
		p.Fill(knob, v.Thumb, 5)
	})
}
