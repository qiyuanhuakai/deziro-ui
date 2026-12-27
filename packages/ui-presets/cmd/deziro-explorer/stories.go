// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

// These functions are the actual examples shown by the code panel. Keep
// each one self-contained and use public imports only.
package main

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/dui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/examples/knob"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

func mixer(k dui.Kit, state string) {
	level := ui.NewSignal(64.)
	muted := ui.NewSignal(state == "disabled")
	k.Card().Style(s.Width(s.Fill), s.Padding(20), s.Gap(14)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(18), s.Align(s.Center)).Children(func() {
			knob.Volume(level, "Volume", nil).Disabled(muted)
			ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
				ui.Text("Studio output").Style(s.FontWeight(s.Semibold), s.FontSize(16))
				ui.Text(func() string {
					if muted.Get() {
						return "Muted"
					}
					return fmt.Sprintf("%.0f%% volume", level.Get())
				}).Style(s.TextColor(s.Palette.TextMuted))
			})
			k.Switch(muted, "Mute").Style(s.Width(102))
		})
		k.Separator(false, "")
		k.Slider(level, controls.SliderOptions{Label: "Output gain", Min: 0, Max: 100, Step: 1}).Style(s.Width(s.Fill)).Disabled(muted)
	})
}

func button(k dui.Kit, state string) {
	count := ui.NewSignal(0)
	ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
		k.Controls().Button(ui.Current(), controls.ButtonOptions{
			Label: "Save changes", Primary: true, Busy: state == "busy",
			Disabled: state == "disabled", Invalid: state == "invalid",
		}).OnClick(func() { count.Update(func(n int) int { return n + 1 }) })
		k.Button("Reset").OnClick(func() { count.Set(0) })
	})
	ui.Text(func() string { return fmt.Sprintf("Saved %d times", count.Get()) }).Style(s.TextColor(s.Palette.TextMuted))
}

func field(k dui.Kit, state string) {
	draft := ui.NewSignal("Harbor")
	note := "Visible to the whole team."
	if state == "readonly" {
		note = "Read only • Managed by your team."
	}
	patterns.LabeledField(k.Controls(), draft, controls.FieldOptions{
		Label: "Project name", Placeholder: "Enter a name",
		Description: note, Disabled: state == "disabled",
		Invalid: state == "invalid", ReadOnly: state == "readonly",
	})
}

func search(k dui.Kit, state string) {
	query := ui.NewSignal("")
	k.SearchField(query, "Search the library").Style(s.Width(s.Fill))
	ui.Text(func() string { return "Query: " + query.Get() }).Style(s.TextColor(s.Palette.TextMuted))
}

func choice(k dui.Kit, state string) {
	city := ui.NewSignal("ams")
	k.Select(city, "Office", []dui.Choice{
		{Value: "ams", Label: "Amsterdam"}, {Value: "bus", Label: "Busan"},
		{Value: "sin", Label: "Singapore", Disabled: true}, {Value: "tpe", Label: "Taipei"},
	}).Style(s.Width(s.Fill)).Disabled(state == "disabled")
}

func longChoice(k dui.Kit, state string) {
	number := ui.NewSignal("7")
	list := make([]dui.Choice, 10000)
	for i := range list {
		list[i] = dui.Choice{Value: fmt.Sprint(i), Label: fmt.Sprintf("Station %04d", i)}
	}
	k.SearchSelect(patterns.SearchSelectOptions{Label: "Station",
		Placeholder: "Search 10,000 stations", NoMatches: "No matches",
		Choices: list, Value: number, Disabled: state == "disabled",
	}).Style(s.Width(s.Fill))
}

func multiple(k dui.Kit, state string) {
	formats := ui.NewSignalFunc([]string{"png", "svg"}, slices.Equal[[]string])
	k.MultiSelect(formats, "Export formats", []dui.Choice{
		{Value: "png", Label: "PNG"}, {Value: "pdf", Label: "PDF"},
		{Value: "svg", Label: "SVG"}, {Value: "webp", Label: "WebP"},
	}).Style(s.Width(s.Fill)).Disabled(state == "disabled")
}

func number(k dui.Kit, state string) {
	size := ui.NewSignal(24.)
	k.NumberInput(size, "Size", 8, 96, 2).Disabled(state == "disabled")
	amount := ui.NewSignal("12.50")
	k.DecimalInput(amount, "Price", "0", "99.99", "0.01").Disabled(state == "disabled")
}

func slider(k dui.Kit, state string) {
	level := ui.NewSignal(65.)
	ui.Text(func() string { return fmt.Sprintf("Exposure   %.0f%%", level.Get()) })
	k.Slider(level, controls.SliderOptions{Label: "Exposure", Min: 0, Max: 100, Step: 1, Disabled: state == "disabled"}).Style(s.Width(s.Fill))
}

func toggle(k dui.Kit, state string) {
	enabled := ui.NewSignal(state != "off")
	k.Switch(enabled, "Sync changes").Disabled(state == "disabled")
	k.Checkbox(enabled, "Keep a local copy").Disabled(state == "disabled")
}

func chip(k dui.Kit, state string) {
	selected := ui.NewSignal(state == "selected")
	visible := ui.NewSignal(true)
	ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
		k.Chip(dui.ChipOptions{Label: "Design", Selected: selected, Disabled: state == "disabled"})
		k.Chip(dui.ChipOptions{Label: "Pinned"})
		ui.Show(visible.Get, func() {
			k.Chip(dui.ChipOptions{Label: "Review", RemoveLabel: "Remove review", OnRemove: func() { visible.Set(false) }})
		}, func() { k.Button("Restore").OnClick(func() { visible.Set(true) }) })
	})
}

func color(k dui.Kit, state string) {
	value := ui.NewSignal(s.RGB(94, 79, 205))
	k.ColorPicker(value, "Ink color")
}

func card(k dui.Kit, state string) {
	selected := ui.NewSignal(state == "selected")
	c := ui.Current()
	tile := ui.ButtonBase().Label("Ocean study").Style(s.Width(s.Fill), s.Padding(20), s.Gap(6))
	k.Controls().PaintCard(c, tile, selected.Get, true).Disabled(state == "disabled").
		OnClick(func() { selected.Update(func(v bool) bool { return !v }) }).Children(func() {
		ui.Text("Ocean study").Style(s.FontWeight(s.Bold), s.FontSize(18))
		ui.Text("12 tracks   /   48 kHz   /   Stereo")
	})
}

func grid(k dui.Kit, state string) {
	name := ui.NewSignal("Shoreline")
	locked := ui.NewSignal(false)
	k.PropertyGrid("Track properties", []dui.Property{
		{Group: "Track", Label: "Name", Editor: func(kit dui.Kit) ui.Element {
			return kit.TextField(name, "Track name").Style(s.Width(s.Fill))
		}},
		{Label: "Locked", Editor: func(kit dui.Kit) ui.Element { return kit.Switch(locked, "Lock track") }},
		{Label: "Format", Value: func() string { return "48 kHz • Stereo" }},
	})
}

func table(k dui.Kit, state string) {
	type track struct{ Name, Key, Time string }
	tracks := []track{{"Tide", "Dm", "03:14"}, {"Lighthouse", "G", "02:28"}, {"North star", "A", "03:48"}, {"Aurora", "C", "04:10"}}
	name := func(x track) string { return x.Name }
	selected := ui.NewSignal("Lighthouse")
	k.DataTable(dui.Table[track, string]{
		Rows: dui.Rows[track, string]{Label: "Tracks", Items: func() []track { return tracks }, Key: name, Name: name, Selected: selected},
		Columns: []dui.Column[track]{
			{Header: ui.TableColumn{Title: "Track", Width: 160, Sortable: true}, Text: name},
			{Header: ui.TableColumn{Title: "Key", Width: 80, Sortable: true}, Text: func(x track) string { return x.Key }},
			{Header: ui.TableColumn{Title: "Time", Width: 90, Sortable: true}, Text: func(x track) string { return x.Time }},
		},
	}).Style(s.Width(s.Fill), s.Height(208))
}

func tree(k dui.Kit, state string) {
	id := func(v string) string { return v }
	selected := ui.NewSignal("Masters")
	items := dui.Rows[string, string]{Label: "Folders", Key: id, Name: id, Selected: selected, Items: func() []string { return []string{"Library", "Archive"} }}
	children := func(v string) []string {
		if v == "Library" {
			return []string{"Drafts", "Masters", "Samples"}
		}
		return nil
	}
	k.TreeView(items, children, ui.NewSet("Library"), nil).Style(s.Width(s.Fill), s.Height(198))
}

func outline(k dui.Kit, state string) {
	type file struct{ Name, Size string }
	name := func(x file) string { return x.Name }
	rows := dui.Rows[file, string]{Label: "Audio", Key: name, Name: name, Selected: ui.NewSignal("Rain.wav"),
		Items: func() []file { return []file{{"Ambience", "45 MB"}, {"Strings", "23 MB"}} },
	}
	children := func(x file) []file {
		if x.Name == "Ambience" {
			return []file{{"Rain.wav", "21 MB"}, {"Waves.wav", "24 MB"}}
		}
		return nil
	}
	k.TreeTable(dui.Table[file, string]{Rows: rows, Columns: []dui.Column[file]{
		{Header: ui.TableColumn{Title: "File", Width: 220, Sortable: true}, Text: name},
		{Header: ui.TableColumn{Title: "Size"}, Text: func(x file) string { return x.Size }},
	}}, children, ui.NewSet("Ambience")).Style(s.Width(s.Fill), s.Height(202))
}

func split(k dui.Kit, state string) {
	width := ui.NewSignal[float32](145)
	k.SplitPane(width, dui.SplitOptions{Label: "Divider", Limits: ui.SplitLimits{FirstMin: 68, SecondMin: 100}},
		func() { ui.Text("Folders").Style(s.Padding(12)) },
		func() {
			ui.Text(func() string { return fmt.Sprintf("Sidebar   %.0f dip", width.Get()) }).Style(s.Padding(12))
		},
	).Style(s.Width(s.Fill), s.Height(152), s.Background(s.Palette.Surface), s.BorderColor(s.Palette.Border), s.BorderWidth(1))
}

func divider(k dui.Kit, state string) {
	k.Separator(false, "Today")
	ui.Row().Style(s.Height(32), s.Align(s.Center), s.Gap(14)).Children(func() {
		ui.Text("Field recordings")
		k.Separator(true, "")
		ui.Text("12 files")
	})
	k.Separator(false, "")
}

func side(k dui.Kit, state string) {
	id := ui.NewSignal("tracks")
	k.Sidebar(id, "Collection", []dui.Destination{
		{ID: "tracks", Label: "Tracks"}, {ID: "album", Label: "Albums"}, {ID: "mixes", Label: "Playlists"},
	}).Style(s.Width(225), s.Height(148))
}

func crumb(k dui.Kit, state string) {
	path := []dui.Destination{{ID: "a", Label: "Studio"}, {ID: "b", Label: "Music"}, {ID: "c", Label: "Mixes"}}
	visited := ui.NewSignal("c")
	k.Breadcrumb("Path", path, visited.Set)
	ui.Text(func() string { return "Location: " + visited.Get() })
}

func commands(k dui.Kit, state string) {
	result := ui.NewSignal("No command run")
	open := ui.NewSignal(state == "open")
	k.PrimaryButton("Run command").OnClick(func() { open.Set(true) })
	ui.Text(result.Get)
	k.CommandPalette(open, "Quick actions", "Find a command", "No matches", []dui.Command{
		{ID: "add", Label: "Add track", Keywords: "new 新建", Shortcut: "Ctrl+N", Run: func() { result.Set("Track added") }},
		{ID: "save", Label: "Save mix", Keywords: "保存", Run: func() { result.Set("Saved") }},
		{ID: "out", Label: "Export audio", Disabled: true},
	})
}

func drawer(k dui.Kit, state string) {
	open := ui.NewSignal(state == "open")
	k.PrimaryButton("Open inspector").OnClick(func() { open.Set(true) })
	k.Drawer(open, "Inspector", "Close", 275, func() {
		k.Switch(ui.NewSignal(true), "Snap to grid")
		k.Separator(false, "Layout")
		k.Checkbox(ui.NewSignal(false), "Lock position")
	})
}

func dialog(k dui.Kit, state string) {
	open := ui.NewSignal(state == "open")
	k.PrimaryButton("Show dialog").OnClick(func() { open.Set(true) })
	k.Dialog(open, "Keep changes?", func() {
		ui.Text("Save the latest mixer settings.")
		ui.Row().Style(s.Gap(8)).Children(func() {
			k.Button("Cancel").OnClick(func() { open.Set(false) })
			k.PrimaryButton("Save").OnClick(func() { open.Set(false) })
		})
	})
}

func menu(k dui.Kit, state string) {
	open := ui.NewSignal(false)
	last := ui.NewSignal("Nothing selected")
	k.Menu(open, "Actions", []dui.Action{
		{ID: "dup", Label: "Duplicate"}, {ID: "send", Label: "Share", Children: []dui.Action{{ID: "team", Label: "Workspace"}, {ID: "copy", Label: "Copy link"}}},
	}, last.Set)
	ui.Text(last.Get)
}

func popover(k dui.Kit, state string) {
	open := ui.NewSignal(state == "open")
	anchor := k.Button("View options").OnClick(func() { open.Update(func(v bool) bool { return !v }) })
	k.Popover(anchor, open, func() {
		k.Checkbox(ui.NewSignal(true), "Show tracks")
		k.Checkbox(ui.NewSignal(false), "Show markers")
	})
}

func tooltip(k dui.Kit, state string) {
	k.Tooltip(k.Button("Synchronize"), "Sync all tracks   ·   Ctrl+S")
}

func alert(k dui.Kit, state string) {
	tone := dui.Success
	if state == "invalid" {
		tone = dui.Danger
	}
	k.Alert("New mix available.", tone, func() { k.Button("Review") })
}

func loading(k dui.Kit, state string) {
	ui.Row().Style(s.Align(s.Center), s.Gap(12)).Children(func() {
		k.Spinner("Rendering")
		ui.Text("Rendering preview…")
	})
	k.Skeleton("Loading tracks", 3)
}

func empty(k dui.Kit, state string) {
	k.EmptyState("No recordings", "Add audio to start your collection.", func() { k.PrimaryButton("Add audio") })
}
