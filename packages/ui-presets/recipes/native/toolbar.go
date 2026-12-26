// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package native

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/formappearance"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/tagsuggestionsappearance"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/toolbarappearance"
)

// Toolbar returns an independent set of toolbar and search styles.
// Unknown names and modes resolve to Mica and light, respectively.
func Toolbar(id, mode string) theme.ToolbarAppearance {
	a := skinAppearance(id, mode)
	return a.Toolbar()
}

func authoredToolbar(id, mode string) theme.ToolbarAppearance {
	catalog := toolbarappearance.Catalog()
	id, mode = builtinMode(catalog, id, mode)
	a := catalog[id][mode]
	optional := func(part *theme.WidgetStyle) *theme.WidgetStyle {
		if part == nil {
			return nil
		}
		style := cloneWidgetStyle(*part)
		return &style
	}
	query := func(q theme.QueryAppearance) theme.QueryAppearance {
		return theme.QueryAppearance{Field: cloneWidgetStyle(q.Field), Placeholder: cloneWidgetStyle(q.Placeholder), Icon: cloneWidgetStyle(q.Icon)}
	}
	form := formappearance.Catalog()[id][mode]
	return theme.ToolbarAppearance{
		RailItem:           cloneWidgetStyle(form.RailItem),
		RailSelected:       cloneWidgetStyle(form.SelectedRailItem),
		Empty:              cloneWidgetStyle(form.Label),
		Menu:               ContextMenu(id, mode),
		OptionRadius:       tagsuggestionsappearance.Catalog()[id][mode].TagSuggestionOption.Radius,
		TransitionMs:       a.TransitionMs,
		Navigation:         cloneWidgetStyle(a.Navigation),
		NavigationButton:   cloneWidgetStyle(a.NavigationButton),
		NavigationSelected: cloneWidgetStyle(a.NavigationSelected),
		NavigationTitle:    cloneWidgetStyle(a.NavigationTitle),
		NavigationIcon:     cloneWidgetStyle(a.NavigationIcon),
		PickerTrigger:      cloneWidgetStyle(a.PickerTrigger),
		Batch:              cloneWidgetStyle(a.Batch),
		BatchSelect:        cloneWidgetStyle(a.BatchSelect),
		BatchCount:         cloneWidgetStyle(a.BatchCount),
		BatchAction:        cloneWidgetStyle(a.BatchAction),
		Frame:              cloneWidgetStyle(a.Frame),
		Row:                cloneWidgetStyle(a.Row),
		Title:              cloneWidgetStyle(a.Title),
		Button:             cloneWidgetStyle(a.Button),
		Hover:              optional(a.Hover),
		Pressed:            optional(a.Pressed),
		Selected:           cloneWidgetStyle(a.Selected),
		SelectedHover:      optional(a.SelectedHover),
		SelectedPressed:    optional(a.SelectedPressed),
		Panel:              cloneWidgetStyle(a.Panel),
		Jump:               cloneWidgetStyle(a.Jump),
		JumpHover:          cloneWidgetStyle(a.JumpHover),
		Search:             cloneWidgetStyle(a.Search),
		Filters:            cloneWidgetStyle(a.Filters),
		Filter:             cloneWidgetStyle(a.Filter),
		SelectedFilter:     cloneWidgetStyle(a.SelectedFilter),
		Clear:              cloneWidgetStyle(a.Clear),
		ClearIcon:          cloneWidgetStyle(a.ClearIcon),
		Query:              query(a.Query),
		PanelQuery:         query(a.PanelQuery),
		ContentQuery:       query(a.ContentQuery),
		RailQuery:          query(a.RailQuery),
		PopupQuery:         query(a.PopupQuery),
	}
}
