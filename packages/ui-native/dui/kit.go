// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

// Package dui is the Native entry point for application views. Make a Kit
// once, mount its Scope and use Current in child components. Data, focus
// policy, actions and operating-system materials remain with the host.
package dui

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/desktop"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/desktopstyle"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/modescope"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// Mode selects a palette. System follows the enclosing MyGo view.
type Mode string

const (
	System Mode = ""
	Light  Mode = "light"
	Dark   Mode = "dark"
)

// Options configures one family of views. Resolve is optional. Pass the
// presets package's native.Skin to enable all eight designs. An unknown
// name always returns an error, including when a resolver is supplied.
type Options struct {
	Theme         string
	Mode          Mode
	Resolve       func(id string) (desktop.Skin, bool)
	Host          desktop.Options
	KeyboardFocus func() bool
	// Zero uses MyGo timing. A negative delay shows hints immediately.
	TooltipDelay time.Duration
}

// Kit is a cheap handle to a validated pair of appearances. It contains
// no user values. The zero value uses the nearest active scope.
type Kit struct {
	light, dark *binding
	owner       *scope
}

// Each mount owns its palette. The same unbound Kit can be used in
// different windows and under parents with different effective modes.
type scope struct {
	inputs  modescope.Pair[patterns.Inputs]
	form    modescope.Pair[patterns.Form]
	palette *ui.Memo[*ui.Theme]
	base    controls.Kit
}

type binding struct {
	id     string
	mode   Mode
	base   controls.Kit
	styles desktop.Styles
	skin   *desktop.Skin
	delay  time.Duration
}

var bound = ui.NewThemeKey[Kit]()

// New selects a design without filesystem access. The default is Cove.
func New(o Options) (Kit, error) {
	if o.Theme == "" {
		o.Theme = "cove"
	}
	resolve := o.Resolve
	if resolve == nil {
		resolve = desktopstyle.Builtin
	}
	skin, ok := resolve(o.Theme)
	if !ok {
		return Kit{}, fmt.Errorf("dui: unknown theme %q", o.Theme)
	}
	return FromSkin(skin, o)
}

// FromSkin mounts a previously compiled skin, including a themefile.Package's
// Skin. Options.Theme is its display identifier. Resolve is not called.
func FromSkin(skin desktop.Skin, o Options) (Kit, error) {
	if o.Mode != System && o.Mode != Light && o.Mode != Dark {
		return Kit{}, fmt.Errorf("dui: unknown mode %q", o.Mode)
	}
	if o.Host.Opacity != nil {
		level := *o.Host.Opacity
		if level < 0 || level > 100 {
			return Kit{}, fmt.Errorf("dui: opacity must be in [0,100]")
		}
		o.Host.Opacity = &level
	}
	build := func(mode Mode) (*binding, error) {
		kit, err := skin.Kit(string(mode))
		if err != nil {
			return nil, err
		}
		if o.Host.InterfaceFont != "" {
			kit = kit.WithInterfaceFont(o.Host.InterfaceFont)
		}
		if o.Host.MonospaceFont != "" {
			kit = kit.WithMonospaceFont(o.Host.MonospaceFont)
		}
		if o.Host.Opacity != nil && o.Host.SurfaceOpacity == nil {
			kit = kit.WithSurfaceOpacity(*o.Host.Opacity)
		}
		if skin.Material() == "opaque" {
			kit = kit.WithOpaqueOverlays()
		}
		styles, err := desktop.FromSkin(skin, string(mode), theme.Select(string(mode)), o.Host, o.KeyboardFocus)
		if err != nil {
			return nil, err
		}
		return &binding{id: o.Theme, mode: mode, base: kit, styles: styles, skin: &skin, delay: o.TooltipDelay}, nil
	}
	if o.Mode != System {
		b, err := build(o.Mode)
		if err != nil {
			return Kit{}, err
		}
		return fixed(b), nil
	}
	l, err := build(Light)
	if err != nil {
		return Kit{}, err
	}
	d, err := build(Dark)
	if err != nil {
		return Kit{}, err
	}
	return Kit{light: l, dark: d}, nil
}
func fixed(b *binding) Kit { return Kit{light: b, dark: b} }

// Current resolves the owning scope during view construction, including
// inside a popup. Keep the result for callbacks that run after construction.
// A controls.Kit.Scope also works, using its component recipes directly.
func Current() Kit {
	c := ui.Current()
	p := ui.Untrack(c.Theme)
	if k, ok := bound.Lookup(p); ok {
		return k
	}
	mode := Light
	if p.Dark {
		mode = Dark
	}
	base := controls.Current(c)
	id, _ := base.DesktopPreset()
	return fixed(&binding{id: id, mode: mode, base: base, styles: desktop.FromRecipe(base, theme.Select(string(mode)), desktop.Options{}, nil)})
}

// local also covers kit.TextField inside kit.Scope, not just Current().
// Capture the owner while building: event and paint callbacks need not
// run with the original element as the current parent.
func (k Kit) local() Kit {
	if k.light == nil {
		return Current()
	}
	if k.light != k.dark && k.owner == nil {
		if parent, ok := bound.Lookup(ui.Untrack(ui.Current().Theme)); ok && parent.light == k.light && parent.dark == k.dark {
			return parent
		}
	}
	return k
}

func (k Kit) active() *binding {
	k = k.local()
	if k.light == k.dark {
		return k.light
	}
	var dark bool
	if k.owner != nil {
		dark = k.owner.palette.Get().Dark
	} else {
		dark = ui.Current().Theme().Dark
	}
	if dark {
		return k.dark
	}
	return k.light
}

// Scope mounts children once. System changes the palette and component
// paint in place, keeping focused editors, selection and IME preedit alive.
func (k Kit) Scope(children func()) ui.Element {
	c := ui.Current()
	if k.light == nil {
		k = Current()
	}
	if k.light != k.dark {
		parent, nested := bound.Lookup(ui.Untrack(c.Theme))
		dark := ui.NewMemo(func() bool {
			if nested {
				return parent.Mode() == Dark
			}
			return c.Theme().Dark
		})
		lightBase, darkBase := k.light.base, k.dark.base
		k.owner = &scope{
			inputs: modescope.NewPair(dark, k.light.styles.Inputs, k.dark.styles.Inputs),
			form:   modescope.NewPair(dark, k.light.styles.Form, k.dark.styles.Form),
			palette: ui.NewMemo(func() *ui.Theme {
				if dark.Get() {
					return darkBase.ScopedTheme(c)
				}
				return lightBase.ScopedTheme(c)
			}),
		}
	}
	el := ui.Themed(func() *ui.Theme {
		var t *ui.Theme
		if k.owner != nil {
			t = modescope.Palette.With(k.owner.palette.Get(), k.owner.palette)
			t = modescope.Widgets.With(t, []any{k.owner.inputs, k.owner.form})
		} else {
			t = k.light.base.ScopedTheme(c)
		}
		t = bound.With(t, k)
		if k.light.delay != 0 {
			t.TooltipDelay = k.light.delay
		}
		return t
	}).Style(s.Background(s.Transparent))
	el.Children(func() {
		if k.owner != nil {
			k.owner.base = controls.Current(c)
		}
		children()
	})
	return el
}

// Name identifies the current design. A bare MyGo palette has no name.
func (k Kit) Name() string {
	if k.light == nil {
		k = Current()
	}
	return k.light.id
}

// Mode returns the effective light or dark mode. Read it from a binding
// to follow System changes in a mounted scope.
func (k Kit) Mode() Mode { return k.active().mode }

// Controls captures the owning scope. Retained paint follows its palette.
func (k Kit) Controls() controls.Kit {
	k = k.local()
	if k.owner != nil {
		return k.owner.base
	}
	return ui.Untrack(k.active).base
}

// Desktop supplies typed compositions for this scope. Use the facade's
// controls for live palette bindings. Re-read Desktop in a mode binding
// when projecting additional layout or paint from a desktop adapter.
func (k Kit) Desktop() desktop.Styles {
	k = k.local()
	styles := ui.Untrack(k.active).styles
	if k.owner == nil {
		return styles
	}
	return scopedDesktop{Styles: styles, scope: k.owner}
}

type scopedDesktop struct {
	desktop.Styles
	*scope
}

func (d scopedDesktop) Inputs() *patterns.Inputs { return ui.Untrack(d.inputs.Current) }
func (d scopedDesktop) Form() *patterns.Form     { return ui.Untrack(d.form.Current) }

// Skin reports the bound skin. Raw palettes and standalone recipes have none.
func (k Kit) Skin() (desktop.Skin, bool) {
	if k.light == nil {
		k = Current()
	}
	skin := k.light.skin
	if skin == nil {
		return desktop.Skin{}, false
	}
	return *skin, true
}

// Material reports the effective fallback for this window and its live
// accessibility preferences. Applying any system backdrop is a host action.
func (k Kit) Material(env desktop.Environment) desktop.MaterialReport {
	b := k.active()
	if b.skin == nil {
		base := b.base.Theme(ui.Current()).Background
		return desktop.MaterialReport{Requested: "opaque", Effective: "opaque", Status: "supported", Fallback: [4]uint8{base.R, base.G, base.B, 255}}
	}
	p := ui.Current().Preferences()
	env.ReduceTransparency = env.ReduceTransparency || p.ReduceTransparency
	env.HighContrast = env.HighContrast || p.HighContrast
	result, _ := b.skin.ResolveMaterial(string(b.mode), env) // validated mode on construction
	return result
}
