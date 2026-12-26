// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package native

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/desktop"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// These entries point to typed, generated control data only. Their
// associated shell, window material and layout are never inherited.
var controlSets = map[string]string{
	"relief": "retro", "mist": "mica", "frost": "acrylic", "plain": "macos", "prism": "liquid-glass",
}

type controlSet struct{ key, mode string }

var _ desktop.CompanionSet = controlSet{}

func resolveControls(name, mode string) (desktop.ControlSet, bool) {
	key, ok := controlSets[name]
	if !ok {
		return nil, false
	}
	return controlSet{key, mode}, true
}
func (c controlSet) Form(a *theme.FormAppearance)               { *a = authoredForm(c.key, c.mode) }
func (c controlSet) Inputs(a *theme.InputsAppearance)           { *a = authoredInputs(c.key, c.mode) }
func (c controlSet) Toolbar(a *theme.ToolbarAppearance)         { *a = authoredToolbar(c.key, c.mode) }
func (c controlSet) Characters(a *theme.CharactersAppearance)   { *a = authoredCharacters(c.key, c.mode) }
func (c controlSet) Cards(a *theme.CardAppearance, mono string) { *a = authoredCards(c.key, c.mode) }
func (c controlSet) Dialogs(a *theme.DialogAppearance, b *theme.ScrollDialogAppearance) {
	*a = authoredDialog(c.key, c.mode)
	*b = authoredScrollDialog(c.key, c.mode)
}
func (c controlSet) Menu(ms int) theme.ContextMenuAppearance {
	v := authoredContextMenu(c.key, c.mode)
	v.TransitionMs = ms
	return v
}
func (c controlSet) Suggestions(ms int) theme.TagSuggestionsAppearance {
	v := authoredTagSuggestions(c.key, c.mode)
	v.TransitionMs = ms
	return v
}
func (c controlSet) CardActions(ms int) theme.CardActionsAppearance {
	v := authoredCardActions(c.key, c.mode)
	v.TransitionMs = ms
	return v
}
func (c controlSet) Viewer() theme.ViewerAppearance { return authoredViewer(c.key, c.mode) }
func (c controlSet) FloatingPanel() theme.FloatingPanelAppearance {
	return authoredFloatingPanel(c.key, c.mode)
}
func (c controlSet) SearchTools() theme.SearchToolsAppearance {
	return authoredSearchTools(c.key, c.mode)
}
func (c controlSet) Feedback() theme.FeedbackAppearance { return authoredFeedback(c.key, c.mode) }
