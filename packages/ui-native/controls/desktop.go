// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package controls

import (
	"fmt"
	"github.com/egoist/mygo/style"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"math"
	"strings"
)

// DesktopPreset identifies the matching original Native design. An arbitrary
// theme with the same ID but different component rules does not match.
func (k Kit) DesktopPreset() (id, mode string) {
	k = k.resolved()
	if k.recipes == nil {
		return "", ""
	}
	return k.recipes.desktopID, k.recipes.mode
}

// SurfaceOpacity reports a fixed host preference. An unset preference uses
// the opacity authored in the recipe.
func (k Kit) SurfaceOpacity() (int, bool) { return k.surfaceOpacity, k.hasSurfaceOpacity }

// DesktopTokens projects the validated colors onto an opaque host palette.
// Fields and buttons use their original alpha through the component recipes.
func (k Kit) DesktopTokens(base theme.Tokens) theme.Tokens {
	k = k.resolved()
	if k.recipes == nil {
		return base
	}
	a := k.appearance
	hex := func(c style.Color) string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }
	base.Background, base.Panel = hex(a.Background), hex(a.Surface)
	base.Accent, base.Selected, base.Border = hex(a.Accent), hex(a.Selection), hex(a.Border)
	base.Text, base.Muted = hex(a.Text), hex(a.TextMuted)
	base.Radius = min(32, int(math.Round(float64(a.Radius))))
	base.FontSize = min(32, max(8, int(math.Round(float64(a.FontSize)))))
	font := a.Font
	if k.interfaceFont != "" {
		font = k.interfaceFont
	}
	if font != "" {
		base.FontFamilies = strings.Split(font, ", ")
	}
	return base
}

// WindowTokens mirrors Theme for hosts that construct the root palette from
// tokens. Child controls continue to use the complete font fallback list.
func (k Kit) WindowTokens(base theme.Tokens) theme.Tokens {
	k = k.resolved()
	t := k.DesktopTokens(base)
	if k.recipes != nil && k.interfaceFont == "" && k.recipes.windowFont != "" {
		t.FontFamilies = []string{k.recipes.windowFont}
	}
	return t
}

func (k Kit) StatusAppearance() theme.StatusAppearance {
	k = k.resolved()
	if k.recipes == nil {
		return theme.StatusAppearance{}
	}
	color := func(role string, fallback style.Color) string {
		c, ok := k.recipes.colors[role]
		if !ok {
			c = fallback
		}
		return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
	}
	return theme.StatusAppearance{
		PositiveText:       color("statusPositiveText", k.appearance.Text),
		PositiveBackground: color("statusPositiveBackground", k.recipes.popupFallback),
		PositiveIndicator:  color("statusPositiveIndicator", k.appearance.Success),
		NeutralText:        color("statusNeutralText", k.appearance.Text),
		NeutralBackground:  color("statusNeutralBackground", k.recipes.popupFallback),
	}
}

func (k Kit) DesktopButton(base theme.WidgetStyle, hover bool) theme.WidgetStyle {
	return k.desktopControl("button", base, hover)
}

func (k Kit) DesktopField(base theme.WidgetStyle) theme.WidgetStyle {
	return k.desktopControl("field", base, false)
}

func (k Kit) desktopControl(component string, base theme.WidgetStyle, hover bool) theme.WidgetStyle {
	k = k.resolved()
	if k.recipes == nil {
		return base
	}
	rgba := func(c style.Color) [4]uint8 { return [4]uint8{c.R, c.G, c.B, c.A} }
	a := k.appearance
	p := k.recipes.paint(component, paint{fill: a.Surface, text: a.Text, border: a.Border}, controlState{hovered: hover})
	base.Fill, base.Text, base.Border = rgba(p.fill), rgba(p.text), rgba(p.border)
	base.Radius, base.BorderWidth = k.componentRadius(component, a.Radius), k.recipes.borderWidth
	if g := p.gradient; g != nil {
		base.Gradient = &theme.Gradient{Angle: *g.Angle, From: rgba(k.recipes.colors[g.From]), To: rgba(k.recipes.colors[g.To])}
	}
	if s := p.shadow; s != nil {
		base.Shadows = []theme.Shadow{{Color: rgba(k.recipes.colors[s.Color]), Values: [4]float32{*s.X, *s.Y, *s.Blur, 0}}}
	}
	return base
}
