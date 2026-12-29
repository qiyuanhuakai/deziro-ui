// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktopstyle

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func (k Styles) Toolbar() *patterns.Toolbar {
	if k.design != nil {
		return patterns.NewToolbar(k.toolbarAppearance(), k.interfaceFont, k.desktopOpacity())
	}
	return patterns.NewToolbar(k.toolbarAppearance(), "", nil)
}

func (k Styles) toolbarAppearance() theme.ToolbarAppearance {
	optional := func(name string) *theme.WidgetStyle {
		if _, ok := k.widgets[name]; !ok {
			return nil
		}
		style := k.widget(name)
		return &style
	}
	query := func(prefix string) theme.QueryAppearance {
		return theme.QueryAppearance{Field: k.widget(prefix + "Input"), Placeholder: k.widget(prefix + "InputPlaceholder"), Icon: k.widget(prefix + "InputIcon")}
	}
	a := theme.ToolbarAppearance{
		Menu:               k.ContextMenuAppearance(),
		OptionRadius:       k.widget("tagSuggestionOption").Radius,
		TransitionMs:       k.tokens.TransitionMs,
		Navigation:         k.widget("tagToolbar"),
		NavigationButton:   k.widget("tagToolbarButton"),
		NavigationSelected: k.widget("tagToolbarButtonActive"),
		NavigationTitle:    k.widget("tagToolbarTitle"),
		NavigationIcon:     k.widget("tagToolbarTitleIcon"),
		PickerTrigger:      k.widget("tagPickerTrigger"),
		Batch:              k.widget("tagBatchToolbar"),
		BatchSelect:        k.widget("tagBatchSelect"),
		BatchCount:         k.widget("tagBatchCount"),
		BatchAction:        k.widget("tagBatchDelete"),
		RailItem:           k.widget("settingsRailItem"),
		RailSelected:       k.widget("settingsRailActive"),
		Empty:              k.widget("settingsLabel"),
		Frame:              k.widget("header"),
		Row:                k.widget("headerTop"),
		Title:              k.widget("headerTitle"),
		Button:             k.widget("headerButton"),
		Hover:              optional("headerButtonHover"),
		Pressed:            optional("headerButtonPressed"),
		Selected:           k.widget("headerButtonActive"),
		SelectedHover:      optional("headerButtonActiveHover"),
		SelectedPressed:    optional("headerButtonActivePressed"),
		Panel:              k.widget("windowContent"),
		Jump:               k.widget("scrollToTop"),
		JumpHover:          k.widget("scrollToTopHover"),
		Search:             k.widget("headerSearch"),
		Filters:            k.widget("headerFilters"),
		Filter:             k.widget("headerFilter"),
		SelectedFilter:     k.widget("headerFilterSelected"),
		Clear:              k.widget("tagSearchClear"),
		ClearIcon:          k.widget("tagSearchClearIcon"),
		Query:              query("header"),
		PanelQuery:         query("character"),
		ContentQuery:       query("tagSearch"),
		RailQuery:          query("tagRailSearch"),
		PopupQuery:         query("tagPickerSearch"),
	}
	if k.design != nil {
		k.design.Toolbar(&a)
	}
	if k.skin != nil {
		k.styleToolbar(&a)
	}
	k.glaze(&a.Frame)
	return a
}
