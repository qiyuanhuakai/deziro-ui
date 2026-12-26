// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktopstyle

import (
	"encoding/json"
	"fmt"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/strictjson"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

type layer struct {
	target, state, kind string
	color               [4]uint8
	values              [4]float32
	inset               bool
}

func compileLayer(input layerSpec, kit controls.Kit, shadows map[string]int) (layer, error) {
	l := layer{target: input.Target, state: input.State}
	switch l.target {
	case "card", "toolbar", "search", "tab", "section":
	default:
		return l, fmt.Errorf("unknown target %q", l.target)
	}
	switch l.state {
	case "", "default":
		l.state = "default"
	case "selected":
		if l.target == "search" {
			return l, fmt.Errorf("search has no selected state")
		}
	case "hover", "pressed":
		if l.target != "card" && l.target != "toolbar" {
			return l, fmt.Errorf("unsupported %s state for %s", l.state, l.target)
		}
	default:
		return l, fmt.Errorf("unknown state %q", l.state)
	}
	var header struct{ Type string }
	if err := json.Unmarshal(input.Paint, &header); err != nil {
		return l, err
	}
	l.kind = header.Type
	assign := func(input []*float32, maximum float32) error {
		if len(input) != 4 {
			return fmt.Errorf("%s needs exactly four lengths", l.kind)
		}
		for index, v := range input {
			if v == nil || *v < 0 || *v > maximum {
				return fmt.Errorf("invalid %s length", l.kind)
			}
			l.values[index] = *v
		}
		return nil
	}
	var role string
	switch l.kind {
	case "chamfer":
		var p struct {
			Type, Color string
			Size        float32
		}
		if err := strictjson.Decode(input.Paint, &p); err != nil {
			return l, err
		}
		if l.target != "card" && l.target != "section" {
			return l, fmt.Errorf("chamfer requires a card or section")
		}
		if p.Size < 1 || p.Size > 16 {
			return l, fmt.Errorf("chamfer size outside 1..16")
		}
		role, l.values[0] = p.Color, p.Size
	case "corners":
		var p struct {
			Type  string
			Radii []*float32
		}
		if err := strictjson.Decode(input.Paint, &p); err != nil {
			return l, err
		}
		err := assign(p.Radii, 64)
		return l, err
	case "stroke":
		var p struct {
			Type, Color string
			Widths      []*float32
		}
		if err := strictjson.Decode(input.Paint, &p); err != nil {
			return l, err
		}
		if err := assign(p.Widths, 4); err != nil {
			return l, err
		}
		role = p.Color
	case "shadow":
		var p struct {
			Type, Color string
			X, Y, Blur  *float32
			Spread      float32
			Inset       bool
		}
		if err := strictjson.Decode(input.Paint, &p); err != nil {
			return l, err
		}
		shadows[l.target]++
		if p.X == nil || p.Y == nil || p.Blur == nil || *p.X < -16 || *p.X > 16 || *p.Y < -16 || *p.Y > 16 ||
			*p.Blur < 0 || *p.Blur > 32 || p.Spread < -8 || p.Spread > 8 || shadows[l.target] > 4 {
			return l, fmt.Errorf("invalid shadow geometry or more than four shadows per target")
		}
		role, l.inset = p.Color, p.Inset
		l.values = [4]float32{*p.X, *p.Y, *p.Blur, p.Spread}
	default:
		return l, fmt.Errorf("unsupported paint %q", l.kind)
	}
	c, ok := kit.PaletteColor(role)
	if !ok || !roleName.MatchString(role) {
		return l, fmt.Errorf("invalid palette role %q", role)
	}
	l.color = c
	return l, nil
}

// A state overrides the resting edges and corners even when declared first.
// Shadows stack in document order above the component recipe.
func (s *skinMode) decorate(w theme.WidgetStyle, target, state string) theme.WidgetStyle {
	w.Program = s.programs[target]
	w = s.apply(w, target, "default")
	if state != "" && state != "default" {
		w = s.apply(w, target, state)
	}
	return w
}

func (s *skinMode) apply(w theme.WidgetStyle, target, pass string) theme.WidgetStyle {
	for index := range s.layers {
		layer := &s.layers[index]
		if layer.target != target || layer.state != pass {
			continue
		}
		switch layer.kind {
		case "chamfer":
			w.Chamfer = &theme.Chamfer{Size: layer.values[0], Color: layer.color}
			w.Radius, w.CornerRadii = 0, nil
		case "stroke":
			widths := layer.values
			w.Border, w.BorderWidths, w.BorderRange = layer.color, &widths, nil
			w.BorderWidth = 0
		case "corners":
			radii := layer.values
			w.Chamfer = nil
			w.CornerRadii = &radii
		case "shadow":
			w.Shadows = append(w.Shadows, theme.Shadow{Color: layer.color, Values: layer.values, Inset: layer.inset})
		}
	}
	return w
}
