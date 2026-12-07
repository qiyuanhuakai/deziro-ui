package uikit

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

// TagPicker provides keyboard and text filtering in a compact toolbar.
func (k Kit) TagPicker(c *ui.Context, value *string, label, placeholder string, choices []string, disabled bool) (ui.Element, bool) {
	return k.combo(c, value, label, placeholder, choices, disabled, 27)
}

func (k Kit) TagToolbar(c *ui.Context, leading func(), actions []HeaderAction, trailing func()) {
	row := k.style("tagToolbar")
	paint(ui.Row(c).FillWidth().MinHeight(row.Height).Gap(row.ColumnGap).AlignItems(ui.Center), row).Children(func() {
		leading()
		for _, action := range actions {
			button := k.TagToolbarButton(c, action)
			if action.Run != nil && button.Clicked() {
				action.Run()
			}
		}
		if trailing != nil {
			trailing()
		}
	})
}

// TagToolbarTitle shows the current tag in the wide layout, where the rail owns selection.
func (k Kit) TagToolbarTitle(c *ui.Context, label string) {
	style, iconStyle := k.style("tagToolbarTitle"), k.style("tagToolbarTitleIcon")
	ui.Row(c).Grow(1).MinWidth(0).Gap(5).AlignItems(ui.Center).Tooltip(label).Children(func() {
		ui.Icon(c, headerIcons["tag"]).Size(iconStyle.Width, iconStyle.Height).
			TextColor(styleColor(iconStyle.Text)).Shrink(0).PassThrough()
		text(c, label, style).MinWidth(0).Shrink(1).SingleLine().PassThrough()
	})
}

type TagBatchToolbarOptions struct {
	SelectLabel, CountLabel, DeleteLabel        string
	AllSelected, SelectDisabled, DeleteDisabled bool
	OnSelect, OnDelete                          func()
}

// TagBatchToolbar preserves the tag manager's original entry point.
func (k Kit) TagBatchToolbar(c *ui.Context, options TagBatchToolbarOptions) {
	k.SelectionToolbar(c, controls.BatchToolbarOptions{
		SelectLabel: options.SelectLabel, CountLabel: options.CountLabel, ActionLabel: options.DeleteLabel,
		AllSelected: options.AllSelected, SelectDisabled: options.SelectDisabled, ActionDisabled: options.DeleteDisabled,
		OnSelect: options.OnSelect, OnAction: options.OnDelete,
	})
}

func (k Kit) SelectionToolbar(c *ui.Context, options controls.BatchToolbarOptions) {
	style := k.style("tagBatchToolbar")
	controls.BatchToolbar(c, options, controls.BatchToolbarAppearance{
		Container: func(row ui.Element) { paint(row.GapX(style.ColumnGap).GapY(style.RowGap), style) },
		Select: func(button ui.Element, options controls.BatchToolbarOptions) {
			k.paintBatchButton(c, button, "tagBatchSelect", options.SelectLabel, options.AllSelected, options.SelectDisabled)
		},
		Count: func(count ui.Element) { styledText(count, k.style("tagBatchCount")) },
		Action: func(button ui.Element, options controls.BatchToolbarOptions) {
			k.paintBatchButton(c, button, "tagBatchDelete", options.ActionLabel, false, options.ActionDisabled)
		},
	})
}

type TagHistorySelection struct {
	Label                    string
	Checked, Disabled, Focus bool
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
		Label: selection.Label, TargetLabel: options.Summary, Checked: selection.Checked,
		Disabled: selection.Disabled, Focus: selection.Focus, OnToggle: selection.OnToggle, OnNavigate: selection.OnNavigate,
	})
}

func (k Kit) InsetHistoryCard(c *ui.Context, options HistoryCardOptions) ui.Element {
	return k.InsetItemCard(c, k.historyItemCardOptions(c, options))
}

func (k Kit) InsetItemCard(c *ui.Context, options ItemCardOptions) ui.Element {
	style := k.style("tagHistoryEntry")
	options = insetItemCardOptions(c, options, style.Padding[1]+style.Padding[3])
	var card ui.Element
	ui.Column(c).FillWidth().Padding(style.Padding[:]...).Children(func() {
		card = k.ItemCard(c, options).FillWidth()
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
	options.Selected, options.ReadOnly, options.Activate, options.Actions = selection.Checked, true, nil, nil
	var card ui.Element
	controls.SelectableRow(c, selection, controls.SelectableRowAppearance{
		CheckboxWidth: check.Width, Gap: style.ColumnGap, Padding: style.Padding,
		PaintCheckbox: func(box ui.Element, checked bool) {
			face := check
			checkedStyle := k.style("tagHistorySelectionChecked")
			if checked {
				face = checkedStyle
			} else if box.Hovered() {
				face.Border = checkedStyle.Border
			}
			paint(box, k.animatePaint(box, face)).Children(func() {
				if checked {
					ui.Icon(c, tagSelectionCheck).Size(11, 11).TextColor(styleColor(face.Text)).PassThrough()
				}
			})
		},
	}, func() { card = k.ItemCard(c, options).FillWidth() })
	return card
}

func insetItemCardOptions(c *ui.Context, options ItemCardOptions, horizontal float32) ItemCardOptions {
	options.FlushHorizontal = true
	if options.Width <= 0 {
		options.Width, _ = c.Size()
	}
	options.Width -= horizontal
	return options
}

func (k Kit) paintBatchButton(c *ui.Context, button ui.Element, widget, label string, selected, disabled bool) {
	style := k.style(widget)
	button.Height(style.Height).Shrink(0).Selected(selected).Disabled(disabled).Center().FocusRing(true).
		Cursor(actionCursor(disabled))
	paint(button, k.interactive(c, button, style, false)).Children(func() {
		text(c, label, style).SingleLine().PassThrough()
	})
}

func (k Kit) TagToolbarButton(c *ui.Context, action HeaderAction) ui.Element {
	style := k.style("tagToolbarButton")
	if action.Active {
		style = k.style("tagToolbarButtonActive")
	}
	button := ui.ButtonBase(c).Label(action.Label).Tooltip(action.Label).Size(style.Width, style.Height).
		Selected(action.Active).Center().Shrink(0).Disabled(action.Disabled).FocusRing(true).
		Translate(style.TranslateX, style.TranslateY).Cursor(actionCursor(action.Disabled))
	paint(button, k.interactive(c, button, style, action.Active)).Children(func() {
		if symbol := headerIcons[action.Icon]; symbol != nil {
			ui.Icon(c, symbol).Size(14, 14).TextColor(styleColor(style.Text)).PassThrough()
		}
	})
	return button
}

type TagSearchVariant string

const (
	TagContentsSearch TagSearchVariant = "tagSearch"
	TagRailSearch     TagSearchVariant = "tagRailSearch"
	TagPickerSearch   TagSearchVariant = "tagPickerSearch"
)

type TagSearchOptions struct {
	Variant           TagSearchVariant
	Query             *string
	Label, ClearLabel string
	Disabled          bool
	OnKey             func(ui.TextKey) bool
}

func (k Kit) TagSearch(c *ui.Context, options TagSearchOptions) ui.Element {
	if options.Query == nil {
		return ui.Element{}
	}
	var input ui.Element
	container := ui.Column(c).FillWidth().MinWidth(0)
	if options.Variant == TagContentsSearch || options.Variant == "" {
		options.Variant = TagContentsSearch
		container.Padding(2, 7, 6, 3)
	}
	container.Children(func() {
		input = k.searchField(c, HeaderOptions{
			Query: options.Query, Placeholder: options.Label, OnQueryKey: options.OnKey,
			QueryPopup: func(field ui.Element) {
				if options.Disabled || options.ClearLabel == "" || *options.Query == "" {
					return
				}
				style := k.style("tagSearchClear")
				button := ui.ButtonBase(c).Absolute().Right(4).Top(4).Size(style.Width, style.Height).
					Label(options.ClearLabel).Center().Cursor(ui.CursorPointer)
				paint(button, k.interactive(c, button, style, false)).Children(func() {
					size := k.style("tagSearchClearIcon")
					ui.Icon(c, closeIcon).Size(size.Width, size.Height).TextColor(styleColor(style.Text)).PassThrough()
				})
				if button.Clicked() {
					*options.Query = ""
					field.Focus()
				}
			},
		}, string(options.Variant)).Disabled(options.Disabled)
	})
	return input
}

type TagChoice struct {
	ID, Label string
	Count     uint64
}

type TagNavigationOptions struct {
	Label, SearchLabel, CreateLabel, EmptyLabel string
	Selected                                    string
	Choices                                     []TagChoice
	OnChoose                                    func(string)
	OnCreate                                    func()
}

func (k Kit) TagNavigation(c *ui.Context, options TagNavigationOptions) (ui.Element, bool) {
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
	Selected                                    string
	Choices                                     []patterns.PickerChoice
	Match                                       func(patterns.PickerChoice, string) bool
	OnChoose                                    func(string)
	OnCreate                                    func()
}

func (k Kit) LibraryPicker(c *ui.Context, options LibraryPickerOptions) (ui.Element, bool) {
	current := options.Label
	for _, choice := range options.Choices {
		if choice.ID == options.Selected {
			current = choice.Label
			break
		}
	}
	trigger := ui.ButtonBase(c).Height(27).Grow(1).MinWidth(72).AlignItems(ui.Center).Gap(5).
		Label(options.Label + ": " + current).Tooltip(current).Cursor(ui.CursorPointer)
	width, height := c.Size()
	open := patterns.AnchoredPicker(c, trigger, patterns.AnchoredPickerOptions{
		Label: options.Label, Selected: options.Selected, Choices: options.Choices, Matches: options.Match, OnChoose: options.OnChoose,
	}, patterns.AnchoredPickerAppearance{
		RowHeight: 34, MaxHeight: max(38, min(height-165, 228)),
		Trigger: func(control ui.Element, open bool) {
			style := k.style("tagPickerTrigger")
			paint(control.Selected(open), k.interactive(c, control, style, open)).Children(func() {
				ui.Icon(c, headerIcons["tag"]).Size(14, 14).Shrink(0).TextColor(styleColor(style.Text)).PassThrough()
				text(c, current, style).Grow(1).MinWidth(0).SingleLine().PassThrough()
				ui.Icon(c, chevronDown).Size(13, 13).Shrink(0).TextColor(styleColor(style.Text)).PassThrough()
			})
		},
		Panel: func(panel ui.Element) {
			paint(panel.Width(min(420, max(0, width-12))).Translate(0, 3).Gap(6), k.style("contextMenu"))
		},
		Query: func(query *string, dismiss func()) ui.Element {
			var input ui.Element
			ui.Row(c).FillWidth().Gap(5).AlignItems(ui.Center).Children(func() {
				ui.Column(c).Width(0).Grow(1).MinWidth(0).Children(func() {
					input = k.TagSearch(c, TagSearchOptions{Variant: TagPickerSearch, Query: query, Label: options.SearchLabel})
				})
				if options.OnCreate != nil && k.TagToolbarButton(c, HeaderAction{Icon: "add", Label: options.CreateLabel}).Clicked() {
					dismiss()
					options.OnCreate()
				}
			})
			return input
		},
		Option: func(choice patterns.PickerChoice, selected, active bool) ui.Element {
			return k.libraryChoice(c, choice.PickerItem, selected, active, false, true)
		},
		Empty: func() { text(c, options.EmptyLabel, k.style("settingsLabel")).Wrap() },
	})
	return trigger, open
}

func (k Kit) TagRailChoice(c *ui.Context, choice TagChoice, selected, collapsed bool) ui.Element {
	return k.libraryChoice(c, patterns.PickerItem{Label: choice.Label, Detail: strconv.FormatUint(choice.Count, 10)},
		selected, false, collapsed, false)
}

func (k Kit) libraryChoice(c *ui.Context, choice patterns.PickerItem, selected, active, collapsed, popup bool) ui.Element {
	widget := "settingsRailItem"
	if selected {
		widget = "settingsRailActive"
	}
	if popup {
		widget = "contextMenuItem"
		if selected || active {
			widget = "contextMenuItemActive"
		}
	}
	style := k.style(widget)
	if popup {
		style.Radius = k.style("tagSuggestionOption").Radius
	}
	button := ui.ButtonBase(c).FillWidth().Height(34).Label(choice.Label).Tooltip(choice.Label).
		Selected(selected).AlignItems(ui.Center).Gap(4).Cursor(ui.CursorPointer)
	paint(button, k.interactive(c, button, style, selected)).Children(func() {
		if collapsed {
			for _, initial := range choice.Label {
				button.Center()
				text(c, string(initial), style).SingleLine().PassThrough()
				break
			}
			return
		}
		text(c, choice.Label, style).Grow(1).MinWidth(0).SingleLine().PassThrough()
		style.Size = 10
		text(c, choice.Detail, style).SingleLine().Opacity(.65).PassThrough()
	})
	return button
}

func MatchesTagName(name, query string) bool {
	query, _ = strings.CutPrefix(strings.ToLower(strings.TrimSpace(query)), "tag:")
	return strings.Contains(strings.ToLower(name), strings.TrimSpace(query))
}
