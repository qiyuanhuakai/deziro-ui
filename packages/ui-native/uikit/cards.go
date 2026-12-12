// SPDX-License-Identifier: MIT

package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

// Cards translates imported styles for the shared card renderer.
func (k Kit) Cards() *patterns.Cards { return k.cssStyles().Cards() }

func (k Kit) cardCommands(c *ui.Context, actions []HeaderAction) *patterns.CardCommands {
	return k.CardCommands(c, legacyCardActions(actions))
}

// CardCommands renders toolbar actions with the imported theme.
func (k Kit) CardCommands(c *ui.Context, actions []patterns.ToolbarAction) *patterns.CardCommands {
	if k.cardActionRecipe != nil {
		return patterns.StyledCardCommands(c, actions, k.cardActionRecipe, k.interfaceFont, k.cardActionFocus)
	}

	return k.actionStyles().CardCommands(c, actions)
}
