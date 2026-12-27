package main

import (
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/desktop"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/dui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/recipes"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/recipes/native"
)

func main() {
	verifyPackagedRecipes(recipes.Read)
	if !slices.Equal(recipes.IDs(), []string{"acrylic", "cove", "folio", "liquid-glass", "macos", "mica", "retro", "scifi"}) {
		panic("unexpected full preset set")
	}
	for _, id := range recipes.IDs() {
		for _, mode := range []string{"light", "dark"} {
			verifyProjectForm(id, mode)
			verifySystemPreedit(id, mode == "dark")
		}
	}
}

// Use the same public constructors and packaged preset resolver as a host.
func verifySystemPreedit(id string, dark bool) {
	kit, err := dui.New(dui.Options{Theme: id, Mode: dui.System, Resolve: native.Skin})
	if err != nil {
		panic(err)
	}
	value := ui.NewSignal("ab")
	v := ui.NewTester(func() { kit.Scope(func() { dui.Current().TextField(value, "Project") }) }, 300, 110)
	defer v.Close()
	v.SetDark(dark)
	if err := v.Focus("Project"); err != nil {
		panic(err)
	}
	v.Key(0, ui.KeyEnd)
	v.Key(0, ui.KeyLeft)
	v.Compose("ni", 2)
	client := v.TextInputState().Client
	v.SetDark(!dark)
	if client == nil || client != v.TextInputState().Client || !v.Focused("Project") || value.Peek() != "ab" {
		panic(id + ": preedit lost or committed early")
	}
	if r, ok := client.MarkedRange(); !ok || r != (ui.TextInputRange{Start: 1, End: 3}) {
		panic(id + ": missing middle preedit")
	}
	v.Type("你")
	if value.Peek() != "a你b" {
		panic(id + ": committed at the wrong insertion point")
	}
}

// The host owns navigation, disclosure and model state. No app or legacy kit.
func verifyProjectForm(id, mode string) {
	fail := func(reason string) { panic(id + "/" + mode + ": " + reason) }
	geometry, ok := native.Geometry(id, mode)
	if !ok || geometry.ToolSize <= 0 || geometry.SearchHeight <= 0 {
		fail("missing desktop geometry")
	}
	form := native.Desktop(id, mode, desktop.Options{}, nil).Form()
	verifyReportActions(form, fail)
	verifyReportShortcuts(form, fail)
	verifyReportQueue(form, fail)
	verifyReportToolbar(id, mode, fail)
	verifyReportNavigation(id, mode, fail)
	verifyReportCards(id, mode, fail)
	verifyReportViewer(id, mode, fail)
	verifyReportPicker(id, mode, fail)
	verifyReportDialog(id, mode, fail)
	verifyMathSymbols(id, mode, fail)
	verifyReportInputs(id, mode, fail)
	verifyReportSearch(id, mode, fail)
	expanded, enabled, locked := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	active := ui.NewSignal("files")
	choice := ui.NewSignal("list")
	const label = "Group by author"
	view := ui.NewTester(func() {
		c := ui.Current()
		ui.Column().Children(func() {
			form.Rail(c, "Project", active.Get, []patterns.FormSection{{ID: "files", Label: "Files"}, {ID: "reports", Label: "Reports"}}, active.Set)
			form.Section(c, "Display", expanded, nil, func() {
				form.Choices(c, "Report layout", choice.Get, []controls.RadioOption{
					{Value: "list", Label: "List"}, {Value: "grid", Label: "Grid"}, {Value: "chart", Label: "Chart", Disabled: true},
				}, true, locked.Get, choice.Set)
				form.ToggleField(c, patterns.FormRowOptions{Last: true}, enabled, label, "About grouping", "Group reports by author.", locked.Get)
			})
		})
	}, 420, 500)
	click := func(name string) {
		if err := view.Click(name); err != nil {
			fail(err.Error())
		}
		view.Advance(time.Second)
	}
	if view.HasText(label) {
		fail("collapsed content is visible")
	}
	click("Reports")
	if active.Peek() != "reports" || expanded.Peek() {
		fail("navigation changed unrelated state")
	}
	click("Display")
	click("Grid")
	if choice.Peek() != "grid" {
		fail("selection did not change")
	}
	if chart, ok := view.AccessByRole(ui.RoleToggleButton, "Chart"); !ok || !chart.Disabled {
		fail("disabled option is available")
	}
	click("About grouping")
	if enabled.Peek() || !view.HasText("Group reports by author.") {
		fail("help did not expand independently")
	}
	control, ok := view.AccessByRole(ui.RoleCheckBox, label)
	if !ok || control.Disabled || control.Offscreen || control.Checked {
		fail("unavailable toggle")
	}
	view.ClickAt(control.Bounds.Center())
	view.Advance(time.Second)
	if !enabled.Peek() {
		fail("toggle did not activate")
	}
	view.Key(0, ui.KeySpace)
	view.Advance(time.Second)
	if enabled.Peek() {
		fail("toggle did not accept keyboard input")
	}
	locked.Set(true)
	view.Advance(time.Second)
	if item, found := view.AccessByRole(ui.RoleToggleButton, "Grid"); !found || !item.Checked || !item.Disabled {
		fail("disabled group lost selection")
	}
	control, ok = view.AccessByRole(ui.RoleCheckBox, label)
	if !ok || !control.Disabled {
		fail("disabled state is missing")
	}
	view.ClickAt(control.Bounds.Center())
	if enabled.Peek() {
		fail("disabled toggle activated")
	}
	click("Display")
	if expanded.Peek() || view.HasText(label) {
		fail("disclosure did not close")
	}
}

// Exercise the composable actions with a report designer. All mutations stay
// in the host, including removal of a saved layout and the selected file.
func verifyReportActions(form *patterns.Form, fail func(string)) {
	selected := ui.NewSignal("table")
	saved := ui.NewSignal(true)
	locked := ui.NewSignal(false)
	filename := ui.NewSignal("ledger.csv")
	expanded := ui.NewSignal(false)
	calls := []string{}
	record := func(name string) func() { return func() { calls = append(calls, name) } }
	symbol := controls.Glyph("Download")
	if symbol == nil || controls.Glyph("NoSuchArtwork") != nil {
		fail("bundled artwork lookup failed")
	}
	view := ui.NewTester(func() {
		c := ui.Current()
		ui.Column().Children(func() {
			form.ChoiceLibrary(c, func() float32 { return 340 }, patterns.ChoiceLibraryOptions{
				Label: "Layout", DefaultLabel: "Standard", CustomLabel: "Personal", Active: selected.Get,
				Defaults: []controls.RadioOption{{Value: "table", Label: "Table"}},
				Custom: func() []controls.RadioOption {
					if !saved.Get() {
						return nil
					}
					return []controls.RadioOption{{Value: "mail", Label: "Mailing list"}}
				},
				OnChange: selected.Set, Disabled: locked.Get, AddLabel: "New layout", ShareLabel: "Share layout", RemoveLabel: "Delete layout",
				OnAdd: record("new"), OnShare: record("share"), OnRemove: func() { saved.Set(false); selected.Set("table") },
			})
			form.FileChoice(c, patterns.FileChoiceOptions{Label: "Source", Filename: filename.Get, ChooseLabel: "Browse", ClearLabel: "Detach", Disabled: locked.Get, OnChoose: record("browse"), OnClear: func() { filename.Set("") }}, func() { ui.Text("Source options") })
			form.Disclosure(c, "Output", expanded, func() {
				form.Readout(c, "Destination", func() string { return "report.pdf" }, func() { form.Action(c, "Inspect", nil, false).OnClick(record("inspect")) })
				form.CommandRow(c, "Actions", "", []patterns.FormCommand{{Label: "Build", Icon: symbol, Run: record("build")}})
			})
			form.Footer(c, "Report designer", false, []patterns.FormCommand{{Label: "Print", Run: record("print")}}, []patterns.FormCommand{{Label: "Manual", Run: record("manual")}})
		})
	}, 380, 780)
	click := func(label string) {
		if err := view.Click(label); err != nil {
			fail(err.Error())
		}
		view.Advance(time.Second)
	}
	if view.HasText("Share layout") || view.HasText("report.pdf") {
		fail("inactive actions visible")
	}
	click("Mailing list")
	if selected.Peek() != "mail" {
		fail("choice was not committed")
	}
	click("Share layout")
	locked.Set(true)
	view.Advance(time.Second)
	for _, label := range []string{"Browse", "Detach", "New layout", "Delete layout"} {
		button, ok := view.AccessByRole(ui.RoleButton, label)
		if !ok || !button.Disabled {
			fail("expected disabled " + label)
		}
	}
	locked.Set(false)
	view.Advance(time.Second)
	click("Delete layout")
	click("Detach")
	if view.HasText("Mailing list") || view.HasText("Source options") || view.HasText("ledger.csv") {
		fail("removed choice or file remained visible")
	}
	click("Output")
	click("Inspect")
	click("Build")
	click("Print")
	click("Manual")
	if !slices.Equal(calls, []string{"share", "inspect", "build", "print", "manual"}) {
		fail("host actions were not routed exactly once")
	}
}

// The report editor permits unbinding the final shortcut. It persists canonical
// values even when the preview formats modifiers for a different platform.
func verifyReportShortcuts(form *patterns.Form, fail func(string)) {
	keys := form.Shortcuts("windows")
	const chord = "Super+Shift+P"
	if keys.Label(chord) != "Win+Shift+P" || form.Shortcuts("linux").Label("Win+P") != "Super+P" {
		fail("shortcut platform aliases")
	}
	values := ui.NewSignalFunc([]string{chord}, slices.Equal)
	locked, recording := ui.NewSignal(true), ui.NewSignal(false)
	removed := ""
	view := ui.NewTester(func() {
		c := ui.Current()
		keys.ListEditor(c, "Print report", func() {
			keys.Binding(c, patterns.ShortcutBindingOptions{Label: "Assign", Placeholder: "Press keys", Value: func() string { return chord }, Recording: recording.Get}).OnClick(func() { recording.Set(true) })
		}, func() {
			keys.List(c, patterns.ShortcutListOptions{ReadValues: values.Get, Placeholder: "Unset", RemoveLabel: "Forget", DisabledWhen: locked.Get, OnRemove: func(value string) { removed += value; values.Set(nil) }})
		})
	}, 420, 300)
	const forget = "Forget Win+Shift+P"
	if err := view.Click(forget); err != nil || removed != "" {
		fail("locked shortcut removal")
	}
	locked.Set(false)
	view.Advance(time.Second)
	if err := view.Click(forget); err != nil || removed != chord {
		fail("shortcut removal changed the stored chord or ran more than once")
	}
	view.Advance(time.Second)
	if _, visible := view.Find(forget); visible {
		fail("stale shortcut action")
	}
	if err := view.Click("Assign"); err != nil || !recording.Peek() {
		fail("could not start shortcut recording")
	}
	view.Advance(time.Second)
	if button, ok := view.AccessByRole(ui.RoleButton, "Assign"); !ok || button.Description != "Press keys" {
		fail("recorder did not announce its state")
	}
}

func verifyReportQueue(form *patterns.Form, fail func(string)) {
	open, busy, duplex := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	notes := ui.NewSignal("Front desk")
	var calls []string
	view := ui.NewTester(func() {
		c := ui.Current()
		ui.Column().Children(func() {
			count := 1
			form.ListHeading(c, "Print queue", &count)
			form.CardGrid(c, 1, func() {
				form.InformationCard(c, patterns.InformationCardOptions{
					Title: "Monthly report", Detail: "Floor 2", Description: "Paper", Metadata: []string{"4 sheets"},
					Actions: func() {
						form.InlineConfirmation(c, controls.InlineConfirmationOptions{
							Open: open.Get, Label: "Queue action", Prompt: "Cancel this job?", TriggerLabel: "Cancel job", OnRequest: func() { open.Set(true) },
							DialogActionsOptions: controls.DialogActionsOptions{
								Busy: busy.Get, CancelLabel: "Keep", ConfirmLabel: "Stop",
								OnCancel:  func() { calls = append(calls, "keep"); open.Set(false) },
								OnConfirm: func() { calls = append(calls, "stop"); open.Set(false) },
							},
						})
					},
				})
			})
			form.SwitchGroup(c, controls.SwitchGroupOptions{Options: []controls.SwitchOption{{ID: "duplex", Label: "Both sides", Checked: duplex}}})
			form.ResizableTextArea(c, notes, controls.FieldOptions{Label: "Delivery notes"}, patterns.FullWidthTextArea)
			form.ValuePair(c, "Printer", "Press A")
			form.Progress(c, patterns.ProgressOptions{Label: "Pages", Amount: "50%", Status: "Printing", Fraction: 0.5, Note: "Two sheets left"})
			form.Commands(c, func() {
				form.Command(c, nil, "Pause printing", false).OnClick(func() { calls = append(calls, "pause") })
			})
		})
	}, 420, 800)
	click := func(label string) {
		if err := view.Click(label); err != nil {
			fail(err.Error())
		}
		view.Advance(time.Second)
	}
	click("Cancel job")
	busy.Set(true)
	view.Advance(time.Second)
	click("Stop")
	if !open.Peek() || len(calls) != 0 {
		fail("busy confirmation accepted")
	}
	busy.Set(false)
	view.Advance(time.Second)
	click("Keep")
	click("Both sides")
	click("Pause printing")
	click("Cancel job")
	click("Stop")
	if open.Peek() || !duplex.Peek() || notes.Peek() != "Front desk" || !slices.Equal(calls, []string{"keep", "pause", "stop"}) {
		fail("queue actions or field state")
	}
}

// An external state change must not disturb a search that is composing text.
func verifyReportToolbar(id, mode string, fail func(string)) {
	toolbar := patterns.NewToolbar(native.Toolbar(id, mode), "", nil)
	pinned, locked := ui.NewSignal(false), ui.NewSignal(true)
	query, filter, folder := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("Archive")
	builds, calls := 0, 0
	composing := false
	view := ui.NewTester(func() {
		c := ui.Current()
		toolbar.Header(c, func() patterns.ToolbarOptions {
			return patterns.ToolbarOptions{
				Title: "Reports", Draggable: true,
				Leading: &patterns.ToolbarAction{Icon: controls.Glyph("ChevronLeft"), Label: "Previous report", Disabled: true, Run: func() { fail("disabled navigation fired") }},
				Actions: []patterns.ToolbarAction{{Icon: controls.Glyph("Pin"), Label: "Bookmark", Active: pinned.Get(), Run: func() { calls++; pinned.Set(!pinned.Peek()) }}},
			}
		}, func() {
			builds++
			toolbar.Search(c, query, controls.SearchFieldOptions{Label: "Find report", Placeholder: "Title", OnEdit: func(active bool) { composing = active }}, filter, []controls.FilterOption{{ID: "annual", Label: "Annual"}, {ID: "monthly", Label: "Monthly"}})
		})
		toolbar.WindowContent(c, func() {
			toolbar.NavigationSearch(c, patterns.NavigationSearchOptions{Query: folder, Label: "Folder", ClearLabel: "Clear folder", DisabledWhen: locked.Get})
		})
	}, 410, 440)
	click := func(name string) {
		if err := view.Click(name); err != nil {
			fail(err.Error())
		}
		view.Advance(time.Second)
	}
	click("Find report")
	view.Compose("bao", 3)
	pinned.Set(true)
	view.Advance(time.Second)
	if !composing || !view.Focused("Find report") || builds != 1 {
		fail("toolbar state interrupted search composition")
	}
	view.Type("报告")
	if composing || query.Peek() != "报告" {
		fail("composed report title did not commit")
	}
	click("Previous report")
	click("Bookmark")
	click("Monthly")
	if builds != 1 || calls != 1 || pinned.Peek() || filter.Peek() != "monthly" || query.Peek() != "报告" {
		fail("toolbar lost controlled state or repeated an action")
	}
	if _, visible := view.Find("Clear folder"); visible {
		fail("locked folder offers a clear action")
	}
	locked.Set(false)
	view.Advance(time.Second)
	click("Clear folder")
	if !view.Focused("Folder") || folder.Peek() != "" {
		fail("clearing a folder did not return focus")
	}
	view.Type("Drafts")
	if folder.Peek() != "Drafts" {
		fail("search did not accept text after clearing")
	}
}

func verifyReportNavigation(id, mode string, fail func(string)) {
	toolbar := patterns.NewToolbar(native.Toolbar(id, mode), "", nil)
	active := ui.NewSignal("north")
	var open *ui.Signal[bool]
	var menu controls.MenuState
	selected, run := 0, 0
	view := ui.NewTester(func() {
		c := ui.Current()
		toolbar.Navigation(c, func() {
			_, open = toolbar.NavigationPicker(c, patterns.NavigationPickerOptions{
				Label: "Office", SearchLabel: "Find office", EmptyLabel: "No offices", Selected: active.Get,
				Choices: []patterns.PickerChoice{
					{ID: "north", PickerItem: patterns.PickerItem{Label: "North", Detail: "2"}},
					{ID: "south", PickerItem: patterns.PickerItem{Label: "South", Detail: "17"}},
				},
				Match:    func(item patterns.PickerChoice, q string) bool { return strings.Contains(item.Label, q) },
				OnChoose: func(id string) { selected++; active.Set(id) },
			})
		}, nil, func() {
			toolbar.NavigationMenu(c, &menu, patterns.ToolbarAction{Icon: controls.Glyph("Ellipsis"), Label: "Office actions"}, func() []controls.ContextAction {
				return []controls.ContextAction{{Label: "Export report", Run: func() { run++ }}}
			})
		})
	}, 410, 440)
	click := func(label string) {
		if err := view.Click(label); err != nil {
			fail(err.Error())
		}
		view.Advance(time.Second)
	}
	click("Office: North")
	if !open.Peek() || !view.Focused("Find office") {
		fail("office filter did not take focus")
	}
	view.Type("Sou")
	view.Advance(time.Second)
	view.Key(0, ui.KeyEnter)
	view.Advance(time.Second)
	if open.Peek() || active.Peek() != "south" || selected != 1 {
		fail("office filter did not select the matching office once")
	}
	click("Office actions")
	if !menu.Active() {
		fail("office menu did not open")
	}
	click("Export report")
	if menu.Active() || run != 1 {
		fail("office action did not close the menu or ran more than once")
	}
}

func verifyReportCards(id, mode string, fail func(string)) {
	look := native.Cards(id, mode)
	actions := native.CardActions(id, mode)
	cards := patterns.NewCards(look, patterns.CardHost{})
	keyboard, expanded := ui.NewSignal(false), ui.NewSignal(false)
	exported, opened := 0, 0
	view := ui.NewTester(func() {
		c := ui.Current()
		cards.ItemCard(c, patterns.ContentCardOptions{
			Heading: "Finance", Detail: "Draft", Summary: "Quarterly report", Match: "report",
			MetaTrailing: func() { cards.ItemCardStatus(c, "Ready", patterns.ItemStatusPositive) },
			Details: func() {
				cards.ItemCardTextDetails(c, patterns.ItemCardTextDetailsOptions{
					Label: "Summary", TriggerLabel: "Show summary", Text: "Net revenue", Expanded: expanded.Get,
					OnToggle: func() { expanded.Set(!expanded.Peek()) },
				})
			},
			Activate: func() { opened++ },
		})
		cards.ItemCard(c, patterns.ContentCardOptions{
			Compact: true, Selected: true, Summary: "Annual report", Activate: func() { opened++ },
			Actions: patterns.StyledCardCommands(c, []patterns.ToolbarAction{
				{Icon: controls.Glyph("ExternalLink"), Label: "Export annual", Run: func() { exported++ }},
			}, &actions, "", keyboard.Get),
		})
	}, 460, 500)
	if _, ok := view.AccessNamed("Export annual"); ok {
		fail("hidden compact command was exposed")
	}
	if err := view.Click("Show summary"); err != nil {
		fail(err.Error())
	}
	view.Advance(time.Second)
	if _, ok := view.Find("Net revenue"); !ok || !expanded.Peek() || opened != 0 {
		fail("details did not expand independently")
	}
	keyboard.Set(true)
	view.Advance(time.Second)
	if b, ok := view.AccessNamed("Export annual"); !ok || b.Disabled {
		fail("keyboard selection did not expose the compact command")
	}
	if err := view.Click("Export annual"); err != nil {
		fail(err.Error())
	}
	if exported != 1 || opened != 0 {
		fail("compact action failed or activated its card")
	}
}

func verifyReportViewer(id, mode string, fail func(string)) {
	look := native.Viewer(id, mode)
	if look.Frame != native.FloatingPanel(id, mode) {
		fail("viewer edges differ from panel edges")
	}
	if look.ButtonHover == nil {
		fail("missing hover appearance")
	}
	width := look.ButtonHover.Width
	look.ButtonHover.Width++
	if native.Viewer(id, mode).ButtonHover.Width != width {
		fail("viewer mutated another host")
	}
	look.ButtonHover.Width = width
	viewer := controls.NewViewer(look, "")
	viewer.Icon = func(string) *ui.SVG { return controls.Glyph("ExternalLink") }
	cards := patterns.NewCards(native.Cards(id, mode), patterns.CardHost{})
	opacity := ui.NewSignal(63.0)
	busy := ui.NewSignal(true)
	var viewport controls.ImageViewport
	calls := 0
	v := ui.NewTester(func() {
		c := ui.Current()
		controls.FloatingPanelShade(c, look.Frame, func() style.Color { return c.Theme().Surface }, 8, 4).Children(func() {
			viewer.Toolbar(c, controls.ViewerToolbarOptions{
				Title: "Report", OpacityLabel: "Opacity", Opacity: opacity,
				Actions: []controls.ViewerToolbarAction{{Icon: "export", Label: "Export PDF", DisabledWhen: busy.Get, Run: func() { calls++ }}},
				Zoom:    viewport.Magnification(controls.ViewerZoomLabels{In: "Larger", Out: "Smaller", Fit: "Fit page", Actual: "Actual", FitLabel: "Fit"}),
			})
			cards.AttachmentGallery(c, []patterns.PreviewAttachment{{Name: "chart.png"}, {Name: "summary.pdf"}}, patterns.AttachmentGalleryOptions{Width: 302, Label: "Appendix"})
		})
	}, 320, 360)
	if _, ok := v.Find("summary.pdf"); !ok {
		fail("file gallery lost the document")
	}
	_ = v.Click("Export PDF")
	if calls != 0 {
		fail("busy action ran")
	}
	if err := v.Click("Larger"); err != nil {
		fail(err.Error())
	}
	busy.Set(false)
	v.Frame()
	if err := v.Focus("Opacity"); err != nil {
		fail(err.Error())
	}
	v.Key(0, ui.KeyRight)
	v.Frame()
	if scale, fit := viewport.Zoom(); fit || scale != 1.25 || opacity.Peek() != 64 || !v.Focused("Opacity") {
		fail("opacity changed zoom or lost keyboard focus")
	}
	if err := v.Click("Export PDF"); err != nil || calls != 1 {
		fail("export command did not fire once")
	}
}

func verifyReportPicker(id, mode string, fail func(string)) {
	query := ui.NewSignal("")
	refreshes := 0
	tokens := theme.Select(mode)
	picker := patterns.NewPickerSurface(native.Picker(id, mode), tokens, "", nil)
	view := ui.NewTester(func() {
		c := ui.Current()
		picker.Panel(c, style.Hex(tokens.Background), 12, 8).Children(func() {
			picker.Query(c, query, "Find reports")
			picker.Action(c, "Refresh reports").OnClick(func() { refreshes++ })
		})
	}, 360, 180)
	view.Frame()
	if view.Focused("Find reports") {
		fail("picker grabbed focus")
	}
	if err := view.Click("Find reports"); err != nil {
		fail(err.Error())
	}
	view.Type("April")
	if err := view.Click("Refresh reports"); err != nil {
		fail(err.Error())
	}
	if refreshes != 1 || query.Peek() != "April" {
		fail("picker refresh changed the query or missed a command")
	}
}

func verifyReportDialog(id, mode string, fail func(string)) {
	dialogs := patterns.NewDialogs(native.Dialog(id, mode), native.ScrollDialog(id, mode), "", nil)
	open, busy := ui.NewSignal(false), ui.NewSignal(false)
	exports := 0
	view := ui.NewTester(func() {
		c := ui.Current()
		dialogs.Button(c, controls.CommandOptions{Label: "Export report"}).OnClick(func() { open.Set(true) })
		dialogs.Confirmation(c, open, patterns.ConfirmationOptions{
			DialogViewOptions: patterns.DialogViewOptions{Title: "Replace report", Layout: patterns.ConfirmationDialog, Busy: busy.Get},
			Message:           "Overwrite last month’s report?", CancelLabel: "Keep", ConfirmLabel: "Overwrite",
			Confirm: func() { exports++; busy.Set(true) },
		})
	}, 520, 360)
	if err := view.Focus("Export report"); err != nil {
		fail(err.Error())
	}
	view.Key(0, ui.KeyEnter)
	view.Frame()
	if !view.Focused("Keep") {
		fail("confirmation did not start on the safe action")
	}
	if err := view.Click("Overwrite"); err != nil {
		fail(err.Error())
	}
	view.Frame()
	view.Key(0, ui.KeyEscape)
	if exports != 1 || !open.Peek() {
		fail("busy export lost its dialog")
	}
	busy.Set(false)
	view.Frame()
	view.Key(0, ui.KeyEscape)
	view.Frame()
	if open.Peek() || !view.Focused("Export report") {
		fail("dialog did not restore its opener")
	}
}

func verifyMathSymbols(id, mode string, fail func(string)) {
	choices := patterns.NewCharacters(native.Characters(id, mode), "", nil)
	selected := ""
	removed := 0
	view := ui.NewTester(func() {
		c := ui.Current()
		ui.Column().Children(func() {
			choices.CharacterGrid(c, "Math symbols", []patterns.CharacterChoice{
				{Value: "∑", Name: "Sum"},
				{Value: "∮", Name: "Contour", Preview: &patterns.CharacterPreview{Code: "U+222E"}},
			}, 280, nil, func(value string) { selected = value })
			choices.FavoriteTile(c, patterns.FavoriteOptions{Name: "Saved formula", RemoveLabel: "Remove formula", Width: 80,
				Preview: func() { ui.Text("A + B").PassThrough(true) }, OnChoose: func() { selected = "A + B" }, OnRemove: func() { removed++ }})
		})
	}, 300, 280)
	if err := view.Click("∮"); err != nil {
		fail(err.Error())
	}
	if selected != "∮" {
		fail("alternate glyph preview replaced the character value")
	}
	if err := view.Focus("Saved formula"); err != nil {
		fail(err.Error())
	}
	view.Key(ui.Shift, ui.KeyF10)
	view.Frame()
	if err := view.Click("Remove formula"); err != nil {
		fail(err.Error())
	}
	if removed != 1 || selected != "∮" {
		fail("favorite removal selected a formula or repeated")
	}
}

func verifyReportInputs(id, mode string, fail func(string)) {
	fields := patterns.NewInputs(native.Inputs(id, mode), "", nil)
	choice, name, checked := ui.NewSignal(""), ui.NewSignal("April"), ui.NewSignal(false)
	commits := 0
	view := ui.NewTester(func() {
		c := ui.Current()
		ui.Column().Style(style.Width(280), style.Gap(8)).Children(func() {
			fields.TextField(c, name, "Report name")
			fields.Checkbox(c, checked, "Include charts")
			fields.SearchSelect(c, patterns.SearchSelectOptions{
				Label: "Region", Value: choice, NoMatches: "No matching region",
				Choices:  []patterns.SelectOption{{Value: "", Label: "All regions"}, {Value: "east", Label: "Office"}, {Value: "west", Label: "Office"}},
				OnChange: func(string) { commits++ },
			})
		})
	}, 320, 380)
	click := func(label string) {
		if err := view.Click(label); err != nil {
			fail(err.Error())
		}
	}
	click("Include charts")
	click("Region")
	view.Type("west")
	if choice.Peek() != "" || commits != 0 {
		fail("typing committed a region")
	}
	click("Office")
	if choice.Peek() != "west" || commits != 1 || !checked.Peek() || name.Peek() != "April" {
		fail("same-name option lost its identity or changed another input")
	}
}

func verifyReportSearch(id, mode string, fail func(string)) {
	tools := patterns.NewSearchTools(native.SearchTools(id, mode), "", nil)
	feedback := patterns.NewFeedback(native.Feedback(id, mode), "", nil)
	query, method := ui.NewSignal("March"), ui.NewSignal("subject")
	visible := ui.NewSignal(true)
	view := ui.NewTester(func() {
		c := ui.Current()
		tools.SearchBar(c, patterns.SearchOptions{
			Query: query, Mode: method, Modes: []patterns.SearchMode{{ID: "subject", Label: "Subject"}, {ID: "author", Label: "Author"}},
			Label: "Query", ClearLabel: "Clear report search", Results: 2,
		}, func(count int) string {
			if count != 2 {
				fail("incorrect result count")
			}
			return "Two reports"
		})
		ui.Show(visible, func() {
			feedback.ProgressToast(c, "Export failed", 0, "error", "Dismiss export", func() { visible.Set(false) })
		})
	}, 640, 350)
	if !view.HasText("Two reports") || view.Click("Dismiss export") != nil || visible.Peek() {
		fail("missing result count or export dismissal")
	}
	if view.Click("Author") != nil || method.Peek() != "author" || query.Peek() != "March" {
		fail("changing the query field changed the query")
	}
	if view.Click("Clear report search") != nil || query.Peek() != "" || method.Peek() != "author" {
		fail("clearing the query changed the search method")
	}
}
