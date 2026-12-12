package uikit

import (
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

// TagPicker provides keyboard and text filtering in a compact toolbar.
func (k Kit) TagPicker(c *ui.Context, value *ui.Signal[string], label, placeholder string, choices []string, disabled bool) ui.Element {
	return k.combo(c, value, label, placeholder, choices, disabled, 27)
}

func (k Kit) TagToolbar(c *ui.Context, leading func(), actions []HeaderAction, trailing func()) {
	items := make([]patterns.ToolbarAction, len(actions))
	for i, a := range actions {
		items[i] = toolbarAction(a)
	}
	k.Toolbar().Navigation(c, leading, items, trailing)
}

func (k Kit) TagToolbarTitle(c *ui.Context, label string) {
	k.Toolbar().NavigationTitle(c, headerIcons["tag"], label)
}

type TagBatchToolbarOptions struct {
	SelectLabel, CountLabel, DeleteLabel        string
	AllSelected, SelectDisabled, DeleteDisabled bool
	OnSelect, OnDelete                          func()
}

// TagBatchToolbar preserves the tag manager's original entry point.
func (k Kit) TagBatchToolbar(c *ui.Context, options TagBatchToolbarOptions) {
	k.SelectionToolbar(c, controls.BatchToolbarOptions{
		SelectLabel: options.SelectLabel, CountLabel: func() string { return options.CountLabel }, ActionLabel: options.DeleteLabel,
		AllSelected:    func() bool { return options.AllSelected },
		SelectDisabled: func() bool { return options.SelectDisabled },
		ActionDisabled: func() bool { return options.DeleteDisabled },
		OnSelect:       options.OnSelect, OnAction: options.OnDelete,
	})
}

func (k Kit) SelectionToolbar(c *ui.Context, options controls.BatchToolbarOptions) {
	k.Toolbar().SelectionToolbar(c, options)
}

type TagHistorySelection struct {
	Label                    string
	Checked, Disabled, Focus func() bool
	OnToggle                 func()
	OnNavigate               func(ui.Key)
}

var tagSelectionCheck = icon("Check")

// TagHistoryEntry preserves the tagged history card composition for old callers.
func (k Kit) TagHistoryEntry(c *ui.Context, options HistoryCardOptions, selection *TagHistorySelection) ui.Element {
	if selection == nil {
		return k.InsetHistoryCard(c, options)
	}
	return k.SelectableHistoryCard(c, options, controls.RowSelection{
		Label: selection.Label, TargetLabel: options.Summary, Checked: selection.Checked, Disabled: selection.Disabled,
		Focus: selection.Focus, OnToggle: selection.OnToggle, OnNavigate: selection.OnNavigate,
	})
}

func (k Kit) InsetHistoryCard(c *ui.Context, options HistoryCardOptions) ui.Element {
	return k.InsetItemCard(c, k.historyItemCardOptions(c, options))
}

func (k Kit) InsetItemCard(c *ui.Context, options ItemCardOptions) ui.Element {
	style := k.style("tagHistoryEntry")
	options = insetItemCardOptions(c, options, style.Padding[1]+style.Padding[3])
	var card ui.Element
	ui.Column().Style(s.Width(s.Percent(100)), s.Padding(style.Padding[0], style.Padding[1:]...)).Children(func() {
		card = k.ItemCard(c, options).Style(s.Width(s.Percent(100)))
	})
	return card
}

func (k Kit) SelectableHistoryCard(c *ui.Context, options HistoryCardOptions, selection controls.RowSelection) ui.Element {
	return k.SelectableItemCard(c, k.historyItemCardOptions(c, options), selection)
}

func (k Kit) SelectableItemCard(c *ui.Context, options ItemCardOptions, selection controls.RowSelection) ui.Element {
	style := k.style("tagHistoryEntry")
	check := k.style("tagHistorySelection")
	options = insetItemCardOptions(c, options, style.Padding[1]+style.Padding[3]+check.Width+style.ColumnGap)
	options.ReadOnly, options.Activate, options.Actions = true, nil, nil
	var card ui.Element
	controls.SelectableRow(c, selection, controls.SelectableRowAppearance{
		CheckboxWidth: check.Width, Gap: style.ColumnGap, Padding: style.Padding,
		PaintCheckbox: func(box ui.Element, checked func() bool) {
			checkedStyle := k.style("tagHistorySelectionChecked")
			paint(box, k.animatePaint(box, check)).Style(s.Hover(s.BorderColor(styleColor(checkedStyle.Border))),
				widgetStatePaint(s.Checked, checkedStyle)).Children(func() {
				ui.Show(checked, func() {
					ui.Icon(tagSelectionCheck).Style(s.Width(11), s.Height(11), s.TextColor(styleColor(checkedStyle.Text))).PassThrough(true)
				})
			})
		},
	}, func() {
		card = ui.Column().Style(s.Width(s.Percent(100))).Children(func() {
			ui.Dynamic(func() {
				current := options
				current.Selected = selection.Checked != nil && selection.Checked()
				k.ItemCard(c, current).Style(s.Width(s.Percent(100)))
			})
		})
	})
	return card
}

func insetItemCardOptions(c *ui.Context, options ItemCardOptions, horizontal float32) ItemCardOptions {
	options.FlushHorizontal = true
	if options.Width <= 0 {
		options.Width = c.Size().Get().Width
	}
	options.Width -= horizontal
	return options
}

func (k Kit) TagToolbarButton(c *ui.Context, action HeaderAction) ui.Element {
	action.Run = nil
	return k.Toolbar().NavigationButton(c, toolbarAction(action))
}

type TagSearchVariant string

const (
	TagContentsSearch TagSearchVariant = "tagSearch"
	TagRailSearch     TagSearchVariant = "tagRailSearch"
	TagPickerSearch   TagSearchVariant = "tagPickerSearch"
)

type TagSearchOptions struct {
	Variant           TagSearchVariant
	Query             *ui.Signal[string]
	Label, ClearLabel string
	Disabled          bool
	OnKey             func(ui.TextKey) bool
}

func (k Kit) TagSearch(c *ui.Context, options TagSearchOptions) ui.Element {
	if input := k.tagSearch(c, options); input != nil {
		return input.Element
	}
	return ui.Element{}
}

func (k Kit) tagSearch(c *ui.Context, options TagSearchOptions) *ui.TextInputElement {
	placement := patterns.ContentSearch
	switch options.Variant {
	case TagRailSearch:
		placement = patterns.RailSearch
	case TagPickerSearch:
		placement = patterns.PopupSearch
	}
	return k.Toolbar().NavigationSearch(c, patterns.NavigationSearchOptions{
		Placement: placement, Query: options.Query, Label: options.Label, ClearLabel: options.ClearLabel, Disabled: options.Disabled, OnKey: options.OnKey,
	})
}

type TagChoice struct {
	ID, Label string
	Count     uint64
}

type TagNavigationOptions struct {
	Label, SearchLabel, CreateLabel, EmptyLabel string
	Selected                                    func() string
	Choices                                     []TagChoice
	OnChoose                                    func(string)
	OnCreate                                    func()
}

func (k Kit) TagNavigation(c *ui.Context, options TagNavigationOptions) (ui.Element, *ui.Signal[bool]) {
	choices := make([]patterns.PickerChoice, len(options.Choices))
	for index, item := range options.Choices {
		choices[index] = patterns.PickerChoice{ID: item.ID,
			PickerItem: patterns.PickerItem{Label: item.Label, Detail: strconv.FormatUint(item.Count, 10)}}
	}
	return k.LibraryPicker(c, LibraryPickerOptions{
		Label: options.Label, SearchLabel: options.SearchLabel, CreateLabel: options.CreateLabel, EmptyLabel: options.EmptyLabel,
		Selected: options.Selected, Choices: choices, OnChoose: options.OnChoose, OnCreate: options.OnCreate,
		Match: func(choice patterns.PickerChoice, query string) bool { return MatchesTagName(choice.Label, query) },
	})
}

type LibraryPickerOptions struct {
	Label, SearchLabel, CreateLabel, EmptyLabel string
	Selected                                    func() string
	Choices                                     []patterns.PickerChoice
	Match                                       func(patterns.PickerChoice, string) bool
	OnChoose                                    func(string)
	OnCreate                                    func()
}

func (k Kit) LibraryPicker(c *ui.Context, options LibraryPickerOptions) (ui.Element, *ui.Signal[bool]) {
	return k.Toolbar().NavigationPicker(c, patterns.NavigationPickerOptions{
		Icon: headerIcons["tag"], Label: options.Label, SearchLabel: options.SearchLabel, CreateLabel: options.CreateLabel, EmptyLabel: options.EmptyLabel,
		Selected: options.Selected, Choices: options.Choices, Match: options.Match, OnChoose: options.OnChoose, OnCreate: options.OnCreate,
	})
}

func (k Kit) TagRailChoice(c *ui.Context, choice TagChoice, selected, collapsed bool) ui.Element {
	return k.Toolbar().RailChoice(c, patterns.PickerItem{Label: choice.Label, Detail: strconv.FormatUint(choice.Count, 10)}, selected, collapsed)
}

func MatchesTagName(name, query string) bool {
	query, _ = strings.CutPrefix(strings.ToLower(strings.TrimSpace(query)), "tag:")
	return strings.Contains(strings.ToLower(name), strings.TrimSpace(query))
}
