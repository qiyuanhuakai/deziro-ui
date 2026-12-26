// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktopstyle

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// Appearance projects skin paint without mounting a window or exposing CSS keys.
// Keep the scoped Kit for interactive states and live accessibility preferences.
// Each call returns new paint data so consumers may customize it locally.
type Appearance struct{ styles Styles }

func (s Skin) Appearance(mode string) (Appearance, error) {
	k, err := FromSkin(s, mode, theme.Select(mode), Options{}, nil)
	return Appearance{styles: k}, err
}

func (a Appearance) Toolbar() theme.ToolbarAppearance       { return a.styles.toolbarAppearance() }
func (a Appearance) Cards() theme.CardAppearance            { return a.styles.cardsAppearance() }
func (a Appearance) Characters() theme.CharactersAppearance { return a.styles.charactersAppearance() }
func (a Appearance) Form() theme.FormAppearance             { return a.styles.formAppearance() }
func (a Appearance) Inputs() theme.InputsAppearance         { return a.styles.inputsAppearance() }
func (a Appearance) ContextMenu() theme.ContextMenuAppearance {
	return a.styles.ContextMenuAppearance()
}
func (a Appearance) TagSuggestions() theme.TagSuggestionsAppearance {
	return a.styles.tagSuggestionsAppearance()
}

func (a Appearance) Dialog() theme.DialogAppearance {
	k := a.styles
	look, _ := k.dialogsAppearance()
	if k.design != nil {
		return look
	}
	look.Confirmation = k.recipe.DesktopPaint("dialog", look.Confirmation, controls.DesktopState{})
	look.Editor = k.recipe.DesktopPaint("dialog", look.Editor, controls.DesktopState{})
	look.Primary = k.recipe.DesktopPaint("primaryButton", look.Primary, controls.DesktopState{})
	look.PromptPrimary = k.recipe.DesktopPaint("primaryButton", look.PromptPrimary, controls.DesktopState{})
	return look
}

func (a Appearance) ScrollDialog() theme.ScrollDialogAppearance {
	k := a.styles
	_, look := k.dialogsAppearance()
	if k.design != nil {
		return look
	}
	look.Panel = k.recipe.DesktopPaint("dialog", look.Panel, controls.DesktopState{})
	look.Submit = k.recipe.DesktopPaint("primaryButton", look.Submit, controls.DesktopState{})
	look.SubmitDisabled = k.recipe.DesktopPaint("primaryButton", look.SubmitDisabled, controls.DesktopState{Disabled: true})
	return look
}

func (a Appearance) CardActions() theme.CardActionsAppearance {
	k := a.styles
	if k.useOriginalCardActions() {
		return k.design.CardActions(k.tokens.TransitionMs)
	}
	layout := func(suffix string) theme.CardActionToolbarAppearance {
		w := k.widget("historyAction" + suffix)
		if suffix == "" {
			w.Width, w.Height = 24, 24
		}
		button := func(selected bool) theme.CardActionButtonAppearance {
			return theme.CardActionButtonAppearance{
				Normal:  k.tool(w, selected, "default"),
				Hover:   k.tool(w, selected, "hover"),
				Pressed: k.tool(w, selected, "pressed"),
			}
		}
		return theme.CardActionToolbarAppearance{
			Toolbar: k.widget("historyActions" + suffix), Icon: k.widget("historyAction" + suffix + "Icon"),
			Action: button(false), Selected: button(true),
		}
	}
	return theme.CardActionsAppearance{Ordinary: layout(""), Compact: layout("Compact"),
		CompactAnchor: k.widget("historyActionCompactAnchor"), TransitionMs: k.tokens.TransitionMs}
}

func (a Appearance) SearchTools() theme.SearchToolsAppearance {
	if c, ok := a.styles.design.(CompanionSet); ok {
		return c.SearchTools()
	}
	k := a.styles
	t := a.Toolbar()
	return theme.SearchToolsAppearance{
		Filter: t.Filter, FilterSelected: t.SelectedFilter, FilterAction: k.widget("filterAction"),
		SearchInput: t.Query.Field, SearchIcon: t.Query.Icon, SearchModes: k.widget("searchModes"),
		SearchMode: k.widget("searchMode"), SearchModeSelected: k.widget("searchModeSelected"),
		SearchModeIcon: k.widget("searchModeIcon"), SearchModeLabel: k.widget("searchModeLabel"),
		SearchSpinner: k.widget("searchSpinner"), SearchError: k.widget("searchError"), SearchCount: k.widget("searchCount"),
		SearchClear: k.widget("searchClear"), Match: k.widget("match"), Highlight: k.widget("mark"),
		History: k.widget("history"), HistoryItem: k.widget("historyItem"), HistoryIcon: k.widget("historyIcon"),
		HistoryEmpty: k.widget("historyEmpty"), TransitionMs: k.tokens.TransitionMs,
	}
}

func (a Appearance) Feedback() theme.FeedbackAppearance {
	if c, ok := a.styles.design.(CompanionSet); ok {
		return c.Feedback()
	}
	k := a.styles
	return theme.FeedbackAppearance{
		Progress: k.widget("progress"), ProgressMessage: k.widget("progressMessage"), ProgressLabel: k.widget("progressLabel"),
		ProgressTrack: k.widget("progressTrack"), ProgressFill: k.widget("progressFill"), ProgressError: k.widget("progressError"),
		ProgressClose: k.widget("progressClose"), ProgressDone: k.widget("progressDone"), ProgressStatus: k.widget("progressStatus"),
		Toast: k.widget("toast"), TransitionMs: k.tokens.TransitionMs,
	}
}

func (a Appearance) FloatingPanel() theme.FloatingPanelAppearance {
	if c, ok := a.styles.design.(CompanionSet); ok {
		return c.FloatingPanel()
	}
	k := a.styles
	window := k.recipe.DesktopWindow(k.skin.spec.Material != "opaque")
	return theme.FloatingPanelAppearance{Square: window.Radius == 0, BackdropTintPower: 1}
}

func (a Appearance) Viewer() theme.ViewerAppearance {
	if c, ok := a.styles.design.(CompanionSet); ok {
		return c.Viewer()
	}
	k := a.styles
	t := a.Toolbar()
	return theme.ViewerAppearance{
		Frame: a.FloatingPanel(), Panel: k.widget("previewToolbar"), Title: k.widget("previewToolbarTitle"),
		Track: k.widget("previewOpacityTrack"), Thumb: k.widget("previewOpacityThumb"),
		Button: t.Button, ButtonHover: t.Hover, ButtonPressed: t.Pressed,
		Selected: t.Selected, SelectedHover: t.SelectedHover, SelectedPressed: t.SelectedPressed,
		Actual: t.Button.Clone(), ActualHover: t.Hover, ActualPressed: t.Pressed, TransitionMs: k.tokens.TransitionMs,
	}
}
