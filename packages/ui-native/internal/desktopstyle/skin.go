// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktopstyle

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/strictjson"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/paint"
	"io"
	"regexp"
	"slices"
	"sync"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themes"
)

// Geometry is the limited set of dimensions inherited from a host's named
// parent. Palette, material, effects and actions never come from this lookup.
type Geometry struct {
	ToolSize, ToolRadius, SearchHeight, SearchRadius float32
	CardRadius, SectionRadius, TabHeight, TabRadius  float32
}

type GeometryResolver func(id, mode string) (Geometry, bool)

type skinSpec struct {
	Requires     []string            `json:"requires"`
	Easing       string              `json:"easing"`
	Typography   map[string]typeSpec `json:"typography"`
	Material     string              `json:"material"`
	Extends      string              `json:"extends"`
	Density      string              `json:"density"`
	TransitionMs *int                `json:"transitionMs"`
	Controls     struct {
		Toggle  string `json:"toggle"`
		Toolbar string `json:"toolbar"`
		Search  string `json:"search"`
		Tabs    string `json:"tabs"`
		Cards   string `json:"cards"`
	} `json:"controls"`
	Layers []layerSpec `json:"layers"`
}

type layerSpec = paint.Layer

type skinMode struct {
	spec     *skinSpec
	geometry Geometry
	layers   []layer
	programs map[string]*paint.Program
}

// Skin is immutable. Compile both modes before mounting either one.
type Skin struct {
	recipe   controls.CompiledTheme
	modes    map[string]*skinMode
	material string
}

func (s Skin) Material() string { return s.material }

func (s Skin) Window(mode string, composited bool) (theme.WidgetStyle, error) {
	kit, err := s.recipe.Kit(mode)
	if err != nil {
		return theme.WidgetStyle{}, err
	}
	return kit.DesktopWindow(composited && s.material != "opaque"), nil
}

func decodeStrict(raw []byte, value any) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return err
	}
	if decoder.Decode(new(json.RawMessage)) != io.EOF {
		return fmt.Errorf("expected one skin document")
	}
	return nil
}

var roleName = regexp.MustCompile("^[a-zA-Z0-9_-]{1,64}$")

func CompileSkin(recipe controls.CompiledTheme, raw []byte, resolve GeometryResolver) (Skin, error) {
	if len(raw) > 256*1024 {
		return Skin{}, fmt.Errorf("skin exceeds 256 KiB")
	}
	return CompileSkinWithOptions(recipe, raw, resolve, paint.Options{})
}

func CompileSkinWithOptions(recipe controls.CompiledTheme, raw []byte, resolve GeometryResolver, opts paint.Options) (Skin, error) {
	if len(raw) > 256*1024 {
		return Skin{}, fmt.Errorf("skin exceeds 256 KiB")
	}
	if err := strictjson.Check(raw); err != nil {
		return Skin{}, err
	}
	var spec skinSpec
	if err := decodeStrict(raw, &spec); err != nil {
		return Skin{}, err
	}
	if err := spec.validate(); err != nil {
		return Skin{}, err
	}
	switch spec.Material {
	case "opaque", "blur", "acrylic", "mica", "liquid-glass":
	default:
		return Skin{}, fmt.Errorf("unsupported skin material %q", spec.Material)
	}
	c := spec.Controls
	for _, item := range [][]string{
		{"density", spec.Density, "compact", "regular", "relaxed"},
		{"toggle", c.Toggle, "switch", "split", "check", "binary"},
		{"toolbar", c.Toolbar, "button", "circle", "bare", "console"},
		{"search", c.Search, "field", "capsule", "underline"},
		{"tabs", c.Tabs, "segment", "pill", "line"},
		{"cards", c.Cards, "card", "floating", "ruled"},
	} {
		if v := item[1]; v != "" && !slices.Contains(item[2:], v) {
			return Skin{}, fmt.Errorf("unknown skin %s: %q", item[0], v)
		}
	}
	if spec.TransitionMs != nil && (*spec.TransitionMs < 0 || *spec.TransitionMs > 500) {
		return Skin{}, fmt.Errorf("skin transitionMs outside 0..500")
	}
	if len(spec.Layers) > 32 {
		return Skin{}, fmt.Errorf("skin exceeds 32 layers")
	}
	result := Skin{recipe: recipe, material: spec.Material, modes: make(map[string]*skinMode, 2)}
	for _, mode := range []string{"light", "dark"} {
		kit, err := recipe.Kit(mode)
		if err != nil {
			return Skin{}, err
		}
		view := &skinMode{spec: &spec}
		if spec.Extends != "" {
			if resolve == nil || !roleName.MatchString(spec.Extends) {
				return Skin{}, fmt.Errorf("missing skin geometry resolver for %q", spec.Extends)
			}
			g, ok := resolve(spec.Extends, mode)
			if !ok {
				return Skin{}, fmt.Errorf("unknown skin parent %q", spec.Extends)
			}
			view.geometry = g
		}
		if err := view.compilePaint(kit, opts); err != nil {
			return Skin{}, fmt.Errorf("%s: %w", mode, err)
		}
		counts := make(map[string]int)
		for i, input := range spec.Layers {
			if view.programs[input.Target] != nil {
				continue
			}
			l, err := compileLayer(input, kit, counts)
			if err != nil {
				return Skin{}, fmt.Errorf("skin.layers[%d] (%s): %w", i, mode, err)
			}
			view.layers = append(view.layers, l)
		}
		result.modes[mode] = view
	}
	return result, nil
}

// Compile the self-contained native skins once, only when a direct
// recipe consumer first needs them. Explicit FromSkin always wins.
var builtinSkins = sync.OnceValue(func() map[string]Skin {
	result := make(map[string]Skin)
	for _, id := range themes.SkinIDs() {
		raw, err := themes.Read(id)
		if err != nil {
			panic(err)
		}
		recipe, err := controls.ReadCompiledTheme(bytes.NewReader(raw))
		if err != nil {
			panic(err)
		}
		spec, err := themes.ReadSkin(id)
		if err != nil {
			panic(err)
		}
		skin, err := CompileSkin(recipe, spec, nil)
		if err != nil {
			panic(err)
		}
		result[id] = skin
	}
	return result
})

func FromSkin(s Skin, mode string, base theme.Tokens, host Options, focus func() bool) (Styles, error) {
	kit, err := s.recipe.Kit(mode)
	if err != nil {
		return Styles{}, err
	}
	styles := s.bind(kit, mode, base, host)
	return styles.WithCardActionTheme(*styles.recipe, focus), nil
}

func (s Skin) bind(kit controls.Kit, mode string, base theme.Tokens, host Options) Styles {
	view := s.modes[mode]
	if s.material == "opaque" {
		kit = kit.WithOpaqueOverlays()
	}
	styles := recipeStyles(kit, base, host)
	styles.skin = view
	if duration := view.spec.TransitionMs; duration != nil {
		styles.tokens.TransitionMs = *duration
	}
	return styles
}
