// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package main

import (
	_ "embed"
	"reflect"
	"runtime"
	"strings"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/dui"
)

//go:embed stories.go
var exampleSource string

type example struct {
	group, id, title, description, target, variants string
	show                                            func(dui.Kit, string)
}

var examples = []example{
	{"Inputs", "knob", "Volume knob", "A custom control with a shared level, live value and mute switch.", "Volume", "hover pressed focus disabled", mixer},
	{"Inputs", "button", "Button", "Compare a primary action and a secondary reset button.", "Save changes", "hover pressed focus busy disabled invalid", button},
	{"Inputs", "field", "Text field", "A field with a label, helper text and validation states.", "Project name", "focus invalid readonly disabled", field},
	{"Inputs", "search", "Search field", "Edit or clear the current query.", "Search the library", "focus", search},
	{"Inputs", "select", "Select", "Choose one entry. Use Home and End to move through the list.", "Office", "hover focus disabled", choice},
	{"Inputs", "combobox", "Search select", "Filter a virtual list of ten thousand stations.", "Station", "disabled", longChoice},
	{"Inputs", "multi", "Multi-select", "Toggle several formats without closing the menu.", "Export formats", "disabled", multiple},
	{"Inputs", "number", "Number input", "Compare a stepped integer with an exact decimal editor.", "Size", "disabled", number},
	{"Inputs", "slider", "Slider", "Drag the thumb or adjust the value with the arrow keys.", "Exposure", "disabled", slider},
	{"Inputs", "toggle", "Switch & checkbox", "Both controls share a value.", "Sync changes", "off disabled", toggle},
	{"Inputs", "chip", "Tag & chip", "Toggle the filter or remove an independent tag.", "Design", "hover focus selected disabled", chip},
	{"Inputs", "color", "Color picker", "Select a color, adjust opacity or edit the hex value.", "Ink color", "", color},
	{"Data & layout", "card", "Card", "Click to select a reusable content surface.", "Ocean study", "hover pressed focus selected disabled", card},
	{"Data & layout", "table", "Data table", "Sort by a column header. Select a track to follow its key.", "Tracks", "", table},
	{"Data & layout", "tree", "Tree view", "Expand the collection with the arrow keys.", "Folders", "", tree},
	{"Data & layout", "outline", "Tree table", "Browse a hierarchy with sortable columns.", "Audio", "", outline},
	{"Data & layout", "grid", "Property grid", "Resize the preview to stack labels and editors.", "Track name", "focus", grid},
	{"Data & layout", "split", "Split pane", "Drag the divider or move it with the arrow keys.", "Divider", "", split},
	{"Data & layout", "separator", "Separator", "Compare a titled rule and a vertical divider.", "Today", "", divider},
	{"Navigation", "sidebar", "Sidebar", "A compact navigation list with a stable selection.", "Collection", "", side},
	{"Navigation", "breadcrumb", "Breadcrumb", "Only the ancestors are interactive.", "Path", "", crumb},
	{"Navigation", "commands", "Command palette", "Search by label or keyword, then press Enter.", "Run command", "open", commands},
	{"Overlays", "dialog", "Dialog", "Open a confirmation and dismiss it with Escape.", "Show dialog", "open", dialog},
	{"Overlays", "drawer", "Drawer", "Open a temporary settings panel on the right.", "Open inspector", "open", drawer},
	{"Overlays", "menu", "Menu", "Open the Share submenu with a pointer or the keyboard.", "Actions", "", menu},
	{"Overlays", "popover", "Popover", "A small settings panel anchored to a button.", "View options", "open", popover},
	{"Overlays", "tooltip", "Tooltip", "Hover over the action to see its keyboard shortcut.", "Synchronize", "hover", tooltip},
	{"Feedback", "alert", "Alert", "A page-level status with an inline action.", "Review", "invalid", alert},
	{"Feedback", "loading", "Spinner & skeleton", "A busy indicator with inert loading placeholders.", "Rendering", "", loading},
	{"Feedback", "empty", "Empty state", "An empty collection with a primary action.", "Add audio", "", empty},
}

func find(id string) *example {
	for i := range examples {
		if examples[i].id == id {
			return &examples[i]
		}
	}
	return nil
}
func (d example) matches(query string) bool {
	needle := strings.ToLower(d.group + " " + d.title + " " + d.id + " " + d.description)
	for _, word := range strings.Fields(strings.ToLower(query)) {
		if !strings.Contains(needle, word) {
			return false
		}
	}
	return true
}
func (d example) supports(state string) bool {
	return state == "live" || strings.Contains(" "+d.variants+" ", " "+state+" ") && !strings.Contains(state, " ") && state != ""
}

// Extract the body from the function actually bound by the catalog.
// Functions in stories.go are gofmt-formatted, with no top-level helpers.
func (d example) code(state string) string {
	name := runtime.FuncForPC(reflect.ValueOf(d.show).Pointer()).Name()
	name = name[strings.LastIndexByte(name, '.')+1:]
	_, tail, ok := strings.Cut(exampleSource, "func "+name+"(k dui.Kit, state string) {")
	if !ok {
		panic("deziro-explorer: missing example " + name)
	}
	body, _, ok := strings.Cut(tail, "\n}")
	if !ok {
		panic("deziro-explorer: incomplete example " + name)
	}
	body = strings.TrimPrefix(strings.ReplaceAll(body, "\n\t", "\n"), "\n")
	if strings.Contains(body, "state ==") || strings.Contains(body, "state !=") {
		body = "state := \"" + state + "\"\n" + body
	}
	return body + "\n"
}
