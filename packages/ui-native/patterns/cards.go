// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// CardHost applies application fonts and live material opacity to each card style.
type CardHost struct {
	InterfaceFont, MonospaceFont string
	SurfaceOpacity               func() int
}

// Cards shares one appearance across all visible items in a list.
type Cards struct {
	skinRecipe *controls.Kit
	recipe     *controls.Kit
	look       theme.CardAppearance
}

func NewCards(a theme.CardAppearance, host CardHost) *Cards {
	font, mono := strings.TrimSpace(host.InterfaceFont), strings.TrimSpace(host.MonospaceFont)
	if font != "" || mono != "" || host.SurfaceOpacity != nil {
		bind := func(skin theme.WidgetStyle) theme.WidgetStyle {
			if mono != "" && skin.UsesMonoFont {
				skin.Font = mono
			}
			return widgetpaint.WithHost(skin, font, host.SurfaceOpacity)
		}
		for _, part := range []**theme.WidgetStyle{&a.CompactSelected, &a.Hover, &a.Pressed, &a.CompactHover, &a.CompactPressed, &a.PlainMeta} {
			if *part != nil {
				bound := bind(**part)
				*part = &bound
			}
		}
		for _, part := range []*theme.WidgetStyle{
			&a.Filename,
			&a.CompactFilename,
			&a.FileIcon,
			&a.Frame,
			&a.Selected,
			&a.Compact,
			&a.Badges,
			&a.Badge,
			&a.CompactBadges,
			&a.CompactBadge,
			&a.Meta,
			&a.CompactMeta,
			&a.Heading,
			&a.Detail,
			&a.Content,
			&a.CompactContent,
			&a.Muted,
			&a.Marker,
			&a.Placeholder,
			&a.Rich,
			&a.CompactRich,
			&a.Code,
			&a.Positive,
			&a.Pending,
			&a.Negative,
			&a.Neutral,
			&a.Section,
			&a.Trigger,
			&a.Body,
			&a.Inset,
			&a.Check,
			&a.Checked,
			&a.Highlight,
			&a.Image,
			&a.ImageLoading,
			&a.ImageMissing,
			&a.ImageUnavailable,
			&a.CompactImage,
			&a.CompactImageLoading,
			&a.CompactImageMissing,
			&a.CompactImageUnavailable,
		} {
			*part = bind(*part)
		}
	}
	return &Cards{look: a}
}

// CardCommands lets the host render actions inline or over a compact card.
type CardCommands struct {
	Inline  func()
	Overlay func(card ui.Element, first, selected bool)
}

// StyledCardCommands uses the authored toolbar for both layouts.
func StyledCardCommands(c *ui.Context, items []ToolbarAction, look *theme.CardActionsAppearance, font string, keyboardFocus func() bool) *CardCommands {
	if len(items) == 0 || look == nil {
		return nil
	}
	actions := CardToolbarActions(items)
	return &CardCommands{
		Inline: func() { StyledCardActions(c, actions, *look, false, font) },
		Overlay: func(card ui.Element, first, selected bool) {
			var focus func() bool
			if selected {
				focus = keyboardFocus
			}
			StyledCompactCardActions(c, card, actions, *look, first, focus, font)
		},
	}
}

// CardToolbarActions adapts toolbar glyphs and commands for an inline or floating card toolbar.
func CardToolbarActions(actions []ToolbarAction) []StyledCardAction {
	result := make([]StyledCardAction, len(actions))
	for index, action := range actions {
		result[index] = StyledCardAction{
			CardAction: CardAction{Label: action.Label, Selected: action.Active, Disabled: action.Disabled, OnActivate: action.Run},
			Icon:       action.Icon,
		}
	}
	return result
}

// WithSkinRecipe preserves the individually styled states and their metadata
// contrast. High contrast mode uses the accessible recipe fallback.
func (k *Cards) WithSkinRecipe(kit *controls.Kit) *Cards {
	bound := *k
	bound.skinRecipe = kit
	return &bound
}

// WithRecipe binds the scoped paint to a copy, retaining the host layout.
// A nil kit keeps the widget catalog in charge of all paint.
func (k *Cards) WithRecipe(kit *controls.Kit) *Cards {
	if k.recipe == kit {
		return k
	}
	bound := *k
	bound.recipe = kit
	return &bound
}
