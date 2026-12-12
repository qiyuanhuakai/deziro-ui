package patterns

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestAnchoredPickerKeyboardAndPointer(t *testing.T) {
	chosen := ""
	tester := ui.NewTester(func() {
		trigger := ui.Button("Choose application")
		AnchoredPicker(trigger, AnchoredPickerOptions{
			Label: "Filter applications", Selected: func() string { return "editor" },
			Choices: []PickerChoice{
				{ID: "browser", PickerItem: PickerItem{Label: "Browser"}},
				{ID: "editor", PickerItem: PickerItem{Label: "Editor"}},
			},
			Matches:  func(choice PickerChoice, query string) bool { return strings.Contains(choice.ID, query) },
			OnChoose: func(id string) { chosen = id },
		}, AnchoredPickerAppearance{
			Panel: func(panel ui.Element) { panel.Style(style.Width(220)) },
			Empty: func() { ui.Text("No applications") },
		})
	}, 360, 280)
	open := func() {
		t.Helper()
		if err := tester.Click("Choose application"); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
		if !tester.Focused("Filter applications") {
			t.Fatal("search query did not receive focus")
		}
	}
	open()
	tester.Key(0, ui.KeyEnter)
	if chosen != "editor" {
		t.Fatalf("initial selection = %q", chosen)
	}
	open()
	tester.Type("unknown")
	if _, ok := tester.Find("No applications"); !ok {
		t.Fatal("empty filter result was not shown")
	}
	tester.Key(0, ui.KeyEscape)
	if !tester.Focused("Choose application") {
		t.Fatal("closing the picker did not restore focus")
	}
	open()
	tester.Type("brow")
	tester.Frame()
	if err := tester.Click("Browser"); err != nil {
		t.Fatal(err)
	}
	if chosen != "browser" {
		t.Fatalf("clicked selection = %q", chosen)
	}
}

func TestNavigationPickerPointerActivatesRenderedChoice(t *testing.T) {
	chosen := ""
	calls := 0
	tester := ui.NewTester(func() {
		toolbar := &Toolbar{}
		ui.Row().Style(style.Width(style.Fill)).Children(func() {
			toolbar.NavigationPicker(ui.Current(), NavigationPickerOptions{
				Label: "Category", SearchLabel: "Filter categories",
				Selected: func() string { return "one" },
				Choices: []PickerChoice{
					{ID: "one", PickerItem: PickerItem{Label: "First"}},
					{ID: "two", PickerItem: PickerItem{Label: "Second", Detail: "123"}},
				},
				OnChoose: func(id string) { chosen = id; calls++ },
			})
		})
	}, 360, 380)
	if err := tester.Click("Category: First"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	row, found := tester.Find("Second")
	if !found || !tester.Focused("Filter categories") {
		t.Fatal("missing picker or search focus")
	}
	tester.MoveTo(row.Center())
	tester.ClickAt(row.Center())
	tester.Frame()
	if calls != 1 || chosen != "two" || !tester.Focused("Category: First") {
		t.Fatalf("click delivered %d selections of %q, expected one selection and trigger focus", calls, chosen)
	}
}
