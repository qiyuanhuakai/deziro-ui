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
	row := k.style("tagToolbar")
	paint(ui.Row().Style(s.Width(s.Percent(100)), s.MinHeight(row.Height), s.Gap(row.ColumnGap), s.Align(s.Center)), row).Children(func() {
		leading()
		for _, action := range actions {
			button := k.TagToolbarButton(c, action)
			if action.Run != nil {
				button.OnClick(action.Run)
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
	ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(5), s.Align(s.Center)).Tooltip(label).Children(func() {
		ui.Icon(headerIcons["tag"]).Style(s.Width(iconStyle.Width), s.Height(iconStyle.Height),
			s.TextColor(styleColor(iconStyle.Text)), s.Shrink(0)).PassThrough(true)
		text(c, label, style).Style(s.MinWidth(0), s.Shrink(1), s.SingleLine(true)).PassThrough(true)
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
		SelectLabel: options.SelectLabel, CountLabel: func() string { return options.CountLabel }, ActionLabel: options.DeleteLabel,
		AllSelected:    func() bool { return options.AllSelected },
		SelectDisabled: func() bool { return options.SelectDisabled },
		ActionDisabled: func() bool { return options.DeleteDisabled },
		OnSelect:       options.OnSelect, OnAction: options.OnDelete,
	})
}

func (k Kit) SelectionToolbar(c *ui.Context, options controls.BatchToolbarOptions) {
	style := k.style("tagBatchToolbar")
	controls.BatchToolbar(c, options, controls.BatchToolbarAppearance{
		Container: func(row ui.Element) { paint(row.Style(s.GapX(style.ColumnGap), s.GapY(style.RowGap)), style) },
		Select: func(button ui.Element, options controls.BatchToolbarOptions) {
			k.paintBatchButton(c, button, "tagBatchSelect", options.SelectLabel, options.SelectDisabled)
		},
		Count: func(count ui.Element) { styledText(count, k.style("tagBatchCount")) },
		Action: func(button ui.Element, options controls.BatchToolbarOptions) {
			k.paintBatchButton(c, button, "tagBatchDelete", options.ActionLabel, options.ActionDisabled)
		},
	})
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

func (k Kit) paintBatchButton(c *ui.Context, button ui.Element, widget, label string, disabled func() bool) {
	style := k.style(widget)
	button.Style(s.Height(style.Height), s.Shrink(0), s.Cursor(func() s.CursorShape {
		return actionCursor(disabled != nil && disabled())
	})).FocusRing(true)
	paint(button, k.interactive(c, button, style, false)).Children(func() {
		text(c, label, style).Style(s.SingleLine(true)).PassThrough(true)
	})
}

func (k Kit) TagToolbarButton(c *ui.Context, action HeaderAction) ui.Element {
	return k.paintTagToolbarButton(c, ui.ButtonBase(), action)
}

func (k Kit) paintTagToolbarButton(c *ui.Context, button ui.Element, action HeaderAction) ui.Element {
	style := k.style("tagToolbarButton")
	if action.Active {
		style = k.style("tagToolbarButtonActive")
	}
	button.Label(action.Label).Tooltip(action.Label).AccessSelected(action.Active).Disabled(action.Disabled).FocusRing(true).
		Style(s.Width(style.Width), s.Height(style.Height), s.Shrink(0), s.X(style.TranslateX), s.Y(style.TranslateY), s.Cursor(actionCursor(action.Disabled)))
	paint(button, k.interactive(c, button, style, action.Active)).Children(func() {
		if symbol := headerIcons[action.Icon]; symbol != nil {
			ui.Icon(symbol).Style(s.Width(14), s.Height(14), s.TextColor(styleColor(style.Text))).PassThrough(true)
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
	if options.Query == nil {
		return nil
	}
	var input *ui.TextInputElement
	container := ui.Column().Style(s.Width(s.Percent(100)), s.MinWidth(0))
	if options.Variant == TagContentsSearch || options.Variant == "" {
		options.Variant = TagContentsSearch
		container.Style(s.Padding(2, 7, 6, 3))
	}
	container.Children(func() {
		input = k.searchField(c, HeaderOptions{
			Query: options.Query, Placeholder: options.Label, OnQueryKey: options.OnKey,
			QueryPopup: func(field ui.Element) {
				if options.Disabled || options.ClearLabel == "" {
					return
				}
				style := k.style("tagSearchClear")
				button := ui.ButtonBase().Style(s.Position(s.Absolute), s.Right(4), s.Top(4), s.Width(style.Width),
					s.Height(style.Height), s.Cursor(s.CursorPointer)).Label(options.ClearLabel).
					Hidden(func() bool { return options.Query.Get() == "" })
				paint(button, k.interactive(c, button, style, false)).Children(func() {
					size := k.style("tagSearchClearIcon")
					ui.Icon(closeIcon).Style(s.Width(size.Width), s.Height(size.Height), s.TextColor(styleColor(style.Text))).PassThrough(true)
				})
				button.OnClick(func() {
					options.Query.Set("")
					field.Focus()
				})
			},
		}, string(options.Variant))
		input.Disabled(options.Disabled)
	})
	return input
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
	current := func() string {
		if options.Selected != nil {
			selected := options.Selected()
			for _, choice := range options.Choices {
				if choice.ID == selected {
					return choice.Label
				}
			}
		}
		return options.Label
	}
	trigger := ui.ButtonBase().Style(s.Height(27), s.Grow(1), s.MinWidth(72), s.Align(s.Center), s.Gap(5), s.Cursor(s.CursorPointer)).
		Label(func() string { return options.Label + ": " + current() }).Tooltip(current)
	size := c.Size()
	open := patterns.AnchoredPicker(trigger, patterns.AnchoredPickerOptions{
		Label: options.Label, Selected: options.Selected, Choices: options.Choices, Matches: options.Match, OnChoose: options.OnChoose,
	}, patterns.AnchoredPickerAppearance{
		RowHeight: 34, MaxHeight: max(38, min(size.Get().Height-165, 228)),
		Trigger: func(control ui.Element, open func() bool) {
			style := k.style("tagPickerTrigger")
			paint(control.AccessSelected(open), k.interactive(c, control, style, false)).Children(func() {
				ui.Icon(headerIcons["tag"]).Style(s.Width(14), s.Height(14), s.Shrink(0), s.TextColor(styleColor(style.Text))).PassThrough(true)
				styledText(ui.Text(current), style).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true)).PassThrough(true)
				ui.Icon(chevronDown).Style(s.Width(13), s.Height(13), s.Shrink(0), s.TextColor(styleColor(style.Text))).PassThrough(true)
			})
		},
		Panel: func(panel ui.Element) {
			paint(panel.Style(s.Width(func() float32 { return min(420, max(0, size.Get().Width-12)) }), s.Y(3), s.Gap(6)),
				k.style("contextMenu"))
		},
		Query: func(query *ui.Signal[string], dismiss func()) *ui.TextInputElement {
			var input *ui.TextInputElement
			ui.Row().Style(s.Width(s.Percent(100)), s.Gap(5), s.Align(s.Center)).Children(func() {
				ui.Column().Style(s.Width(0), s.Grow(1), s.MinWidth(0)).Children(func() {
					input = k.tagSearch(c, TagSearchOptions{Variant: TagPickerSearch, Query: query, Label: options.SearchLabel})
				})
				if options.OnCreate != nil {
					k.TagToolbarButton(c, HeaderAction{Icon: "add", Label: options.CreateLabel}).OnClick(func() {
						dismiss()
						options.OnCreate()
					})
				}
			})
			return input
		},
		Option: func(choice patterns.PickerChoice, selected, active func() bool) ui.Element {
			return k.libraryChoice(c, choice.PickerItem, selected, active, false, true)
		},
		Empty: func() { text(c, options.EmptyLabel, k.style("settingsLabel")) },
	})
	return trigger, open
}

func (k Kit) TagRailChoice(c *ui.Context, choice TagChoice, selected, collapsed bool) ui.Element {
	return k.libraryChoice(c, patterns.PickerItem{Label: choice.Label, Detail: strconv.FormatUint(choice.Count, 10)},
		func() bool { return selected }, func() bool { return false }, collapsed, false)
}

func (k Kit) libraryChoice(c *ui.Context, choice patterns.PickerItem, selected, active func() bool, collapsed, popup bool) ui.Element {
	widget := func() string {
		if popup {
			if selected() || active() {
				return "contextMenuItemActive"
			}
			return "contextMenuItem"
		}
		if selected() {
			return "settingsRailActive"
		}
		return "settingsRailItem"
	}
	style := k.style(ui.Untrack(widget))
	button := ui.ButtonBase().Style(s.Width(s.Percent(100)), s.Height(34), s.Align(s.Center), s.Gap(4), s.Cursor(s.CursorPointer)).
		Label(choice.Label).Tooltip(choice.Label).AccessSelected(selected)
	k.animatePaint(button, style)
	button.Style(s.Dynamic(func() s.Attr {
		face := k.style(widget())
		if popup {
			face.Radius = k.style("tagSuggestionOption").Radius
		}
		palette := c.Theme()
		fill := styleColor(face.Fill)
		if fill.A == 0 {
			fill = palette.Surface
		}
		strength := float32(.45)
		if selected() {
			strength = .25
		}
		return s.Of(widgetPaint(face), s.Hover(s.Background(fill.Mix(palette.Selection, strength))),
			s.Pressed(s.Background(fill.Mix(palette.Selection, .8))))
	})).Children(func() {
		color := s.TextColor(func() s.Color { return styleColor(k.style(widget()).Text) })
		if collapsed {
			for _, initial := range choice.Label {
				button.Style(s.Justify(s.Center))
				text(c, string(initial), style).Style(color, s.SingleLine(true)).PassThrough(true)
				break
			}
			return
		}
		text(c, choice.Label, style).Style(color, s.Grow(1), s.MinWidth(0), s.SingleLine(true)).PassThrough(true)
		text(c, choice.Detail, style).Style(color, s.FontSize(10), s.SingleLine(true), s.Opacity(.65)).PassThrough(true)
	})
	return button
}

func MatchesTagName(name, query string) bool {
	query, _ = strings.CutPrefix(strings.ToLower(strings.TrimSpace(query)), "tag:")
	return strings.Contains(strings.ToLower(name), strings.TrimSpace(query))
}
