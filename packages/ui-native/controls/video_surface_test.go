// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package controls

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// The decoder is intentionally independent of host codecs and audio devices.
type sampleVideo struct{ frame *image.RGBA }

func (d sampleVideo) Next() (ui.VideoFrame, error) {
	return ui.VideoFrame{Image: d.frame, Duration: time.Second}, nil
}
func (sampleVideo) Rewind() error           { return nil }
func (sampleVideo) Duration() time.Duration { return 30 * time.Second }

func TestVideoSurfaceDrivesOnlyItsOwnPlayer(t *testing.T) {
	player, err := ui.NewVideoPlayer(sampleVideo{image.NewRGBA(image.Rect(0, 0, 16, 16))})
	if err != nil {
		t.Fatal(err)
	}
	defer player.Close()
	player.Pause()
	player.SetLoop(false).SetMuted(false).SetVolume(.5)
	view := ui.NewTester(func() {
		c := ui.Current()
		(Kit{}).VideoSurface(c).Player(c, player, VideoLabels{Play: "Start", Pause: "Pause", Mute: "Mute", Unmute: "Unmute", Loop: "Repeat", Progress: "Position", Volume: "Volume"})
	}, 380, 260)
	click := func(label string) {
		t.Helper()
		if err := view.Click(label); err != nil {
			t.Fatal(err)
		}
		view.Frame()
	}
	click("Start")
	if !player.Playing() {
		t.Fatal("play did not start playback")
	}
	click("Pause")
	if player.Playing() {
		t.Fatal("pause did not stop playback")
	}
	click("Repeat")
	click("Mute")
	if !player.Loop() || !player.Muted() {
		t.Fatal("playback toggles did not reach the player")
	}
	if err := view.Focus("Volume"); err != nil {
		t.Fatal(err)
	}
	view.Key(0, ui.KeyRight)
	view.Frame()
	if player.Volume() < .549 || player.Volume() > .551 || player.Muted() {
		t.Fatalf("volume %v muted %v", player.Volume(), player.Muted())
	}
	if _, ok := view.AccessNamed("Mute"); !ok {
		t.Fatal("volume step did not reset the mute command")
	}
	if err := view.Focus("Position"); err != nil {
		t.Fatal(err)
	}
	view.Key(0, ui.KeyRight)
	view.Frame()
	if !view.Focused("Position") || player.Playing() {
		t.Fatal("seek stole slider focus or resumed playback")
	}
}

func TestVideoCoverBusyRejectsActivation(t *testing.T) {
	loading := ui.NewSignal(true)
	calls := 0
	view := ui.NewTester(func() {
		c := ui.Current()
		(Kit{}).VideoSurface(c).Cover(c, "Open", loading.Get, nil, func() { calls++ })
	}, 380, 250)
	if b, ok := view.AccessNamed("Open"); !ok || !b.Disabled {
		t.Fatal("busy video poster did not disable play")
	}
	_ = view.Click("Open")
	if calls != 0 {
		t.Fatal("opened a second player")
	}
	loading.Set(false)
	view.Frame()
	if err := view.Click("Open"); err != nil || calls != 1 {
		t.Fatalf("play calls %d: %v", calls, err)
	}
}
