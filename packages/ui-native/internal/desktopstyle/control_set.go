// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktopstyle

import "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"

// ControlSet supplies typed, owned widget defaults. This boundary keeps
// separately licensed artwork in its optional module. A set cannot choose
// the window material, add commands or change input ownership.
type ControlSet interface {
	Form(*theme.FormAppearance)
	Inputs(*theme.InputsAppearance)
	Toolbar(*theme.ToolbarAppearance)
	Characters(*theme.CharactersAppearance)
	Cards(*theme.CardAppearance, string)
	Dialogs(*theme.DialogAppearance, *theme.ScrollDialogAppearance)
	Menu(transition int) theme.ContextMenuAppearance
	Suggestions(transition int) theme.TagSuggestionsAppearance
	CardActions(transition int) theme.CardActionsAppearance
}

// ControlResolver resolves the explicitly authored controls.set, not a
// theme ID. Implementations must be safe to reuse in independent scopes.
type ControlResolver func(set, mode string) (ControlSet, bool)

// CompanionSet provides matching floating and progress surfaces.
type CompanionSet interface {
	ControlSet
	Viewer() theme.ViewerAppearance
	FloatingPanel() theme.FloatingPanelAppearance
	Feedback() theme.FeedbackAppearance
	SearchTools() theme.SearchToolsAppearance
}
