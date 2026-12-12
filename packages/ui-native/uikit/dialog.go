package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

type DialogLayout = patterns.DialogLayout
type DialogViewOptions = patterns.DialogViewOptions
type ConfirmationOptions = patterns.ConfirmationOptions

const (
	EditorDialog       = patterns.EditorDialog
	ConfirmationDialog = patterns.ConfirmationDialog
	ScrollableDialog   = patterns.ScrollableDialog
)

// Dialogs adapts imported CSS and compatibility catalogs to the scoped renderer.
func (k Kit) Dialogs() *patterns.Dialogs { return k.cssStyles().Dialogs() }

func (k Kit) DialogView(c *ui.Context, open *ui.Signal[bool], options DialogViewOptions, body, footer func()) {
	k.Dialogs().DialogView(c, open, options, body, footer)
}

func (k Kit) DialogActions(c *ui.Context, layout DialogLayout, options controls.DialogActionsOptions) {
	k.Dialogs().DialogActions(c, layout, options)
}

func (k Kit) Confirmation(c *ui.Context, open *ui.Signal[bool], options ConfirmationOptions) {
	k.Dialogs().Confirmation(c, open, options)
}
