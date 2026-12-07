package uikit

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSettingsChoicesFitAndKeepSelectionInNarrowFields(t *testing.T) {
	active, disabled := ui.NewSignal("preview"), ui.NewSignal(false)
	var changes []string
	options := []SelectOption{
		{Value: "stable", Label: "Stable releases"},
		{Value: "preview", Label: "Preview releases"},
	}
	view := ui.NewTester(func() {
		c := ui.Current()
		ui.Column().Style(style.Width(112)).Children(func() {
			Kit{}.SettingsChoices(c, "Update channel", active.Get, options, true, disabled.Get, func(value string) {
				changes = append(changes, value)
				active.Set(value)
			})
		})
	}, 160, 140)
	left, leftVisible := view.Find(options[0].Label)
	right, rightVisible := view.Find(options[1].Label)
	if !leftVisible || !rightVisible || left.W <= 0 || right.W <= 0 || right.X+right.W > 112 || left.Y != right.Y {
		t.Fatalf("segments must stay side by side within the field: %+v and %+v", left, right)
	}
	for _, label := range []string{options[1].Label, options[0].Label, options[0].Label} {
		if err := view.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	disabled.Set(true)
	view.Frame()
	view.ClickAt(right.Center())
	if !slices.Equal(changes, []string{"stable"}) || active.Peek() != "stable" {
		t.Fatalf("active or disabled segments triggered an extra change: %v", changes)
	}
}

func TestSettingsChoiceCardsWrapAtTheirLabelWidths(t *testing.T) {
	const system = "Follow system appearance"
	view := ui.NewTester(func() {
		c := ui.Current()
		ui.Column().Style(style.Width(168)).Children(func() {
			Kit{}.SettingsChoices(c, "Color mode", func() string { return "light" }, []SelectOption{
				{Value: "system", Label: system}, {Value: "light", Label: "Light"}, {Value: "dark", Label: "Dark"},
			}, false, nil, nil)
		})
	}, 190, 150)
	first, firstVisible := view.Find(system)
	light, lightVisible := view.Find("Light")
	dark, darkVisible := view.Find("Dark")
	if !firstVisible || !lightVisible || !darkVisible ||
		first.X+first.W > 168 || first.W < 166 || light.Y <= first.Y || dark.Y != light.Y {
		t.Fatalf("long option should take a full row before the two short cards: %+v, %+v, %+v", first, light, dark)
	}
}

func TestSettingsHotkeyBindingWrapsLongChords(t *testing.T) {
	kit := Kit{}.WithHotkeyPlatform("windows")
	view := ui.NewTester(func() {
		c := ui.Current()
		ui.Column().Style(style.Width(style.Fill), style.Padding(8)).Children(func() {
			kit.HotkeyRow(c, "Search hotkey", func() {
				kit.HotkeyBinding(c, "Search hotkey", "Ctrl+Alt+Shift+Super+NumpadSubtract", "", false, false)
			})
		})
	}, 230, 180)
	control, visible := view.Find("Search hotkey")
	if !visible || control.X < 0 || control.X+control.W > 230 {
		t.Fatalf("shortcut recorder escaped the narrow settings card: %+v, visible=%t", control, visible)
	}
	first, firstVisible := view.Find("CTRL")
	last, lastVisible := view.Find("NUMPADSUBTRACT")
	if !firstVisible || !lastVisible || last.W < 75 || last.X+last.W > 230 || last.Y <= first.Y {
		t.Fatalf("long shortcut did not wrap its keycaps: first=%+v, last=%+v, visible=%t/%t, texts=%v", first, last, firstVisible, lastVisible, view.Texts())
	}
}

func TestSettingsNumberFieldCommitsAfterFocusLeaves(t *testing.T) {
	value := ui.NewSignal("30")
	var commits []string
	view := ui.NewTester(func() {
		c := ui.Current()
		kit := Kit{}
		ui.Column().Children(func() {
			field := kit.SettingsNumberField(c, value, "Idle timeout", nil, func(current string) { commits = append(commits, current) })
			field.Style(style.Width(112))
			ui.Button("Other setting")
		})
	}, 320, 140)
	if err := view.Click("Idle timeout"); err != nil {
		t.Fatal(err)
	}
	view.Type("60")
	if value.Peek() != "60" || len(commits) != 0 {
		t.Fatalf("expected to replace the existing value without committing, got %q and %v", value.Peek(), commits)
	}
	if err := view.Click("Other setting"); err != nil {
		t.Fatal(err)
	}
	if len(commits) != 1 || commits[0] != "60" {
		t.Fatalf("expected one commit with the edited value, got %v", commits)
	}
}

func TestTooltipUsesOpaqueTextOnTransparentWindows(t *testing.T) {
	for _, mode := range []string{"light", "dark"} {
		t.Run(mode, func(t *testing.T) {
			const help = "Read more about this setting"
			kit := Kit{Mode: mode}
			view := ui.NewTester(func() {
				c := ui.Current()
				kit.Apply(c)
				windowTheme := *c.Theme()
				windowTheme.Background = style.Transparent
				c.SetTheme(&windowTheme)
				ui.Column().Style(style.Padding(50)).Children(func() {
					ui.Button("Details").Tooltip(help)
				})
			}, 360, 240)
			anchor, ok := view.Find("Details")
			if !ok {
				t.Fatal("missing tooltip anchor")
			}
			view.MoveTo(anchor.Center())
			view.Advance(time.Second)
			text, ok := view.Find(help)
			if !ok {
				t.Fatalf("missing tooltip text: %v", view.Texts())
			}
			rendered := view.Image()
			fill := rendered.RGBAAt(int(text.X)-3, int(text.Y+text.H/2))
			for y := int(text.Y); y < int(text.Y+text.H); y++ {
				for x := int(text.X); x < int(text.X+text.W); x++ {
					if pixel := rendered.RGBAAt(x, y); pixel.A == 255 && pixel != fill {
						return
					}
				}
			}
			t.Fatal("the tooltip rendered a solid fill with no visible text")
		})
	}
}
