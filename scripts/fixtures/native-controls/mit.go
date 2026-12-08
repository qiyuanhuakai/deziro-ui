package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func main() {
	kit := controls.NewKit(theme.Select("light"), false)
	name := ui.NewSignal("Orchard")
	path := ui.NewSignal("/projects/orchard")
	archived := ui.NewSignal("Original")
	secret := ui.NewSignal("archive passphrase")
	var saved string
	view := ui.NewTester(func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			invalid := func() bool { return len(name.Get()) < 2 }
			field := patterns.LabeledField(kit, name, controls.FieldOptions{
				Label: "Project name", Description: "Shown in the project list.",
			})
			errorText := ui.Text("Use at least two characters.").Style(s.TextColor(s.Palette.Danger)).
				Hidden(func() bool { return !invalid() })
			field.Invalid(invalid).ErrorMessage(errorText)
			c := ui.Current()
			kit.Field(c, path, controls.FieldOptions{Label: "Project location", ReadOnly: true})
			kit.Field(c, archived, controls.FieldOptions{Label: "Archived project name", Disabled: true})
			kit.PasswordField(c, secret, controls.FieldOptions{Label: "Archive password"})
			kit.Button(c, controls.ButtonOptions{Label: "Save project", Primary: true}).OnClick(func() { saved = name.Peek() })
		})
	}, 320, 290)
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
	if info, ok := view.AccessByRole(ui.RoleTextField, "Archive password"); !ok || !info.Password || !info.Focusable {
		panic(fmt.Sprintf("Native password field is not reported: %+v", info))
	}
	if err := view.Click("Archive password"); err != nil {
		panic(err)
	}
	view.Key(ui.Cmd, ui.KeyA)
	view.Key(ui.Cmd, ui.KeyC)
	if view.Clipboard() != "" {
		panic("password was copied to the clipboard")
	}
	view.Type("new passphrase")
	if secret.Peek() != "new passphrase" {
		panic("masked input did not update its bound value")
	}
	if err := view.Click("Project location"); err != nil {
		panic(err)
	}
	view.Type("changed")
	if path.Peek() != "/projects/orchard" {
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
	verifyExportChoices()
	verifySelectionControls()
	verifySections()
	verifyControlledDisclosure()
	verifyVirtualList()
	verifyRadialMenu()
	verifySearchField()
	verifySearchSuggestions()
	verifySearchablePicker()
	verifyAnchoredPicker()
	verifyStatusActions()
	verifyItemCard()
	verifyRecipe()
}

func verifySearchSuggestions() {
	kit := controls.NewKit(theme.Select("light"), false)
	query, focus, open := ui.NewSignal("Work"), ui.NewSignal(false), ui.NewSignal(false)
	active := ui.NewSignal("Workshop")
	view := ui.NewTester(func() {
		c := ui.Current()
		kit.Scope(c).Children(func() {
			kit.SearchField(c, query, controls.SearchFieldOptions{
				Label: "Search drawings", Focus: focus,
				Popup: func(anchor ui.Element) {
					kit.SearchSuggestions(c, anchor, open, controls.SearchSuggestionsOptions{
						OnPanel: func(ui.Element) { panic("suggestions with nil Names mounted a popup") },
					})
					kit.SearchSuggestions(c, anchor, open, controls.SearchSuggestionsOptions{
						Label: "Drawing suggestions", Active: active,
						Names: func() []string { return []string{"Work notes", "Workshop"} },
						OnSelect: func(name string) {
							query.Set(name)
							open.Set(false)
						},
					})
				},
			})
		})
	}, 320, 280)
	focus.Set(true)
	open.Set(true)
	view.Frame()
	if !view.Focused("Search drawings") || !view.HasText("Work notes") || !view.HasText("Workshop") {
		panic("search suggestions did not display while the anchored field kept keyboard focus")
	}
	if err := view.Click("Workshop"); err != nil {
		panic(err)
	}
	if query.Peek() != "Workshop" || open.Peek() || view.HasText("Work notes") {
		panic("choosing a search suggestion did not apply and dismiss it")
	}
}

func verifySearchField() {
	kit := controls.NewKit(theme.Select("light"), false)
	query, selected, focus := ui.NewSignal("Draft"), ui.NewSignal(""), ui.NewSignal(false)
	var composing, focused bool
	var commits int
	view := ui.NewTester(func() {
		c := ui.Current()
		kit.Scope(c).Children(func() {
			kit.SearchField(c, query, controls.SearchFieldOptions{
				Label: "Find a drawing", Placeholder: "Search project files", Focus: focus,
				OnEdit:  func(active bool) { composing = active },
				OnFocus: func(active bool) { focused = active },
				OnKey: func(event ui.TextKey) bool {
					if event.Key != ui.KeyEnter || composing {
						return false
					}
					commits++
					return true
				},
			})
			kit.FilterGroup(c, selected, []controls.FilterOption{
				{ID: "sketch", Label: "Sketches"}, {ID: "plan", Label: "Plans"},
			})
		})
	}, 320, 140)
	focus.Set(true)
	view.Frame()
	if !focused || !view.Focused("Find a drawing") || focus.Peek() {
		panic("search field did not consume and apply the caller's focus request")
	}
	view.Key(0, ui.KeyEnd)
	view.Compose("中文", 2)
	if !composing || query.Peek() != "Draft" {
		panic("search field lost or prematurely committed the preedit")
	}
	view.Type("中文")
	view.Key(0, ui.KeyEnter)
	if composing || query.Peek() != "Draft中文" || commits != 1 {
		panic("search field did not preserve the committed text and Enter action")
	}
	view.Key(0, ui.KeyTab)
	if focused || !view.Focused("Sketches") {
		panic("search filter was not available in the keyboard focus order")
	}
	view.Key(0, ui.KeySpace)
	info, found := view.AccessByRole(ui.RoleButton, "Sketches")
	if selected.Peek() != "sketch" || !found || !info.Selected {
		panic("search filter did not expose the selected option")
	}
	view.Key(0, ui.KeySpace)
	if selected.Peek() != "" {
		panic("activating the selected filter did not clear it")
	}
}

func verifyItemCard() {
	kit := controls.NewKit(theme.Select("light"), false)
	favorite, activated := ui.NewSignal(false), 0
	var bodyWidth float32
	view := ui.NewTester(func() {
		c := ui.Current()
		patterns.ItemCard(patterns.ItemCardOptions{
			Label: "Budget file", Description: "Finance", Width: 200, Compact: true, Selected: favorite.Get,
			LeadingWidth: 28, Leading: func() { ui.Box().Style(s.Width(24), s.Height(18)) },
			Header: func() { ui.Text("Budget.xlsx") },
			Body: func(width float32) {
				bodyWidth = width
				ui.Text("Fiscal year estimates").PassThrough(true)
			},
			Footer: func() {
				kit.Button(c, controls.ButtonOptions{Label: "Favorite file"}).OnClick(func() { favorite.Set(!favorite.Peek()) })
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
	if !favorite.Peek() || activated != 0 {
		panic("Native file card did not preserve its independent child action")
	}
	fmt.Println("Verified the independent Native file card, body measurement and child action")
}

func verifyStatusActions() {
	kit := controls.NewKit(theme.Select("light"), false)
	ready := ui.NewSignal(false)
	view := ui.NewTester(func() {
		ui.DynamicOn(ready.Get, func(isReady bool) {
			label := "The file index is out of date"
			if isReady {
				label = "Index is ready"
			}
			patterns.StatusActions(label, isReady, func() {
				kit.Button(ui.Current(), controls.ButtonOptions{Label: "Refresh index", Disabled: isReady}).OnClick(func() { ready.Set(true) })
			})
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
		width, height        float32
		center, tool, action ui.Point
	}{
		{patterns.RadialFull, 320, 320, ui.Point{X: 160, Y: 160}, ui.Point{X: 160, Y: 87}, ui.Point{X: 160, Y: 28}},
		{patterns.RadialLeft, 180, 320, ui.Point{X: 3, Y: 160}, ui.Point{X: 28, Y: 92}, ui.Point{X: 50, Y: 38}},
		{patterns.RadialRight, 180, 320, ui.Point{X: 177, Y: 160}, ui.Point{X: 152, Y: 92}, ui.Point{X: 130, Y: 38}},
		{patterns.RadialTop, 320, 180, ui.Point{X: 160, Y: 3}, ui.Point{X: 92, Y: 28}, ui.Point{X: 38, Y: 50}},
	} {
		toolSelected, highlighted, actions := ui.NewSignal(false), false, 0
		view := ui.NewTester(func() {
			patterns.RadialMenu(patterns.RadialMenuOptions{
				Dock: placement.dock, Label: "File actions", Fill: s.Hex("#fffdf8"),
				Inner: patterns.RadialBand{Slots: 4, Items: func() []patterns.RadialItem {
					return []patterns.RadialItem{{
						Key: "tool", Label: "Inspect file", Active: toolSelected.Get, Select: func() { toolSelected.Set(true) },
					}}
				}},
				Outer: patterns.RadialBand{Slots: 4, Items: func() []patterns.RadialItem {
					return []patterns.RadialItem{{
						Key: "mark", Label: "Mark file", Detail: "Orchard map",
						Hover: func() { highlighted = true }, Select: func() { actions++ },
					}}
				}},
			})
		}, placement.width, placement.height)
		view.MoveTo(placement.center)
		view.ClickAt(placement.center)
		if actions != 0 || toolSelected.Peek() {
			panic("the empty ring center accepted an action")
		}
		view.ClickAt(placement.tool)
		view.MoveTo(placement.action)
		view.HoldModifiers(ui.Shift)
		view.ClickAt(placement.action)
		view.HoldModifiers(0)
		if actions != 0 {
			panic("a modified click accepted a radial action")
		}
		view.ClickAt(placement.action)
		control, found := view.AccessByRole(ui.RoleButton, "Inspect file")
		if !toolSelected.Peek() || !highlighted || actions != 1 || !found || !control.Selectable || !control.Selected {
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
	query := ui.NewSignal("")
	selected := ui.NewSignal[any](nil)
	var opened []string
	style := patterns.PickerStyle{Radius: 6, Selection: s.Hex("#cbdcf3")}
	items := func() []patterns.PickerResult {
		var matches []patterns.PickerResult
		for _, item := range all {
			if strings.Contains(strings.ToLower(item.Label), strings.ToLower(query.Get())) {
				matches = append(matches, patterns.PickerResult{Key: item.Label, PickerItem: item})
			}
		}
		return matches
	}
	activate := func(item patterns.PickerResult) { opened = append(opened, item.Label) }
	selectFirst := func() {
		if matches := items(); len(matches) > 0 {
			selected.Set(matches[0].Key)
		} else {
			selected.Set(nil)
		}
	}
	view := ui.NewTester(func() {
		ui.Column().Children(func() {
			field := patterns.PickerQuery(query, "Filter files", style)
			field.AutoFocus()
			selectFirst()
			ui.Watch(query.Get, func(_, _ string) { selectFirst() })
			field.OnTextKey(func(key ui.TextKey) bool {
				matches := items()
				i := slices.IndexFunc(matches, func(item patterns.PickerResult) bool { return item.Key == selected.Peek() })
				switch key.Key {
				case ui.KeyDown:
					if len(matches) > 0 {
						selected.Set(matches[min(i+1, len(matches)-1)].Key)
					}
				case ui.KeyEnter:
					if i >= 0 {
						activate(matches[i])
					}
				default:
					return false
				}
				return true
			})
			patterns.PickerResults(patterns.PickerResultsOptions{
				Style: style, Items: items, Selected: selected, Label: "Matching files", OnActivate: activate,
			}).Hidden(func() bool { return len(items()) == 0 })
			ui.Show(func() bool { return len(items()) == 0 }, func() { ui.Text("No matching files") })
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
	selected := ui.NewSignal("")
	drawn := 0
	view := ui.NewTester(func() {
		trigger := ui.Button("Choose drawing")
		patterns.AnchoredPicker(trigger, patterns.AnchoredPickerOptions{
			Label: "Drawings", Choices: choices, Selected: selected.Get,
			Matches:  func(item patterns.PickerChoice, query string) bool { return strings.Contains(item.Label, query) },
			OnChoose: selected.Set,
		}, patterns.AnchoredPickerAppearance{
			RowHeight: 30, MaxHeight: 120,
			Query: func(value *ui.Signal[string], _ func()) *ui.TextInputElement {
				return patterns.PickerQuery(value, "Search drawings", patterns.PickerStyle{Radius: 6})
			},
			Option: func(item patterns.PickerChoice, _, _ func() bool) ui.Element {
				drawn++
				return ui.ButtonBase().Style(s.Height(30)).Label(item.Label).Children(func() { ui.Text(item.Label) })
			},
		})
	}, 360, 360)
	if err := view.Click("Choose drawing"); err != nil {
		panic(err)
	}
	view.Frame()
	if drawn == 0 || drawn > 32 {
		panic(fmt.Sprintf("Native picker built %d rows from %d items", drawn, len(choices)))
	}
	if info, ok := view.AccessByRole(ui.RoleTextField, "Search drawings"); !ok || !info.Focused {
		panic("opening Native picker did not focus its query")
	}
	view.Key(0, ui.KeyUp)
	view.Key(0, ui.KeyEnter)
	if selected.Peek() != "1200" {
		panic(fmt.Sprintf("Native picker selected %q instead of the last drawing", selected.Peek()))
	}
	if err := view.Click("Choose drawing"); err != nil {
		panic(err)
	}
	view.Type("0010")
	view.Key(0, ui.KeyEnter)
	if selected.Peek() != "10" {
		panic(fmt.Sprintf("Native picker selected %q after filtering, wanted 10", selected.Peek()))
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
	level, locked := ui.NewSignal(25.0), ui.NewSignal(40.0)
	kit := controls.NewKit(theme.Select("light"), false)
	view := ui.NewTester(func() {
		ui.Column().Direction(ui.RightToLeft).Children(func() {
			slider := kit.Slider(level, controls.SliderOptions{
				Label: "Signal level", Min: 0, Max: 100, Step: 5,
			}).Style(s.Width(s.Percent(100)))
			slider.Value(func() string { return fmt.Sprintf("%.0f%%", level.Get()) })
			kit.Slider(locked, controls.SliderOptions{
				Label: "Locked level", Min: 0, Max: 100, Step: 5, Disabled: true,
			}).Style(s.Width(s.Percent(100)))
		})
	}, 320, 80)
	view.Key(0, ui.KeyTab)
	if !view.Focused("Signal level") {
		panic("the Native slider is not keyboard focusable")
	}
	view.Key(0, ui.KeyLeft)
	info, ok := view.AccessByRole(ui.RoleSlider, "Signal level")
	if !ok || level.Peek() != 30 || info.Now != 30 || info.Min != 0 || info.Max != 100 || info.Step != 5 || info.Value != "30%" {
		panic(fmt.Sprintf("the Native slider did not report its RTL step and value: %+v", info))
	}
	view.Key(0, ui.KeyEnd)
	if level.Peek() != 100 {
		panic("the Native slider did not reach its maximum")
	}
	view.Key(0, ui.KeyHome)
	if level.Peek() != 0 {
		panic("the Native slider did not reach its minimum")
	}
	if info, ok := view.AccessByRole(ui.RoleSlider, "Locked level"); !ok || !info.Disabled {
		panic(fmt.Sprintf("the disabled Native slider does not expose its state: %+v", info))
	}
}

func verifyVirtualList() {
	kit := controls.NewKit(theme.Select("light"), false)
	state := &patterns.VirtualListState{}
	builds, reads, requests := 0, 0, 0
	selected := ui.NewSignal[any](nil)
	ids := ui.NewSignalFunc([]any(nil), slices.Equal)
	height := ui.NewSignal(float32(28))
	mixedHeights := ui.NewSignal(false)
	layoutKey := ui.NewSignal(uint64(0))
	phase, key := ui.NewSignal(patterns.PageIdle), ui.NewSignal(patterns.PageKey{})
	advanceLayout := func() { layoutKey.Set(layoutKey.Peek() + 1) }
	var view *ui.Tester
	for _, count := range []int{2_000, 100_000} {
		start := time.Now()
		records := make([]any, count)
		for i := range records {
			records[i] = i + 1
		}
		ids.Set(records)
		indexTime := time.Since(start)
		if view == nil {
			view = ui.NewTester(func() {
				c := ui.Current()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					patterns.VirtualList(state, patterns.VirtualListOptions{
						Items: func() []any { reads++; return ids.Get() },
						Label: "File shelf", LayoutKey: layoutKey.Get,
						Page: func() patterns.VirtualListPage {
							return patterns.VirtualListPage{
								Phase: phase.Get(), Key: key.Get(), OnRequest: func() { requests++ },
								DrawStatus: func(phase patterns.PagePhase, retry func()) {
									if phase == patterns.PageFailed {
										kit.Button(c, controls.ButtonOptions{Label: "Retry files"}).OnClick(retry)
									}
								},
							}
						},
						Row: func(row ui.ListRow) {
							builds++
							id := ids.Peek()[row.Index()].(int)
							ui.Text("File " + strconv.Itoa(id)).Style(s.Height(func() float32 {
								if mixedHeights.Get() {
									return height.Get() + float32(id%3)*18
								}
								return height.Get()
							}))
						},
					})
					state.List.Select(selected)
				})
			}, 380, 240)
		}
		view.Frame()
		state.List.ScrollTo(count/2, s.Start)
		view.Frame()
		first, _ := state.List.Visible()
		selected.Set(count)
		view.Frame()
		afterSelection, _ := state.List.Visible()
		if first != afterSelection || first != count/2 {
			panic(fmt.Sprintf("changing logical selection scrolled the list from %d to %d", first, afterSelection))
		}
		height.Set(32)
		advanceLayout()
		view.Frame()
		afterResize, _ := state.List.Visible()
		if afterResize != first {
			panic(fmt.Sprintf("changing row heights lost the reading anchor %d: got %d", first, afterResize))
		}
		height.Set(28)
		advanceLayout()
		view.Frame()
		builds, reads = 0, 0
		view.Scroll(ui.Point{X: 100, Y: 100}, 0, 56)
		afterScroll, _ := state.List.Visible()
		if afterScroll <= first || builds > 80 || reads > 200 {
			panic(fmt.Sprintf("unbounded Native list work for %d entries: %d rows, %d model reads, anchor %d", count, builds, reads, afterScroll))
		}
		fmt.Printf("Verified Native list %d files, caller index %s, scroll built %d rows and read the model %d times\n",
			count, indexTime, builds, reads)
		mixedHeights.Set(true)
		advanceLayout()
		view.Frame()
		withMixedHeights, _ := state.List.Visible()
		if withMixedHeights != afterScroll {
			panic(fmt.Sprintf("unequal row heights moved the reading anchor from %d to %d", afterScroll, withMixedHeights))
		}
		nextID := records[withMixedHeights+1]
		records = slices.Delete(slices.Clone(records), withMixedHeights, withMixedHeights+1)
		ids.Set(records)
		view.Frame()
		afterRemoval, _ := state.List.Visible()
		if records[afterRemoval] != nextID {
			panic(fmt.Sprintf("removing the reading anchor exposed file %d, want next file %d", records[afterRemoval], nextID))
		}
		tall := afterRemoval
		for records[tall].(int)%3 != 2 {
			tall++
		}
		state.List.ScrollTo(tall, s.Start)
		view.Frame()
		view.Scroll(ui.Point{X: 100, Y: 100}, 0, 48)
		partiallyVisible, _ := state.List.Visible()
		if partiallyVisible != tall {
			panic(fmt.Sprintf("could not place the tall row at the viewport top: got %d, want %d", partiallyVisible, tall))
		}
		mixedHeights.Set(false)
		advanceLayout()
		view.Frame()
		shortened, _ := state.List.Visible()
		if shortened != tall {
			panic(fmt.Sprintf("shortening the reading anchor moved the viewport from %d to %d", tall, shortened))
		}
	}
	fmt.Println("Verified Native reading position across unequal row heights and removal")
	phase.Set(patterns.PageReady)
	state.List.ScrollToEnd()
	view.Frame()
	view.Frame()
	if requests != 1 {
		panic(fmt.Sprintf("at the end requested %d pages, want one", requests))
	}
	phase.Set(patterns.PageFailed)
	view.Frame()
	if err := view.Click("Retry files"); err != nil {
		panic(err)
	}
	if requests != 2 {
		panic("retry did not request the failed page once")
	}
	nextPage := key.Peek()
	nextPage.Position++
	key.Set(nextPage)
	phase.Set(patterns.PageReady)
	state.List.ScrollToEnd()
	view.Frame()
	if requests != 3 {
		panic("advancing the cursor with the same row count did not request the next page")
	}
	state.Reset()
	advanceLayout()
	view.Frame()
	if first, _ := state.List.Visible(); first != 0 {
		panic(fmt.Sprintf("layout change overrode resetting the list: first row is %d", first))
	}
}

func verifySections() {
	kit := controls.NewKit(theme.Select("light"), false)
	selection, memo, open := ui.NewSignal("outline"), ui.NewSignal("Draft"), ui.NewSignal(false)
	changes := 0
	view := ui.NewTester(func() {
		c := ui.Current()
		ui.Column().Style(s.Gap(8)).Children(func() {
			kit.Button(c, controls.ButtonOptions{Label: "Before sections"})
			kit.Tabs(c, controls.TabsOptions{Label: "Project views", Value: selection, OnChange: func(id string) {
				selection.Set(id)
				changes++
			}, Tabs: []controls.TabOption{
				{ID: "outline", Label: "Outline", Content: func() {
					kit.Button(c, controls.ButtonOptions{Label: "Outline action"})
				}},
				{ID: "archive", Label: "Archive", Disabled: true},
				{ID: "notes", Label: "项目记录", Content: func() {
					kit.Field(c, memo, controls.FieldOptions{Label: "Project memo"})
				}},
			}})
			kit.Disclosure(c, "Project details", open, func() {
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
	if !view.Focused("项目记录") || selection.Peek() != "outline" || changes != 0 {
		panic("arrows did not move focus past the disabled tab without selecting")
	}
	view.Key(0, ui.KeyEnter)
	view.Frame()
	notes, ok := view.AccessByRole(ui.RoleTab, "项目记录")
	if !ok || !notes.Selected || len(notes.Controls) != 1 || notes.Controls[0] != "项目记录" ||
		selection.Peek() != "notes" || changes != 1 || view.HasText("Outline action") {
		panic("activating a tab did not expose just its associated panel")
	}
	view.Key(0, ui.KeyTab)
	if !view.Focused("Project memo") {
		panic("Tab did not leave the strip into the selected panel")
	}
	selection.Set("outline")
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
	open.Set(false)
	view.Frame()
	if !view.Focused("Project details") || view.HasText("Detail action") {
		panic("collapsing focused content did not restore trigger focus")
	}
}

func verifyControlledDisclosure() {
	expanded, enabled, requests := ui.NewSignal(false), ui.NewSignal(true), 0
	view := ui.NewTester(func() {
		ui.DynamicOn(enabled.Get, func(isEnabled bool) {
			options := controls.DisclosureOptions{Label: "File information", Expanded: expanded.Get, Content: func() {
				ui.Button("Open containing folder")
			}}
			if isEnabled {
				options.OnToggle = func() { requests++ }
			}
			controls.DisclosureView(ui.Current(), options, controls.DisclosureAppearance{Trigger: func(button ui.Element, open func() bool) {
				button.Children(func() {
					ui.Text(func() string {
						if open() {
							return "Hide file information"
						}
						return "Show file information"
					})
				})
			}})
		})
	}, 290, 120)
	if err := view.Click("File information"); err != nil {
		panic(err)
	}
	view.Frame()
	if requests != 1 || view.HasText("Open containing folder") {
		panic("the controlled disclosure opened before its caller accepted the request")
	}
	expanded.Set(true)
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
	expanded.Set(false)
	view.Frame()
	if !view.Focused("File information") || view.HasText("Open containing folder") {
		panic("the closed controlled disclosure retained content or lost focus")
	}
	enabled.Set(false)
	view.Frame()
	trigger, ok = view.AccessByRole(ui.RoleDisclosure, "File information")
	if !ok || !trigger.Disabled {
		panic("a controlled disclosure without a callback remained available")
	}
	bounds, ok := view.Find("File information")
	if !ok {
		panic("no bounds for the disabled disclosure trigger")
	}
	view.ClickAt(bounds.Center())
	if requests != 1 {
		panic("the disabled disclosure dispatched another request")
	}
	fmt.Println("Verified caller-owned Native disclosure with a custom file details trigger")
}

func verifyModalBusy() {
	kit := controls.NewKit(theme.Select("light"), false)
	open, busy := ui.NewSignal(false), ui.NewSignal(true)
	view := ui.NewTester(func() {
		c := ui.Current()
		kit.Button(c, controls.ButtonOptions{Label: "Open properties"}).OnClick(func() { open.Set(true) })
		kit.DialogWithOptions(c, open, controls.DialogOptions{Title: "Properties", Busy: busy.Get}, func() {
			ui.Text("Current values")
		})
	}, 300, 220)
	if err := view.Click("Open properties"); err != nil {
		panic(err)
	}
	clickBackdrop := func() {
		view.ClickAt(ui.Point{X: 1, Y: 195})
	}
	view.Key(0, ui.KeyEscape)
	clickBackdrop()
	if _, visible := view.Find("Properties"); !open.Peek() || !visible {
		panic("a native busy modal dismissed while handling cancel")
	}
	busy.Set(false)
	view.Frame()
	clickBackdrop()
	if open.Peek() || !view.Focused("Open properties") {
		panic("closing on the backdrop did not restore the native trigger focus")
	}
}

func verifyCustomConfirmation() {
	open, busy, valid := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	submitted := 0
	view := ui.NewTester(func() {
		ui.Button("Remove a file").OnClick(func() { open.Set(true) })
		controls.DialogView(open, controls.DialogOptions{Title: "Remove file", Busy: busy.Get}, func(backdrop, panel ui.Element) {
			backdrop.Style(s.Background(s.RGBA(0, 0, 0, 100)))
			panel.Style(s.Padding(12), s.Background(s.Hex("#f6f3ed")), s.Radius(8))
			ui.Column().Children(func() {
				ui.Text("The file will be moved to Trash.")
				controls.DialogActions(controls.DialogActionsOptions{
					CancelLabel: "Keep file", ConfirmLabel: "Move to Trash", ConfirmDisabled: func() bool { return !valid.Get() }, Busy: busy.Get,
					FocusCancel: true, OnCancel: func() { open.Set(false) }, OnConfirm: func() { submitted++; busy.Set(true) },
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
	valid.Set(true)
	view.Frame()
	click("Move to Trash")
	view.Frame()
	if cancel, ok := view.AccessByRole(ui.RoleButton, "Keep file"); !ok || !cancel.Disabled {
		panic("the confirmation cancel action remained enabled during the write")
	}
	view.Key(0, ui.KeyEscape)
	view.ClickAt(ui.Point{X: 1, Y: 188})
	if !open.Peek() || submitted != 1 {
		panic("the busy dialog was dismissed or the action was dispatched more than once")
	}
	busy.Set(false)
	view.Frame()
	click("Keep file")
	view.Frame()
	if open.Peek() || !view.Focused("Remove a file") {
		panic(fmt.Sprintf("dismissing the custom confirmation did not return focus (open=%v)", open.Peek()))
	}
	fmt.Println("Verified custom Native file confirmation, guarded actions and focus restoration")
}

func verifyInlineConfirmation() {
	open, busy := ui.NewSignal(false), ui.NewSignal(false)
	view := ui.NewTester(func() {
		controls.InlineConfirmation(ui.Current(), controls.InlineConfirmationOptions{
			Open: open.Get, Label: "Remove file filter", Prompt: "The files will be kept.",
			TriggerLabel: "Delete filter", OnRequest: func() { open.Set(true) },
			DialogActionsOptions: controls.DialogActionsOptions{
				CancelLabel: "Keep filter", ConfirmLabel: "Delete filter", Busy: busy.Get,
				OnCancel: func() { open.Set(false) }, OnConfirm: func() { busy.Set(true) },
			},
		}, controls.InlineConfirmationAppearance{})
		ui.Button("Add filter")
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
	if open.Peek() || !view.Focused("Delete filter") {
		panic("inline cancellation did not return focus to the trigger")
	}
	if control, ok := view.AccessByRole(ui.RoleButton, "Add filter"); !ok || control.Disabled {
		panic("inline confirmation blocked the surrounding application")
	}
	fmt.Println("Verified inline Native file filter confirmation and focus restoration")
}

func verifyProjectPreferences() {
	kit := controls.NewKit(theme.Select("light"), false)
	notifications, requests := ui.NewSignal(false), 0
	notes := ui.NewSignal("Draft project notes")
	view := ui.NewTester(func() {
		c := ui.Current()
		ui.Column().Children(func() {
			controls.SwitchGroup(c, controls.SwitchGroupOptions{
				Label: "Project notifications",
				Options: []controls.SwitchOption{
					{ID: "builds", Label: "Build results", Checked: notifications},
					{ID: "archived", Label: "Archived runs", Disabled: true},
				},
				OnChange: func(id string, _ bool) {
					if id != "builds" {
						panic("the disabled notification dispatched a change")
					}
					requests++
				},
			}, controls.SwitchGroupAppearance{})
			kit.ResizableTextArea(c, notes, controls.ResizableTextAreaOptions{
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
	view.PressButton(ui.Point{X: x, Y: y}, 0, 1)
	view.MoveTo(ui.Point{X: x - 8, Y: y + 23})
	view.MoveTo(ui.Point{X: x - 10, Y: y + 47})
	view.ReleaseButton(ui.Point{X: x - 10, Y: y + 47}, 0)
	grown := rect()
	if grown.H != initial.H+47 || grown.W != initial.W || notes.Peek() != "Draft project notes" {
		panic("resizing the notes changed their width or text, or lost pointer movement")
	}
	x, y = grown.X+grown.W-5, grown.Y+grown.H-5
	view.PressButton(ui.Point{X: x, Y: y}, 0, 1)
	view.MoveTo(ui.Point{X: x, Y: y - 100})
	if rect().H != 60 {
		panic("the notes were resized below their minimum height")
	}
	view.CancelPress()
	if rect() != grown {
		panic("canceling the resize did not restore its starting height")
	}
	view.ClickAt(ui.Point{X: grown.X + 12, Y: grown.Y + 12})
	view.Type("Updated ")
	if notes.Peek() == "Draft project notes" {
		panic("editing did not work after resizing")
	}
	fmt.Println("Verified Native project notification switches and resizable notes")
}

func verifyExportChoices() {
	kit := controls.NewKit(theme.Select("light"), false)
	format, changes := ui.NewSignal("pdf"), 0
	overwrite, confirmed := ui.NewSignal(false), 0
	view := ui.NewTester(func() {
		c := ui.Current()
		ui.Column().Children(func() {
			kit.RadioGroup(c, format, controls.RadioGroupOptions{
				Label: "Export format",
				Options: []controls.RadioOption{
					{Value: "pdf", Label: "PDF"},
					{Value: "ps", Label: "PostScript", Disabled: true},
					{Value: "svg", Label: "SVG"},
				},
				OnChange: func() { changes++ },
			})
			kit.Checkbox(c, overwrite, controls.CheckboxOptions{
				Label: "Replace previous export", Disabled: func() bool { return format.Get() != "svg" },
				OnChange: func() { confirmed++ },
			})
			kit.Button(c, controls.ButtonOptions{Label: "Start export"})
		})
	}, 340, 160)
	view.Key(0, ui.KeyTab)
	if !view.Focused("PDF") {
		panic("Tab did not enter the selected radio")
	}
	if info, ok := view.AccessByRole(ui.RoleCheckBox, "Replace previous export"); !ok || !info.Disabled || info.Checked {
		panic(fmt.Sprintf("Checkbox did not reflect the caller's disabled state: %+v", info))
	}
	view.Key(0, ui.KeyRight)
	if info, ok := view.AccessByRole(ui.RoleRadio, "SVG"); !ok || !info.Focused || !info.Checked || format.Peek() != "svg" || changes != 1 {
		panic(fmt.Sprintf("Arrow did not select the next enabled radio: %+v", info))
	}
	if info, ok := view.AccessByRole(ui.RoleRadio, "PostScript"); !ok || !info.Disabled || info.Checked {
		panic(fmt.Sprintf("Disabled radio became selectable: %+v", info))
	}
	view.Key(0, ui.KeyTab)
	if !view.Focused("Replace previous export") {
		panic("Radio choices created multiple Tab stops or left the enabled checkbox unreachable")
	}
	view.Key(0, ui.KeySpace)
	if info, ok := view.AccessByRole(ui.RoleCheckBox, "Replace previous export"); !ok || !info.Checked || !overwrite.Peek() || confirmed != 1 {
		panic(fmt.Sprintf("Space did not activate the checkbox once: %+v", info))
	}
	view.Key(0, ui.KeyTab)
	if !view.Focused("Start export") {
		panic("Checkbox created multiple Tab stops")
	}
	fmt.Println("Verified Native export choices and overwrite checkbox with keyboard, disabled state and one Tab stop each")
}

func verifyScopes() {
	light := theme.Select("light")
	light.Accent = "#ac2142"
	first := ui.NewSignal(controls.NewKit(light, false))
	sibling := controls.NewKit(light, false)
	dark := theme.Select("dark")
	dark.Accent = "#adcbff"
	nested := controls.NewKit(dark, true)
	var inherited controls.Kit
	captured := ui.NewSignal(controls.Kit{})
	note, dialog := ui.NewSignal("Draft"), ui.NewSignal(false)
	var picked bool
	var editor *ui.TextInputElement
	view := ui.NewTester(func() {
		c := ui.Current()
		host := c.Theme()
		ui.Themed(func() *ui.Theme { return first.Get().Theme(c) }).Children(func() {
			active := inherited.Theme(c)
			if active == host || active.Accent != first.Peek().Theme(c).Accent {
				panic("the first Native scope did not supply its palette")
			}
			editor = ui.TextInputBase(note)
			editor.Label("Project notes")
			ui.Box().Label("Scope accent").Style(s.Width(10), s.Height(10), s.Background(s.Palette.Accent))
			nested.Scope(c).Children(func() {
				if !c.Theme().Dark || c.Theme().Accent != s.Hex("#adcbff") {
					panic("the nested Native scope did not override the surrounding palette")
				}
				openingPalette := inherited.Capture(c)
				inherited.Button(c, controls.ButtonOptions{Label: "Edit status"}).OnClick(func() {
					captured.Set(openingPalette)
					dialog.Set(true)
				})
			})
			if c.Theme() != active {
				panic("the nested Native scope changed its surrounding palette")
			}
		})
		sibling.Scope(c).Children(func() {
			if c.Theme().Dark || c.Theme().Accent != s.Hex("#ac2142") {
				panic("the sibling Native scope changed along with the first")
			}
		})
		ui.Themed(func() *ui.Theme {
			kit := captured.Get()
			return kit.Theme(c)
		}).Children(func() {
			inherited.Dialog(c, dialog, "Project status", func() {
				if c.Theme().Accent != s.Hex("#adcbff") {
					panic("the deferred Native dialog lost the opening scope's palette")
				}
				inherited.Button(c, controls.ButtonOptions{Label: "Save status"}).OnClick(func() {
					picked = true
					dialog.Set(false)
				})
			})
		})
		if c.Theme() != host {
			panic("the Native scopes changed the host palette")
		}
	}, 360, 280)
	click := func(label string) {
		if err := view.Click(label); err != nil {
			panic(err)
		}
	}
	hasAccent := func(accent string) bool {
		swatch, found := view.Find("Scope accent")
		if !found {
			return false
		}
		pixel := view.Image().RGBAAt(int(swatch.X+5), int(swatch.Y+5))
		want := s.Hex(accent)
		return pixel.R == want.R && pixel.G == want.G && pixel.B == want.B && pixel.A == want.A
	}
	click("Project notes")
	view.Key(0, ui.KeyEnd)
	view.Type(" title")
	light.Accent = "#077448"
	first.Set(controls.NewKit(light, false))
	view.Frame()
	if !view.Focused("Project notes") || note.Peek() != "Draft title" || !hasAccent(light.Accent) {
		panic(fmt.Sprintf("changing a Native scope's palette lost its editor or paint: text %q, focused %t, updated color %t",
			note.Peek(), view.Focused("Project notes"), hasAccent(light.Accent)))
	}
	view.Type("!")
	if note.Peek() != "Draft title!" {
		panic("editing did not resume at the previous Native caret")
	}
	view.Compose("中文", 2)
	light.Accent = "#1757c2"
	first.Set(controls.NewKit(light, false))
	view.Frame()
	if !editor.Composing() || note.Peek() != "Draft title!" || !hasAccent(light.Accent) {
		panic(fmt.Sprintf("changing the Native palette interrupted IME or paint: text %q, composing %t, updated color %t",
			note.Peek(), editor.Composing(), hasAccent(light.Accent)))
	}
	view.Type("中文")
	if editor.Composing() || note.Peek() != "Draft title!中文" {
		panic("the Native IME composition did not commit at the previous caret")
	}
	click("Edit status")
	click("Save status")
	if !picked || dialog.Peek() {
		panic("the deferred Native dialog could not dispatch a button press")
	}
	click("Edit status")
	view.Key(0, ui.KeyEscape)
	if dialog.Peek() || !view.Focused("Edit status") {
		panic("dismissing the deferred Native dialog did not return focus")
	}
}

func verifySelectionControls() {
	selected := ui.NewSignal(0)
	applied := 0
	a, b := ui.NewSignal(false), ui.NewSignal(false)
	view := ui.NewTester(func() {
		c := ui.Current()
		ui.Column().Children(func() {
			controls.BatchToolbar(c, controls.BatchToolbarOptions{
				SelectLabel: "Select all proofs", CountLabel: func() string { return fmt.Sprintf("%d proofs", selected.Get()) },
				ActionLabel: "Archive proofs", AllSelected: func() bool { return selected.Get() == 2 }, ActionDisabled: func() bool { return selected.Get() == 0 },
				OnSelect: func() { a.Set(true); b.Set(true); selected.Set(2) },
				OnAction: func() { applied++ },
			}, controls.BatchToolbarAppearance{})
			controls.SelectableRow(c, controls.RowSelection{
				Label: "Select first proof", TargetLabel: "First proof", Checked: a.Get, OnToggle: func() {
					a.Set(!a.Peek())
					if a.Peek() {
						selected.Set(selected.Peek() + 1)
					} else {
						selected.Set(selected.Peek() - 1)
					}
				},
			}, controls.SelectableRowAppearance{Gap: 7}, func() { ui.Text("Blue drawing").Style(s.Height(30)) })
			controls.SelectableRow(c, controls.RowSelection{
				Label: "Select second proof", TargetLabel: "Second proof", Checked: b.Get, Disabled: func() bool { return true },
				OnToggle: func() { panic("disabled row toggled") },
			}, controls.SelectableRowAppearance{Gap: 7}, func() { ui.Text("Red drawing").Style(s.Height(30)) })
		})
	}, 360, 160)
	if err := view.Click("Select first proof"); err != nil || !a.Peek() || selected.Peek() != 1 {
		panic(fmt.Sprintf("selection checkbox: checked=%t count=%d err=%v", a.Peek(), selected.Peek(), err))
	}
	if err := view.Click("First proof"); err != nil || a.Peek() || selected.Peek() != 0 {
		panic(fmt.Sprintf("selection row: checked=%t count=%d err=%v", a.Peek(), selected.Peek(), err))
	}
	if err := view.Click("Select all proofs"); err != nil || selected.Peek() != 2 {
		panic(fmt.Sprintf("select all: count=%d err=%v", selected.Peek(), err))
	}
	if info, ok := view.AccessByRole(ui.RoleToggleButton, "Select all proofs"); !ok || !info.Checked {
		panic("select-all has no checked accessibility state")
	}
	if err := view.Click("Archive proofs"); err != nil || applied != 1 {
		panic(fmt.Sprintf("archive: calls=%d err=%v", applied, err))
	}
	fmt.Println("Verified reusable Native row selection and batch toolbar")
}
