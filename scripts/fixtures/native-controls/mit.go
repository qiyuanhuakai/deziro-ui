package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func main() {
	kit := controls.NewKit(theme.Select("light"), false)
	name, saved := "Orchard", ""
	path, archived := "/projects/orchard", "Original"
	view := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Gap(8).Children(func() {
			message := ""
			if len(name) < 2 {
				message = "Use at least two characters."
			}
			patterns.LabeledField(c.Key("name"), kit, &name, controls.FieldOptions{
				Label: "Project name", Description: "Shown in the project list.", Error: message,
			})
			kit.Field(c.Key("path"), &path, controls.FieldOptions{Label: "Project location", ReadOnly: true})
			kit.Field(c.Key("archived"), &archived, controls.FieldOptions{Label: "Archived project name", Disabled: true})
			if kit.Button(c, controls.ButtonOptions{Label: "Save project", Primary: true}).Clicked() {
				saved = name
			}
		})
	}, 320, 245)
	fieldInfo := func() ui.AccessInfo {
		info, ok := view.AccessByRole(ui.RoleTextField, "Project name")
		if !ok {
			panic("no project name field in the Native accessibility tree")
		}
		return info
	}
	if info := fieldInfo(); info.Invalid || !slices.Equal(info.DescribedBy, []string{"Shown in the project list."}) {
		panic(fmt.Sprintf("Native field does not describe its hint: %+v", info))
	}
	if info, ok := view.AccessByRole(ui.RoleTextField, "Project location"); !ok || !info.ReadOnly || !info.Focusable {
		panic(fmt.Sprintf("Native read-only field is not selectable: %+v", info))
	}
	if info, ok := view.AccessByRole(ui.RoleTextField, "Archived project name"); !ok || !info.Disabled {
		panic(fmt.Sprintf("Native disabled field is not reported: %+v", info))
	}
	if err := view.Click("Project location"); err != nil {
		panic(err)
	}
	view.Type("changed")
	if path != "/projects/orchard" {
		panic("read-only path was edited")
	}
	if err := view.Click("Project name"); err != nil {
		panic(err)
	}
	view.Key(ui.Cmd, ui.KeyA)
	view.Type("a")
	if info := fieldInfo(); !info.Invalid || !slices.Equal(info.ErrorMessage, []string{"Use at least two characters."}) {
		panic(fmt.Sprintf("Native field error is not associated: %+v", info))
	}
	view.Key(ui.Cmd, ui.KeyA)
	view.Type("Orchard map")
	if info := fieldInfo(); info.Invalid || len(info.ErrorMessage) != 0 {
		panic(fmt.Sprintf("Native field retained a corrected error: %+v", info))
	}
	if err := view.Click("Save project"); err != nil {
		panic(err)
	}
	if saved != "Orchard map" {
		panic("independent project form did not submit its edited value")
	}
	verifyScopes()
	verifySlider()
	verifyModalBusy()
	verifyCustomConfirmation()
	verifyInlineConfirmation()
	verifyProjectPreferences()
	verifySelectionControls()
	verifySections()
	verifyControlledDisclosure()
	verifyVirtualList()
	verifyRadialMenu()
	verifySearchablePicker()
	verifyAnchoredPicker()
	verifyStatusActions()
	verifyItemCard()
	verifyRecipe()
}

func verifyItemCard() {
	kit := controls.NewKit(theme.Select("light"), false)
	favorite, activated := false, 0
	var bodyWidth float32
	view := ui.NewTester(func(c *ui.Context) {
		patterns.ItemCard(c, patterns.ItemCardOptions{
			Label: "Budget file", Description: "Finance", Width: 200, Compact: true, Selected: favorite,
			LeadingWidth: 28, Leading: func() { ui.Box(c).Width(24).Height(18) },
			Header: func() { ui.Text(c, "Budget.xlsx") },
			Body: func(width float32) {
				bodyWidth = width
				ui.Text(c, "Fiscal year estimates").PassThrough()
			},
			Footer: func() {
				if kit.Button(c, controls.ButtonOptions{Label: "Favorite file"}).Clicked() {
					favorite = !favorite
				}
			},
			OnActivate: func() { activated++ },
		})
	}, 200, 130)
	info, ok := view.AccessByRole(ui.RoleGroup, "Budget file")
	if !ok || bodyWidth != 154 {
		panic(fmt.Sprintf("Native file card did not expose its label and measure its body: %+v, width %.1f", info, bodyWidth))
	}
	if err := view.Click("Favorite file"); err != nil {
		panic(err)
	}
	if !favorite || activated != 0 {
		panic("Native file card did not preserve its independent child action")
	}
	fmt.Println("Verified the independent Native file card, body measurement and child action")
}

func verifyStatusActions() {
	kit := controls.NewKit(theme.Select("light"), false)
	ready := false
	view := ui.NewTester(func(c *ui.Context) {
		label := "The file index is out of date"
		if ready {
			label = "Index is ready"
		}
		patterns.StatusActions(c, label, ready, func() {
			if kit.Button(c, controls.ButtonOptions{Label: "Refresh index", Disabled: ready}).Clicked() {
				ready = true
			}
		})
	}, 240, 120)
	if _, ok := view.AccessByRole(ui.RoleStatus, "The file index is out of date"); !ok {
		panic("file index status is missing from the Native accessibility tree")
	}
	if err := view.Click("Refresh index"); err != nil {
		panic(err)
	}
	view.Frame()
	if _, ok := view.AccessByRole(ui.RoleStatus, "Index is ready"); !ok {
		panic("file index status did not update after the action")
	}
	if action, ok := view.AccessByRole(ui.RoleButton, "Refresh index"); !ok || !action.Disabled {
		panic("completed file index action stayed enabled")
	}
	fmt.Println("Verified the Native file index status and action")
}

func verifyRadialMenu() {
	for _, placement := range []struct {
		dock                 patterns.RadialDock
		width, height        int
		center, tool, action ui.Point
	}{
		{patterns.RadialFull, 320, 320, ui.Point{X: 160, Y: 160}, ui.Point{X: 160, Y: 87}, ui.Point{X: 160, Y: 28}},
		{patterns.RadialLeft, 180, 320, ui.Point{X: 3, Y: 160}, ui.Point{X: 28, Y: 92}, ui.Point{X: 50, Y: 38}},
		{patterns.RadialRight, 180, 320, ui.Point{X: 177, Y: 160}, ui.Point{X: 152, Y: 92}, ui.Point{X: 130, Y: 38}},
		{patterns.RadialTop, 320, 180, ui.Point{X: 160, Y: 3}, ui.Point{X: 92, Y: 28}, ui.Point{X: 38, Y: 50}},
	} {
		toolSelected, highlighted, actions := false, false, 0
		view := ui.NewTester(func(c *ui.Context) {
			patterns.RadialMenu(c, patterns.RadialMenuOptions{
				Dock: placement.dock, Label: "File actions", Fill: ui.Hex("#fffdf8"),
				Inner: patterns.RadialBand{Slots: 4, Items: []patterns.RadialItem{{
					Key: "tool", Label: "Inspect file", Active: toolSelected, Select: func() { toolSelected = true },
				}}},
				Outer: patterns.RadialBand{Slots: 4, Items: []patterns.RadialItem{{
					Key: "mark", Label: "Mark file", Detail: "Orchard map",
					Hover: func() { highlighted = true }, Select: func() { actions++ },
				}}},
			})
		}, placement.width, placement.height)
		view.Move(placement.center.X, placement.center.Y)
		view.ClickAt(placement.center.X, placement.center.Y)
		if actions != 0 || toolSelected {
			panic("the empty ring center accepted an action")
		}
		view.ClickAt(placement.tool.X, placement.tool.Y)
		view.Move(placement.action.X, placement.action.Y)
		view.ClickAtWith(ui.Shift, placement.action.X, placement.action.Y)
		if actions != 0 {
			panic("a modified click accepted a radial action")
		}
		view.ClickAt(placement.action.X, placement.action.Y)
		control, found := view.AccessByRole(ui.RoleButton, "Inspect file")
		if !toolSelected || !highlighted || actions != 1 || !found || !control.Checked {
			panic(fmt.Sprintf("radial actions or selected state failed for %q: %+v", placement.dock, control))
		}
	}
	fmt.Println("Verified clipped file actions in four Native radial placements")
}

func verifySearchablePicker() {
	all := []patterns.PickerItem{
		{Label: "Orchard map", Detail: "Drawing"},
		{Label: "Orchard budget", Detail: "Spreadsheet"},
		{Label: "Archive", Detail: "Folder"},
	}
	var query, previous string
	var opened []string
	selected := 0
	state := &ui.ListState{}
	style := patterns.PickerStyle{Radius: 6, Selection: ui.Hex("#cbdcf3")}
	view := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Children(func() {
			field := patterns.PickerQuery(c.Key("filter"), &query, "Filter files", style).AutoFocus()
			items := slices.DeleteFunc(slices.Clone(all), func(item patterns.PickerItem) bool {
				return !strings.Contains(strings.ToLower(item.Label), strings.ToLower(query))
			})
			if query != previous {
				selected, previous = 0, query
			}
			activate := func(i int) {
				if i >= 0 && i < len(items) {
					opened = append(opened, items[i].Label)
				}
			}
			field.OnTextKey(func(key ui.TextKey) bool {
				switch key.Key {
				case ui.KeyDown:
					if len(items) > 0 {
						selected = min(selected+1, len(items)-1)
					}
				case ui.KeyEnter:
					activate(selected)
				default:
					return false
				}
				return true
			})
			patterns.PickerResults(c.Key("results"), state, patterns.PickerResultsOptions{
				Style: style, Count: len(items), Selected: &selected, Label: "Matching files",
				Item:       func(i int) (patterns.PickerItem, bool) { return items[i], true },
				Key:        func(i int) any { return items[i].Label },
				OnActivate: activate,
				Empty:      func() { ui.Text(c, "No matching files") },
			})
		})
	}, 320, 192)
	view.Type("orchard")
	if _, found := view.Find("Archive"); found {
		panic("a nonmatching file stayed visible")
	}
	view.Key(0, ui.KeyDown)
	view.Key(0, ui.KeyEnter)
	if !view.Focused("Filter files") || !slices.Equal(opened, []string{"Orchard budget"}) {
		panic(fmt.Sprintf("keyboard activation left the query field or selected the wrong file: %v", opened))
	}
	marker, found := view.AccessByRole(ui.RoleButton, "Orchard budget")
	if !found || marker.Description != "Spreadsheet" {
		panic(fmt.Sprintf("picker result lost its accessible description: %+v", marker))
	}
	if err := view.Click("Orchard map"); err != nil {
		panic(err)
	}
	if !slices.Equal(opened, []string{"Orchard budget", "Orchard map"}) {
		panic(fmt.Sprintf("picker click did not activate exactly one file: %v", opened))
	}
	if err := view.Click("Filter files"); err != nil {
		panic(err)
	}
	view.Key(ui.Cmd, ui.KeyA)
	view.Type("missing")
	view.Key(0, ui.KeyEnter)
	if _, found := view.Find("No matching files"); !found || len(opened) != 2 {
		panic("an empty results viewport accepted an action or hid the caller's message")
	}
	fmt.Println("Verified searchable Native file picker with independent input and result actions")
}

func verifyAnchoredPicker() {
	var choices []patterns.PickerChoice
	for index := 1; index <= 1200; index++ {
		choices = append(choices, patterns.PickerChoice{
			ID: strconv.Itoa(index), PickerItem: patterns.PickerItem{Label: fmt.Sprintf("Blueprint %04d", index)},
		})
	}
	var selected string
	drawn := 0
	view := ui.NewTester(func(c *ui.Context) {
		trigger := ui.Button(c, "Choose drawing")
		patterns.AnchoredPicker(c, trigger, patterns.AnchoredPickerOptions{
			Label: "Drawings", Choices: choices, Selected: selected,
			Matches:  func(item patterns.PickerChoice, query string) bool { return strings.Contains(item.Label, query) },
			OnChoose: func(id string) { selected = id },
		}, patterns.AnchoredPickerAppearance{
			RowHeight: 30, MaxHeight: 120,
			Query: func(value *string, _ func()) ui.Element {
				return patterns.PickerQuery(c, value, "Search drawings", patterns.PickerStyle{Radius: 6})
			},
			Option: func(item patterns.PickerChoice, _, _ bool) ui.Element {
				drawn++
				return ui.ButtonBase(c).Height(30).Label(item.Label).Children(func() { ui.Text(c, item.Label) })
			},
		})
	}, 360, 360)
	if err := view.Click("Choose drawing"); err != nil {
		panic(err)
	}
	drawn = 0
	view.Frame()
	if drawn == 0 || drawn > 32 {
		panic(fmt.Sprintf("Native picker built %d rows from %d items", drawn, len(choices)))
	}
	if info, ok := view.AccessByRole(ui.RoleTextField, "Search drawings"); !ok || !info.Focused {
		panic("opening Native picker did not focus its query")
	}
	view.Key(0, ui.KeyUp)
	view.Key(0, ui.KeyEnter)
	if selected != "1200" {
		panic(fmt.Sprintf("Native picker selected %q instead of the last drawing", selected))
	}
	if err := view.Click("Choose drawing"); err != nil {
		panic(err)
	}
	view.Type("0010")
	view.Key(0, ui.KeyEnter)
	if selected != "10" {
		panic(fmt.Sprintf("Native picker selected %q after filtering, wanted 10", selected))
	}
	if err := view.Click("Choose drawing"); err != nil {
		panic(err)
	}
	view.Key(0, ui.KeyEscape)
	if !view.Focused("Choose drawing") {
		panic("Escape did not return focus to the Native picker trigger")
	}
	fmt.Println("Verified Native anchored picker query focus, virtualization and keyboard selection")
}

func verifySlider() {
	level, locked := 25.0, 40.0
	kit := controls.NewKit(theme.Select("light"), false)
	view := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Direction(ui.RightToLeft).Children(func() {
			slider := kit.Slider(c.Key("level"), &level, controls.SliderOptions{
				Label: "Signal level", Min: 0, Max: 100, Step: 5,
			}).FillWidth()
			slider.Changed()
			slider.Value(fmt.Sprintf("%.0f%%", level))
			kit.Slider(c.Key("locked"), &locked, controls.SliderOptions{
				Label: "Locked level", Min: 0, Max: 100, Step: 5, Disabled: true,
			}).FillWidth()
		})
	}, 320, 80)
	view.Key(0, ui.KeyTab)
	if !view.Focused("Signal level") {
		panic("the Native slider is not keyboard focusable")
	}
	view.Key(0, ui.KeyLeft)
	info, ok := view.AccessByRole(ui.RoleSlider, "Signal level")
	if !ok || level != 30 || info.Now != 30 || info.Min != 0 || info.Max != 100 || info.Step != 5 || info.Value != "30%" {
		panic(fmt.Sprintf("the Native slider did not report its RTL step and value: %+v", info))
	}
	view.Key(0, ui.KeyEnd)
	if level != 100 {
		panic("the Native slider did not reach its maximum")
	}
	view.Key(0, ui.KeyHome)
	if level != 0 {
		panic("the Native slider did not reach its minimum")
	}
	if info, ok := view.AccessByRole(ui.RoleSlider, "Locked level"); !ok || !info.Disabled {
		panic(fmt.Sprintf("the disabled Native slider does not expose its state: %+v", info))
	}
}

func verifyVirtualList() {
	kit := controls.NewKit(theme.Select("light"), false)
	state := &patterns.VirtualListState{}
	selected, builds, keys, requests := -1, 0, 0, 0
	state.List.Selected = &selected
	var ids []int
	height := float32(28)
	mixedHeights := false
	var layoutKey uint64
	page := patterns.VirtualListPage{OnRequest: func() { requests++ }}
	var view *ui.Tester
	for _, count := range []int{2_000, 100_000} {
		start := time.Now()
		ids = make([]int, count)
		for i := range ids {
			ids[i] = i + 1
		}
		indexTime := time.Since(start)
		if view == nil {
			view = ui.NewTester(func(c *ui.Context) {
				page.DrawStatus = func(phase patterns.PagePhase, retry func()) {
					if phase == patterns.PageFailed && kit.Button(c, controls.ButtonOptions{Label: "Retry files"}).Clicked() {
						retry()
					}
				}
				ui.Column(c).Fill().Children(func() {
					patterns.VirtualList(c, state, patterns.VirtualListOptions{
						Count: len(ids), Label: "File shelf", Page: page,
						LayoutKey: layoutKey,
						ItemKey:   func(index int) any { keys++; return ids[index] },
						Row: func(row ui.ListRow) {
							builds++
							id := ids[row.Index]
							rowHeight := height
							if mixedHeights {
								rowHeight += float32(id%3) * 18
							}
							ui.Text(row.Context, "File "+strconv.Itoa(id)).Height(rowHeight)
						},
					})
				})
			}, 380, 240)
		}
		state.List.ScrollTo(count/2, ui.Start)
		view.Frame()
		first, _ := state.List.Visible()
		selected = count - 1
		view.Frame()
		afterSelection, _ := state.List.Visible()
		if first != afterSelection || first != count/2 {
			panic(fmt.Sprintf("changing logical selection scrolled the list from %d to %d", first, afterSelection))
		}
		height = 32
		view.Frame()
		afterResize, _ := state.List.Visible()
		if afterResize != first {
			panic(fmt.Sprintf("changing row heights lost the reading anchor %d: got %d", first, afterResize))
		}
		height = 28
		view.Frame()
		builds, keys = 0, 0
		view.Scroll(100, 100, 0, 56)
		afterScroll, _ := state.List.Visible()
		if afterScroll <= first || builds < 1 || builds > 80 || keys > 200 {
			panic(fmt.Sprintf("unbounded Native list work for %d entries: %d rows, %d keys, anchor %d", count, builds, keys, afterScroll))
		}
		fmt.Printf("Verified Native list %d files, caller index %s, scroll built %d rows and visited %d keys\n",
			count, indexTime, builds, keys)
		mixedHeights = true
		view.Frame()
		withMixedHeights, _ := state.List.Visible()
		if withMixedHeights != afterScroll {
			panic(fmt.Sprintf("unequal row heights moved the reading anchor from %d to %d", afterScroll, withMixedHeights))
		}
		nextID := ids[withMixedHeights+1]
		ids = slices.Delete(ids, withMixedHeights, withMixedHeights+1)
		view.Frame()
		afterRemoval, _ := state.List.Visible()
		if ids[afterRemoval] != nextID {
			panic(fmt.Sprintf("removing the reading anchor exposed file %d, want next file %d", ids[afterRemoval], nextID))
		}
		tall := afterRemoval
		for ids[tall]%3 != 2 {
			tall++
		}
		state.List.ScrollTo(tall, ui.Start)
		view.Frame()
		view.Scroll(100, 100, 0, 48)
		partiallyVisible, _ := state.List.Visible()
		if partiallyVisible != tall {
			panic(fmt.Sprintf("could not place the tall row at the viewport top: got %d, want %d", partiallyVisible, tall))
		}
		mixedHeights = false
		layoutKey++
		view.Frame()
		shortened, _ := state.List.Visible()
		if shortened != tall {
			panic(fmt.Sprintf("shortening the reading anchor moved the viewport from %d to %d", tall, shortened))
		}
	}
	fmt.Println("Verified Native reading position across unequal row heights and removal")
	page.Phase = patterns.PageReady
	state.List.ScrollToEnd()
	view.Frame()
	view.Frame()
	if requests != 1 {
		panic(fmt.Sprintf("at the end requested %d pages, want one", requests))
	}
	page.Phase = patterns.PageFailed
	view.Frame()
	if err := view.Click("Retry files"); err != nil {
		panic(err)
	}
	if requests != 2 {
		panic("retry did not request the failed page once")
	}
	page.Key.Position++
	page.Phase = patterns.PageReady
	state.List.ScrollToEnd()
	view.Frame()
	if requests != 3 {
		panic("advancing the cursor with the same row count did not request the next page")
	}
	state.Reset()
	layoutKey++
	view.Frame()
	if first, _ := state.List.Visible(); first != 0 {
		panic(fmt.Sprintf("layout change overrode resetting the list: first row is %d", first))
	}
}

func verifySections() {
	kit := controls.NewKit(theme.Select("light"), false)
	selection, memo, changes, open := "outline", "Draft", 0, false
	view := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Gap(8).Children(func() {
			kit.Button(c, controls.ButtonOptions{Label: "Before sections"})
			kit.Tabs(c, controls.TabsOptions{Label: "Project views", Value: selection, OnChange: func(id string) {
				selection = id
				changes++
			}, Tabs: []controls.TabOption{
				{ID: "outline", Label: "Outline", Content: func() {
					kit.Button(c, controls.ButtonOptions{Label: "Outline action"})
				}},
				{ID: "archive", Label: "Archive", Disabled: true},
				{ID: "notes", Label: "项目记录", Content: func() {
					kit.Field(c, &memo, controls.FieldOptions{Label: "Project memo"})
				}},
			}})
			kit.Disclosure(c, "Project details", &open, func() {
				kit.Button(c, controls.ButtonOptions{Label: "Detail action"})
			})
		})
	}, 380, 300)
	if err := view.Click("Before sections"); err != nil {
		panic(err)
	}
	view.Key(0, ui.KeyTab)
	if !view.Focused("Outline") {
		panic("Tab did not enter at the active tab")
	}
	view.Key(0, ui.KeyRight)
	if !view.Focused("项目记录") || selection != "outline" || changes != 0 {
		panic("arrows did not move focus past the disabled tab without selecting")
	}
	view.Key(0, ui.KeyEnter)
	view.Frame()
	notes, ok := view.AccessByRole(ui.RoleTab, "项目记录")
	if !ok || !notes.Selected || len(notes.Controls) != 1 || notes.Controls[0] != "项目记录" ||
		selection != "notes" || changes != 1 || view.HasText("Outline action") {
		panic("activating a tab did not expose just its associated panel")
	}
	view.Key(0, ui.KeyTab)
	if !view.Focused("Project memo") {
		panic("Tab did not leave the strip into the selected panel")
	}
	selection = "outline"
	view.Frame()
	if !view.Focused("Outline") || view.HasText("Project memo") {
		panic("replacing a focused panel did not restore focus to the active tab")
	}
	if err := view.Click("Project details"); err != nil {
		panic(err)
	}
	details, ok := view.AccessByRole(ui.RoleDisclosure, "Project details")
	if !ok || !details.Expanded || len(details.Controls) != 1 {
		panic("the open disclosure did not identify its content")
	}
	view.Key(0, ui.KeyTab)
	if !view.Focused("Detail action") {
		panic("the expanded content did not take keyboard focus")
	}
	open = false
	view.Frame()
	if !view.Focused("Project details") || view.HasText("Detail action") {
		panic("collapsing focused content did not restore trigger focus")
	}
}

func verifyControlledDisclosure() {
	expanded, enabled, requests := false, true, 0
	view := ui.NewTester(func(c *ui.Context) {
		options := controls.DisclosureOptions{Label: "File information", Expanded: expanded, Content: func() {
			ui.Button(c, "Open containing folder")
		}}
		if enabled {
			options.OnToggle = func() { requests++ }
		}
		controls.DisclosureView(c, options, controls.DisclosureAppearance{Trigger: func(button ui.Element, open bool) {
			label := "Show file information"
			if open {
				label = "Hide file information"
			}
			button.Children(func() { ui.Text(c, label) })
		}})
	}, 290, 120)
	if err := view.Click("File information"); err != nil {
		panic(err)
	}
	view.Frame()
	if requests != 1 || view.HasText("Open containing folder") {
		panic("the controlled disclosure opened before its caller accepted the request")
	}
	expanded = true
	view.Frame()
	trigger, ok := view.AccessByRole(ui.RoleDisclosure, "File information")
	if !ok || !trigger.Expanded || !slices.Equal(trigger.Controls, []string{"File information"}) ||
		!view.HasText("Hide file information") {
		panic("the custom disclosure trigger did not identify the accepted panel")
	}
	view.Key(0, ui.KeyTab)
	if !view.Focused("Open containing folder") {
		panic("the controlled disclosure panel was skipped by Tab")
	}
	expanded = false
	view.Frame()
	if !view.Focused("File information") || view.HasText("Open containing folder") {
		panic("the closed controlled disclosure retained content or lost focus")
	}
	enabled = false
	view.Frame()
	trigger, ok = view.AccessByRole(ui.RoleDisclosure, "File information")
	if !ok || !trigger.Disabled {
		panic("a controlled disclosure without a callback remained available")
	}
	bounds, ok := view.Find("File information")
	if !ok {
		panic("no bounds for the disabled disclosure trigger")
	}
	view.ClickAt(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
	if requests != 1 {
		panic("the disabled disclosure dispatched another request")
	}
	fmt.Println("Verified caller-owned Native disclosure with a custom file details trigger")
}

func verifyModalBusy() {
	kit := controls.NewKit(theme.Select("light"), false)
	open, busy := false, true
	view := ui.NewTester(func(c *ui.Context) {
		if kit.Button(c, controls.ButtonOptions{Label: "Open properties"}).Clicked() {
			open = true
		}
		kit.DialogWithOptions(c, &open, controls.DialogOptions{Title: "Properties", Busy: busy}, func() {
			ui.Text(c, "Current values")
		})
	}, 300, 220)
	if err := view.Click("Open properties"); err != nil {
		panic(err)
	}
	clickBackdrop := func() {
		view.Press(1, 195)
		view.Release(1, 195)
	}
	view.Key(0, ui.KeyEscape)
	clickBackdrop()
	if _, visible := view.Find("Properties"); !open || !visible {
		panic("a native busy modal dismissed while handling cancel")
	}
	busy = false
	view.Frame()
	clickBackdrop()
	if open || !view.Focused("Open properties") {
		panic("closing on the backdrop did not restore the native trigger focus")
	}
}

func verifyCustomConfirmation() {
	open, busy, valid, submitted := false, false, false, 0
	view := ui.NewTester(func(c *ui.Context) {
		if ui.Button(c, "Remove a file").Clicked() {
			open = true
		}
		controls.DialogView(c, &open, controls.DialogOptions{Title: "Remove file", Busy: busy}, func(backdrop, panel ui.Element) {
			backdrop.Background(ui.RGBA(0, 0, 0, 100))
			panel.Padding(12).Background(ui.Hex("#f6f3ed")).Radius(8)
			ui.Column(c).Children(func() {
				ui.Text(c, "The file will be moved to Trash.")
				controls.DialogActions(c, controls.DialogActionsOptions{
					CancelLabel: "Keep file", ConfirmLabel: "Move to Trash", ConfirmDisabled: !valid, Busy: busy,
					FocusCancel: true, OnCancel: func() { open = false }, OnConfirm: func() { submitted++; busy = true },
				}, controls.DialogActionsAppearance{})
			})
		})
	}, 330, 200)
	click := func(label string) {
		if err := view.Click(label); err != nil {
			panic(err)
		}
	}
	click("Remove a file")
	if _, found := view.AccessByRole(ui.RoleDialog, "Remove file"); !found || !view.Focused("Keep file") {
		panic("the custom confirmation did not name the modal and focus its safe action")
	}
	if confirm, ok := view.AccessByRole(ui.RoleButton, "Move to Trash"); !ok || !confirm.Disabled {
		panic("the confirmation action was enabled before validation")
	}
	valid = true
	view.Frame()
	click("Move to Trash")
	view.Frame()
	if cancel, ok := view.AccessByRole(ui.RoleButton, "Keep file"); !ok || !cancel.Disabled {
		panic("the confirmation cancel action remained enabled during the write")
	}
	view.Key(0, ui.KeyEscape)
	view.ClickAt(1, 188)
	if !open || submitted != 1 {
		panic("the busy dialog was dismissed or the action was dispatched more than once")
	}
	busy = false
	view.Frame()
	click("Keep file")
	view.Frame()
	if open || !view.Focused("Remove a file") {
		panic(fmt.Sprintf("dismissing the custom confirmation did not return focus (open=%v)", open))
	}
	fmt.Println("Verified custom Native file confirmation, guarded actions and focus restoration")
}

func verifyInlineConfirmation() {
	var open, busy bool
	view := ui.NewTester(func(c *ui.Context) {
		controls.InlineConfirmation(c, controls.InlineConfirmationOptions{
			Open: open, Label: "Remove file filter", Prompt: "The files will be kept.",
			TriggerLabel: "Delete filter", OnRequest: func() { open = true },
			DialogActionsOptions: controls.DialogActionsOptions{
				CancelLabel: "Keep filter", ConfirmLabel: "Delete filter", Busy: busy,
				OnCancel: func() { open = false }, OnConfirm: func() { busy = true },
			},
		}, controls.InlineConfirmationAppearance{})
		ui.Button(c, "Add filter")
	}, 280, 130)
	if err := view.Click("Delete filter"); err != nil {
		panic(err)
	}
	view.Frame()
	if group, ok := view.AccessByRole(ui.RoleGroup, "Remove file filter"); !ok || group.Description != "The files will be kept." ||
		!view.Focused("Keep filter") {
		panic("inline confirmation did not name its consequence or focus the safe action")
	}
	view.Key(0, ui.KeyEscape)
	view.Frame()
	if open || !view.Focused("Delete filter") {
		panic("inline cancellation did not return focus to the trigger")
	}
	if control, ok := view.AccessByRole(ui.RoleButton, "Add filter"); !ok || control.Disabled {
		panic("inline confirmation blocked the surrounding application")
	}
	fmt.Println("Verified inline Native file filter confirmation and focus restoration")
}

func verifyProjectPreferences() {
	kit := controls.NewKit(theme.Select("light"), false)
	notifications, requests := false, 0
	notes := "Draft project notes"
	view := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Children(func() {
			controls.SwitchGroup(c, controls.SwitchGroupOptions{
				Label: "Project notifications",
				Options: []controls.SwitchOption{
					{ID: "builds", Label: "Build results", Checked: notifications},
					{ID: "archived", Label: "Archived runs", Disabled: true},
				},
				OnChange: func(id string, checked bool) {
					if id != "builds" {
						panic("the disabled notification dispatched a change")
					}
					notifications, requests = checked, requests+1
				},
			}, controls.SwitchGroupAppearance{})
			kit.ResizableTextArea(c, &notes, controls.ResizableTextAreaOptions{
				FieldOptions: controls.FieldOptions{Label: "Project notes"}, InitialHeight: 80, MinHeight: 60,
			})
		})
	}, 330, 250)
	view.Key(0, ui.KeyTab)
	if !view.Focused("Build results") {
		panic("the first notification switch is not reachable from the keyboard")
	}
	view.Key(0, ui.KeySpace)
	if live, ok := view.AccessByRole(ui.RoleSwitch, "Build results"); !ok || !live.Checked || requests != 1 {
		panic("keyboard activation did not dispatch the selected switch once")
	}
	if locked, ok := view.AccessByRole(ui.RoleSwitch, "Archived runs"); !ok || !locked.Disabled || locked.Checked {
		panic("the archived notification did not remain disabled")
	}
	rect := func() ui.Rect {
		bounds, found := view.Find("Project notes")
		if !found {
			panic("resizable project notes are missing")
		}
		return bounds
	}
	initial := rect()
	x, y := initial.X+initial.W-5, initial.Y+initial.H-5
	view.Press(x, y)
	view.Move(x-8, y+23)
	view.Move(x-10, y+47)
	view.Release(x-10, y+47)
	grown := rect()
	if grown.H != initial.H+47 || grown.W != initial.W || notes != "Draft project notes" {
		panic("resizing the notes changed their width or text, or lost pointer movement")
	}
	x, y = grown.X+grown.W-5, grown.Y+grown.H-5
	view.Press(x, y)
	view.Move(x, y-100)
	if rect().H != 60 {
		panic("the notes were resized below their minimum height")
	}
	view.CancelPress()
	if rect() != grown {
		panic("canceling the resize did not restore its starting height")
	}
	view.ClickAt(grown.X+12, grown.Y+12)
	view.Type("Updated ")
	if notes == "Draft project notes" {
		panic("editing did not work after resizing")
	}
	fmt.Println("Verified Native project notification switches and resizable notes")
}

func verifyScopes() {
	light := theme.Select("light")
	light.Accent = "#ac2142"
	first := controls.NewKit(light, false)
	sibling := controls.NewKit(light, false)
	dark := theme.Select("dark")
	dark.Accent = "#adcbff"
	nested := controls.NewKit(dark, true)
	var captured controls.Kit
	var inherited controls.Kit
	note := "Draft"
	var dialog, picked, composing bool
	view := ui.NewTester(func(c *ui.Context) {
		host := c.Theme()
		first.Scope(c).Children(func() {
			active := inherited.Theme(c)
			if active == host || active.Accent != first.Theme(c).Accent {
				panic("the first Native scope did not supply its palette")
			}
			composing = inherited.Field(c, &note, controls.FieldOptions{Label: "Project notes"}).Composing()
			nested.Scope(c).Children(func() {
				if !c.Theme().Dark || c.Theme().Accent != ui.Hex("#adcbff") {
					panic("the nested Native scope did not override the surrounding palette")
				}
				if inherited.Button(c, controls.ButtonOptions{Label: "Edit status"}).Clicked() {
					captured = inherited.Capture(c)
					dialog = true
				}
			})
			if c.Theme() != active {
				panic("the nested Native scope changed its surrounding palette")
			}
		})
		sibling.Scope(c).Children(func() {
			if c.Theme().Dark || c.Theme().Accent != ui.Hex("#ac2142") {
				panic("the sibling Native scope changed along with the first")
			}
		})
		if dialog {
			captured.Scope(c).Children(func() {
				ui.DialogBase(c, &dialog, func(_, panel ui.Element) {
					panel.Label("Project status").Width(220)
					if c.Theme().Accent != ui.Hex("#adcbff") {
						panic("the deferred Native dialog lost the opening scope's palette")
					}
					ui.Column(c).Gap(8).Children(func() {
						if inherited.Button(c, controls.ButtonOptions{Label: "Save status"}).Clicked() {
							picked = true
							dialog = false
						}
					})
				})
			})
		}
		if c.Theme() != host {
			panic("the Native scopes changed the host palette")
		}
	}, 360, 280)
	click := func(label string) {
		if err := view.Click(label); err != nil {
			panic(err)
		}
	}
	click("Project notes")
	view.Key(0, ui.KeyEnd)
	view.Type(" title")
	light.Accent = "#077448"
	first = controls.NewKit(light, false)
	view.Frame()
	if !view.Focused("Project notes") || note != "Draft title" {
		panic("changing a Native scope's palette lost the current editor state")
	}
	view.Type("!")
	if note != "Draft title!" {
		panic("editing did not resume at the previous Native caret")
	}
	view.Compose("中文", 2)
	light.Accent = "#1757c2"
	first = controls.NewKit(light, false)
	view.Frame()
	if !composing || note != "Draft title!" {
		panic("changing the Native palette interrupted the active IME composition")
	}
	view.Type("中文")
	if composing || note != "Draft title!中文" {
		panic("the Native IME composition did not commit at the previous caret")
	}
	click("Edit status")
	click("Save status")
	if !picked || dialog {
		panic("the deferred Native dialog could not dispatch a button press")
	}
	click("Edit status")
	view.Key(0, ui.KeyEscape)
	if dialog || !view.Focused("Edit status") {
		panic("dismissing the deferred Native dialog did not return focus")
	}
}

func verifySelectionControls() {
	var selected, applied int
	a, b := false, false
	view := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Children(func() {
			controls.BatchToolbar(c.Key("file-batch"), controls.BatchToolbarOptions{
				SelectLabel: "Select all proofs", CountLabel: fmt.Sprintf("%d proofs", selected),
				ActionLabel: "Archive proofs", AllSelected: selected == 2, ActionDisabled: selected == 0,
				OnSelect: func() { a, b, selected = true, true, 2 },
				OnAction: func() { applied++ },
			}, controls.BatchToolbarAppearance{})
			controls.SelectableRow(c.Key("first-proof"), controls.RowSelection{
				Label: "Select first proof", TargetLabel: "First proof", Checked: a, OnToggle: func() {
					a = !a
					if a {
						selected++
					} else {
						selected--
					}
				},
			}, controls.SelectableRowAppearance{Gap: 7}, func() { ui.Text(c, "Blue drawing").Height(30) })
			controls.SelectableRow(c.Key("second-proof"), controls.RowSelection{
				Label: "Select second proof", TargetLabel: "Second proof", Checked: b, Disabled: true,
				OnToggle: func() { panic("disabled row toggled") },
			}, controls.SelectableRowAppearance{Gap: 7}, func() { ui.Text(c, "Red drawing").Height(30) })
		})
	}, 360, 160)
	if err := view.Click("Select first proof"); err != nil || !a || selected != 1 {
		panic(fmt.Sprintf("selection checkbox: checked=%t count=%d err=%v", a, selected, err))
	}
	if err := view.Click("First proof"); err != nil || a || selected != 0 {
		panic(fmt.Sprintf("selection row: checked=%t count=%d err=%v", a, selected, err))
	}
	if err := view.Click("Select all proofs"); err != nil || selected != 2 {
		panic(fmt.Sprintf("select all: count=%d err=%v", selected, err))
	}
	if info, ok := view.AccessByRole(ui.RoleToggleButton, "Select all proofs"); !ok || !info.Checked {
		panic("select-all has no checked accessibility state")
	}
	if err := view.Click("Archive proofs"); err != nil || applied != 1 {
		panic(fmt.Sprintf("archive: calls=%d err=%v", applied, err))
	}
	fmt.Println("Verified reusable Native row selection and batch toolbar")
}
