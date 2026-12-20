// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package controls

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func TestStyledTagSuggestionsKeepsLazyPaintAndRetainedRows(t *testing.T) {
	open, loaded := ui.NewSignal(false), ui.NewSignal(false)
	active := ui.NewSignal("")
	var list *ui.ListElement[string, string]
	var selected string
	reads, retries := 0, 0
	names := make([]string, 100)
	for i := range names {
		names[i] = fmt.Sprintf("Tag %03d", i)
	}
	view := ui.NewTester(func() {
		c := ui.Current()
		input := ui.TextInputBase(ui.NewSignal("tag:")).Label("Search").Style(style.Width(250))
		StyledTagSuggestions(c, input, open, SearchSuggestionsOptions{
			Label: "Tags", Names: func() []string {
				if !loaded.Get() {
					return nil
				}
				return names
			},
			Active: active, Status: func() string { return "Could not load tags" },
			Retry: func() string {
				if loaded.Get() {
					return ""
				}
				return "Try again"
			},
			OnRetry: func() { retries++; loaded.Set(true) },
			OnList:  func(current *ui.ListElement[string, string]) { list = current },
			OnSelect: func(name string) {
				selected = name
				open.Set(false)
			},
		}, TagSuggestionsStyle{
			Appearance: func() theme.TagSuggestionsAppearance {
				reads++
				label := theme.WidgetStyle{Size: 12, Font: "sans-serif", Opacity: 1}
				row := theme.WidgetStyle{Height: 32, Opacity: 1}
				option := label
				option.Height = row.Height
				return theme.TagSuggestionsAppearance{
					Panel: label, Heading: label, Count: label, Retry: label, Status: label,
					Row: row, Option: option, ActiveOption: option,
				}
			},
		})
	}, 340, 300)
	if reads != 0 {
		t.Fatal("a closed suggestion popup resolved its paint")
	}
	open.Set(true)
	view.Frame()
	if reads != 1 || list == nil || !view.HasText("Could not load tags") {
		t.Fatal("opening the popup did not resolve paint and show the empty state")
	}
	if err := view.Click("Try again"); err != nil || retries != 1 {
		t.Fatalf("retry did not load the results once: %v", err)
	}
	if !view.HasText("Tag 000") || view.HasText("Tag 099") || view.HasText("Could not load tags") {
		t.Fatal("loaded results did not replace the empty state with a virtualized list")
	}
	active.Set("Tag 099")
	list.ScrollTo(99, style.Center)
	view.Frame()
	last, found := view.AccessByRole(ui.RoleButton, "Tag 099")
	if !found || !last.Selected || reads != 1 {
		t.Fatal("the last row did not become selected without resolving paint again")
	}
	if err := view.Click("Tag 099"); err != nil || selected != "Tag 099" || open.Peek() {
		t.Fatalf("clicking the last row did not deliver the chosen tag: %v, %q", err, selected)
	}
}
