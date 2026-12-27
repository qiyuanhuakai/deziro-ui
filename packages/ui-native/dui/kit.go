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
type Kit struct{ light, dark *binding }

type binding struct {
	id     string
	mode   Mode
	base   controls.Kit
	styles desktop.Styles
	skin   *desktop.Skin
	delay  time.Duration
}

var bound = ui.NewThemeKey[*binding]()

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
	return Kit{l, d}, nil
}
func fixed(b *binding) Kit { return Kit{b, b} }

// Current resolves the owning scope during view construction, including
// inside a popup. Keep the result for callbacks that run after construction.
// A controls.Kit.Scope also works, using its component recipes directly.
func Current() Kit {
	c := ui.Current()
	p := ui.Untrack(c.Theme)
	if b, ok := bound.Lookup(p); ok {
		return fixed(b)
	}
	mode := Light
	if p.Dark {
		mode = Dark
	}
	base := controls.Current(c)
	id, _ := base.DesktopPreset()
	return fixed(&binding{id: id, mode: mode, base: base, styles: desktop.FromRecipe(base, theme.Select(string(mode)), desktop.Options{}, nil)})
}

func (k Kit) active() *binding {
	if k.light == nil {
		return Current().light
	}
	if k.light != k.dark && ui.Current().Theme().Dark {
		return k.dark
	}
	return k.light
}

// Scope mounts children under a local theme. Build application signals
// outside this function. Switching System between light and dark rebuilds
// only this subtree. Text scale and contrast leave the editors mounted.
func (k Kit) Scope(children func()) ui.Element {
	c := ui.Current()
	if k.light == nil {
		k = Current()
	}
	mount := func(b *binding) ui.Element {
		el := ui.Themed(func() *ui.Theme {
			t := bound.With(b.base.ScopedTheme(c), b)
			if b.delay != 0 {
				t.TooltipDelay = b.delay
			}
			return t
		}).Style(s.Background(s.Transparent))
		el.Children(children)
		return el
	}
	if k.light == k.dark {
		return mount(k.light)
	}
	root := ui.Column()
	root.Children(func() {
		ui.DynamicOn(func() bool { return c.Theme().Dark }, func(dark bool) {
			b := k.light
			if dark {
				b = k.dark
			}
			mount(b).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
		})
	})
	return root
}

// Name identifies the current design. A bare MyGo palette has no name.
func (k Kit) Name() string { return k.active().id }

// Mode returns the effective light or dark mode.
func (k Kit) Mode() Mode { return k.active().mode }

// Only a System kit needs to read window state while constructing a
// control. Leave Mode and Material reactive for use in live bindings.
func (k Kit) building() *binding {
	if k.light == k.dark {
		return k.active()
	}
	return ui.Untrack(k.active)
}

// Controls returns the recipes for the current build. Scope follows
// system mode changes, so constructing a child takes a snapshot only.
func (k Kit) Controls() controls.Kit { return k.building().base }

// Desktop exposes the desktop compositions without growing desktop.Styles.
func (k Kit) Desktop() desktop.Styles { return k.building().styles }

// Skin reports the bound skin. Raw palettes and standalone recipes have none.
func (k Kit) Skin() (desktop.Skin, bool) {
	skin := k.active().skin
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
