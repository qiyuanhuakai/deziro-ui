// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktopstyle

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/paint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themecontract"
)

type typeSpec struct {
	Families   []string `json:"families"`
	Size       *float32 `json:"size"`
	Weight     *int     `json:"weight"`
	LineHeight *float32 `json:"lineHeight"`
	Tracking   *float32 `json:"letterSpacing"`
}

func (t typeSpec) check() error {
	if t.Size != nil && (*t.Size < 8 || *t.Size > 32) || t.Weight != nil && (*t.Weight < 100 || *t.Weight > 900 || *t.Weight%100 != 0) ||
		t.LineHeight != nil && (*t.LineHeight < 1 || *t.LineHeight > 2.5) || t.Tracking != nil && (*t.Tracking < -1 || *t.Tracking > 6) {
		return fmt.Errorf("use size 8..32, weight 100..900 in hundreds, lineHeight 1..2.5 and letterSpacing -1..6")
	}
	if t.Families != nil && (len(t.Families) < 1 || len(t.Families) > 8) {
		return fmt.Errorf("expected 1..8 local font families")
	}
	seen := map[string]bool{}
	for _, name := range t.Families {
		if len(name) == 0 || len(name) > 128 || strings.TrimSpace(name) != name || seen[name] || strings.ContainsAny(name, ",/\\:\n\r\t\x00") {
			return fmt.Errorf("invalid or duplicate font family")
		}
		seen[name] = true
	}
	return nil
}

func (t typeSpec) apply(w *theme.WidgetStyle) {
	if len(t.Families) != 0 {
		w.Font = strings.Join(t.Families, ", ")
	}
	if t.Size != nil {
		w.Size = *t.Size
	}
	if t.Weight != nil {
		w.Weight = *t.Weight
	}
	if t.LineHeight != nil {
		w.LineHeight = *t.LineHeight
	}
	if t.Tracking != nil {
		w.LetterSpacing = *t.Tracking
	}
}

func (s *skinSpec) validate() error {
	if err := CheckCapabilities(s.Requires); err != nil {
		return err
	}
	if err := paint.ValidateEasing(s.Easing); err != nil {
		return err
	}
	for role, t := range s.Typography {
		if !themecontract.TextRole(role) {
			return fmt.Errorf("native.typography.%s: unsupported text role", role)
		}
		if err := t.check(); err != nil {
			return fmt.Errorf("native.typography.%s: %w", role, err)
		}
	}
	return nil
}

func (s *skinMode) compilePaint(kit controls.Kit, opts paint.Options) error {
	curves := make(map[string]bool)
	grouped := make(map[string][]paint.Layer)
	strokes := make(map[[2]string]bool)
	for i, l := range s.spec.Layers {
		if l.Target != "card" && l.Target != "section" {
			continue
		}
		var header struct {
			Type                           string
			Opacity, Expression, Animation json.RawMessage
		}
		if err := json.Unmarshal(l.Paint, &header); err != nil {
			return fmt.Errorf("layers[%d]: %w", i, err)
		}
		custom := len(header.Opacity)+len(header.Expression)+len(header.Animation) > 0
		switch header.Type {
		case "stroke":
			key := [2]string{l.Target, l.State}
			if key[1] == "" {
				key[1] = "default"
			}
			if strokes[key] {
				custom = true
			}
			strokes[key] = true
		case "shadow", "chamfer", "corners":
		default:
			custom = true
		}
		switch l.State {
		case "disabled", "dragging", "focus":
			custom = true
		case "hover", "pressed":
			if l.Target == "section" {
				custom = true
			}
		}
		if custom || s.spec.Easing != "" {
			curves[l.Target] = true
		}
		grouped[l.Target] = append(grouped[l.Target], l)
	}
	d := 120
	if t := s.spec.TransitionMs; t != nil {
		d = *t
	}
	s.programs = make(map[string]*paint.Program)
	for _, target := range []string{"card", "section"} {
		if !curves[target] {
			continue
		}
		program, err := paint.Compile(grouped[target], kit.PaletteColor, d, s.spec.Easing, opts)
		if err != nil {
			return fmt.Errorf("native.layers (%s): %w", target, err)
		}
		s.programs[target] = program
	}
	return nil
}
