package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
)

type ButtonOptions = controls.CommandOptions

func Button(c *ui.Context, options ButtonOptions) ui.Element {
	return Kit{}.Button(c, options)
}

func (k Kit) Button(c *ui.Context, options ButtonOptions) ui.Element {
	return k.commandButton().Button(c, options)
}

func (k Kit) commandButton() controls.CommandButton {
	return controls.CommandButton{Style: k.style("confirmCancel"), TransitionMs: k.palette().TransitionMs}
}

func (k Kit) paintStandardButton(c *ui.Context, control ui.Element, options ButtonOptions) ui.Element {
	return k.commandButton().Paint(c, control, options)
}
