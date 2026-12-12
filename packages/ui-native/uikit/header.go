package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

var headerIcons = map[string]*ui.SVG{
	"back": icon("ChevronLeft"), "forward": chevronRight, "pin": icon("Pin"), "unpin": icon("PinOff"),
	"search": icon("Search"), "settings": icon("Settings"), "emoji": icon("Smile"),
	"tag": icon("Tag"), "clear": icon("Trash2"), "hide": closeIcon,
	"reveal": icon("Eye"), "conceal": icon("EyeOff"),
	"add": icon("Plus"), "edit": icon("Pencil"),
	"transform": icon("CaseSensitive"), "qr": icon("QrCode"),
	"scan": icon("Scan"), "open": icon("ExternalLink"),
	"list": icon("List"), "collapse": icon("ListCollapse"), "manage": icon("ListChecks"),
	"done": icon("Check"), "more": icon("Ellipsis"),
}

type HeaderAction struct {
	Icon     string
	Label    string
	Active   bool
	Disabled bool
	Run      func()
}

type HeaderFilter struct {
	ID    string
	Label string
}

type HeaderChrome struct {
	Title     string
	Draggable bool
	Back      *HeaderAction
	Actions   []HeaderAction
}

type HeaderOptions struct {
	Title       string
	Draggable   bool
	Back        *HeaderAction
	Actions     []HeaderAction
	Chrome      func() HeaderChrome
	Query       *ui.Signal[string]
	ShowSearch  func() bool
	Placeholder string
	Filters     []HeaderFilter
	Filter      *ui.Signal[string]
	FocusQuery  *ui.Signal[bool]
	OnQueryEdit func(composing bool)
	OnQueryKey  func(ui.TextKey) bool
	QueryFocus  func(bool)
	QueryPopup  func(ui.Element)
}

// Toolbar projects an existing widget catalog into the scoped renderer.
func (k Kit) Toolbar() *patterns.Toolbar {
	optional := func(name string) *theme.WidgetStyle {
		if _, ok := k.widgets[name]; !ok {
			return nil
		}
		style := k.style(name)
		return &style
	}
	query := func(prefix string) theme.QueryAppearance {
		return theme.QueryAppearance{Field: k.style(prefix + "Input"), Placeholder: k.style(prefix + "InputPlaceholder"), Icon: k.style(prefix + "InputIcon")}
	}
	return patterns.NewToolbar(theme.ToolbarAppearance{
		Menu:               k.ContextMenuAppearance(),
		OptionRadius:       k.style("tagSuggestionOption").Radius,
		TransitionMs:       k.palette().TransitionMs,
		Navigation:         k.style("tagToolbar"),
		NavigationButton:   k.style("tagToolbarButton"),
		NavigationSelected: k.style("tagToolbarButtonActive"),
		NavigationTitle:    k.style("tagToolbarTitle"),
		NavigationIcon:     k.style("tagToolbarTitleIcon"),
		PickerTrigger:      k.style("tagPickerTrigger"),
		Batch:              k.style("tagBatchToolbar"),
		BatchSelect:        k.style("tagBatchSelect"),
		BatchCount:         k.style("tagBatchCount"),
		BatchAction:        k.style("tagBatchDelete"),
		RailItem:           k.style("settingsRailItem"),
		RailSelected:       k.style("settingsRailActive"),
		Empty:              k.style("settingsLabel"),
		Frame:              k.style("header"),
		Row:                k.style("headerTop"),
		Title:              k.style("headerTitle"),
		Button:             k.style("headerButton"),
		Hover:              optional("headerButtonHover"),
		Pressed:            optional("headerButtonPressed"),
		Selected:           k.style("headerButtonActive"),
		SelectedHover:      optional("headerButtonActiveHover"),
		SelectedPressed:    optional("headerButtonActivePressed"),
		Panel:              k.style("windowContent"),
		Jump:               k.style("scrollToTop"),
		JumpHover:          k.style("scrollToTopHover"),
		Search:             k.style("headerSearch"),
		Filters:            k.style("headerFilters"),
		Filter:             k.style("headerFilter"),
		SelectedFilter:     k.style("headerFilterSelected"),
		Clear:              k.style("tagSearchClear"),
		ClearIcon:          k.style("tagSearchClearIcon"),
		Query:              query("header"),
		PanelQuery:         query("character"),
		ContentQuery:       query("tagSearch"),
		RailQuery:          query("tagRailSearch"),
		PopupQuery:         query("tagPickerSearch"),
	}, "", nil)
}

func toolbarAction(a HeaderAction) patterns.ToolbarAction {
	return patterns.ToolbarAction{Icon: headerIcons[a.Icon], Label: a.Label, Active: a.Active, Disabled: a.Disabled, Run: a.Run}
}

func toolbarOptions(chrome HeaderChrome) patterns.ToolbarOptions {
	options := patterns.ToolbarOptions{Title: chrome.Title, Draggable: chrome.Draggable, Actions: make([]patterns.ToolbarAction, len(chrome.Actions))}
	if chrome.Back != nil {
		leading := toolbarAction(*chrome.Back)
		options.Leading = &leading
	}
	for i, a := range chrome.Actions {
		options.Actions[i] = toolbarAction(a)
	}
	return options
}

func (k Kit) Header(c *ui.Context, options HeaderOptions) {
	chrome := options.Chrome
	if chrome == nil {
		chrome = func() HeaderChrome {
			return HeaderChrome{Title: options.Title, Draggable: options.Draggable, Back: options.Back, Actions: options.Actions}
		}
	}
	k.HeaderWithBody(c, chrome, func() {
		search := func() { k.ClipboardSearch(c, options) }
		if options.ShowSearch != nil {
			ui.Show(options.ShowSearch, search)
		} else {
			search()
		}
	})
}

func (k Kit) HeaderWithBody(c *ui.Context, chrome func() HeaderChrome, body func()) {
	k.Toolbar().Header(c, func() patterns.ToolbarOptions { return toolbarOptions(chrome()) }, body)
}

func (k Kit) IconButton(c *ui.Context, name, label string, active, disabled bool) ui.Element {
	return k.Toolbar().IconButton(c, headerIcons[name], label, active, disabled)
}

func (k Kit) ScrollToTopButton(c *ui.Context, label string) ui.Element {
	return k.Toolbar().ScrollToTopButton(c, label)
}

func (k Kit) ClipboardSearch(c *ui.Context, options HeaderOptions) {
	filters := make([]controls.FilterOption, len(options.Filters))
	for i, f := range options.Filters {
		filters[i] = controls.FilterOption{ID: f.ID, Label: f.Label}
	}
	k.Toolbar().Search(c, options.Query, searchOptions(options), options.Filter, filters)
}

type ClipboardSearchAppearance = patterns.ToolbarSearchAppearance

func (k Kit) ClipboardSearchAppearance(c *ui.Context) ClipboardSearchAppearance {
	return k.Toolbar().SearchAppearance(c)
}

func (k Kit) CharacterSearch(_ *ui.Context, query *ui.Signal[string], label string, onEdit func(bool)) {
	k.Toolbar().PanelSearch(query, controls.SearchFieldOptions{Label: label, Placeholder: label, OnEdit: onEdit})
}

func searchOptions(options HeaderOptions) controls.SearchFieldOptions {
	return controls.SearchFieldOptions{
		Label: options.Placeholder, Placeholder: options.Placeholder,
		Focus: options.FocusQuery, OnEdit: options.OnQueryEdit, OnKey: options.OnQueryKey,
		OnFocus: options.QueryFocus, Popup: options.QueryPopup,
	}
}
