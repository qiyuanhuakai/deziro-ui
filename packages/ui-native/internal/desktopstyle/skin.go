// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktopstyle

import (
	"bytes"
	"fmt"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/desktoprecipe"
	"regexp"
	"strings"
	"sync"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/strictjson"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/paint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themecontract"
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
		Set     string `json:"set"`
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
	set      ControlSet
	original string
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

// Kit returns a fresh scoped control palette for this skin.
func (s Skin) Kit(mode string) (controls.Kit, error) { return s.recipe.Kit(mode) }

// UsesWindowTint identifies a solid host-controlled tint. A host with
// native compositing can paint this directly at the user's absolute alpha.
func (s Skin) UsesWindowTint(mode string) bool {
	k, err := s.Kit(mode)
	return err == nil && s.material != "opaque" && k.UsesWindowTint()
}

func (s Skin) Material() string { return s.material }

func (s Skin) Window(mode string, composited bool) (theme.WidgetStyle, error) {
	kit, err := s.recipe.Kit(mode)
	if err != nil {
		return theme.WidgetStyle{}, err
	}
	return kit.DesktopWindow(composited && s.material != "opaque"), nil
}

var roleName = regexp.MustCompile("^[a-zA-Z0-9_-]{1,64}$")

func CompileSkin(recipe controls.CompiledTheme, raw []byte, resolve GeometryResolver) (Skin, error) {
	return CompileSkinWithOptions(recipe, raw, resolve, paint.Options{})
}

func CompileSkinWithOptions(recipe controls.CompiledTheme, raw []byte, resolve GeometryResolver, opts paint.Options) (Skin, error) {
	return CompileSkinWithSets(recipe, raw, resolve, nil, opts)
}

// CompileSkinWithSets allows an application to supply separately licensed control sets.
func CompileSkinWithSets(recipe controls.CompiledTheme, raw []byte, resolve GeometryResolver, sets ControlResolver, opts paint.Options) (Skin, error) {
	if len(raw) > 256*1024 {
		return Skin{}, fmt.Errorf("skin exceeds 256 KiB")
	}
	var spec skinSpec
	if err := strictjson.Decode(raw, &spec); err != nil {
		return Skin{}, err
	}
	if err := spec.validate(); err != nil {
		return Skin{}, err
	}
	if !themecontract.Material(spec.Material) {
		return Skin{}, fmt.Errorf("unsupported skin material %q", spec.Material)
	}
	if !themecontract.Density(spec.Density) {
		return Skin{}, fmt.Errorf("unsupported density %q", spec.Density)
	}
	c := spec.Controls
	for _, v := range [][2]string{{"set", c.Set}, {"toggle", c.Toggle}, {"toolbar", c.Toolbar}, {"search", c.Search}, {"tabs", c.Tabs}, {"cards", c.Cards}} {
		if !themecontract.Variant(v[0], v[1]) {
			return Skin{}, fmt.Errorf("unknown skin %s: %q", v[0], v[1])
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
		if c.Set != "" {
			if sets != nil {
				if set, ok := sets(c.Set, mode); ok {
					view.set = set
				}
			}
			if view.set == nil {
				// The two original sets are also available without a presets module.
				view.original = map[string]string{"plain": "macos", "prism": "liquid-glass"}[c.Set]
			}
			if view.set == nil && !desktoprecipe.HasDesign(view.original) {
				return Skin{}, fmt.Errorf("controls.set %q needs the ui-presets control resolver", c.Set)
			}
		}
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
// Builtin returns an immutable original, without the optional preset module.
func Builtin(id string) (Skin, bool) {
	skin, ok := builtinSkins()[id]
	return skin, ok
}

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
	styles.liquid = s.material == "liquid-glass"
	if view.set != nil {
		styles.design = view.set
	} else if view.original != "" {
		styles.design = desktoprecipe.Resolve(view.original, mode, strings.Join(styles.tokens.FontFamilies, ", "))
	}
	if duration := view.spec.TransitionMs; duration != nil {
		styles.tokens.TransitionMs = *duration
	}
	return styles
}
