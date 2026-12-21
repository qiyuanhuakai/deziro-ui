# Native desktop skins

A skin adds control variants, state layers and a window material to one compiled
[Deziro theme](authoring.md). It can stand alone. The application owns
window creation, platform permissions, values, shortcuts, menus and actions.
A skin has no callbacks, resource paths, network access or executable code.
The React package continues to consume the portable recipe.

## Choose a desktop entry point

The v0.8.0 release introduced the explicit skin API. Version 0.8.1 adds
automatic desktop styles and two Native designs.

For a shipped design, read the compiled JSON with `controls.ReadCompiledTheme`
and select the light or dark kit. Use
`desktop.FromRecipe(kit, theme.Select(mode), desktop.Options{}, nil)`.
The returned form, inputs, cards and toolbar already know their design.

| Recipe | Automatic desktop treatment in ui-native |
| --- | --- |
| `macos` (FlatWhite) and `liquid-glass` | Original desktop shapes, states, panel treatments and window palette, including matching JSON embedded from v0.8.0 |
| `scifi`, `cove` and `folio` | The shipped Native variants, layers and density |
| Custom portable recipes | The portable rules and common desktop layout defaults |

Detection compares the actual light and dark modes at load time. It ignores
metadata and key order. Editing either mode keeps your custom recipe in
control. A complete preset catalog is optional. No CSS or extra paint code
is needed for the two original desktop designs. For your own material,
variants or layers use `desktop.FromSkin`. Explicit choices take precedence.
The host remains responsible for window creation and system blur.

## Install and load

```sh
go get github.com/qiyuanhuakai/deziro-ui/packages/ui-native@v0.8.4
```

This example uses an original palette. Pass your own compiled recipe
to the same reader to replace it. The `raw` argument is the skin object
below, separate from the palette.

```go
package example

import (
    "bytes"

    "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
    "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/desktop"
    "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
    "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themes"
)

func load(raw []byte) (desktop.Skin, error) {
    palette, err := themes.Read("macos")
    if err != nil { return desktop.Skin{}, err }
    recipe, err := controls.ReadCompiledTheme(bytes.NewReader(palette))
    if err != nil { return desktop.Skin{}, err }
    return desktop.CompileSkin(recipe, raw, nil)
}

func bind(skin desktop.Skin, mode string) (desktop.Styles, error) {
    return desktop.FromSkin(skin, mode, theme.Select(mode), desktop.Options{}, nil)
}
```

```json
{
  "material": "blur",
  "density": "relaxed",
  "transitionMs": 150,
  "controls": {
    "toggle": "split",
    "toolbar": "circle",
    "search": "capsule",
    "tabs": "pill",
    "cards": "floating"
  },
  "layers": [
    {"target":"card","state":"selected","paint":{"type":"stroke","color":"accent","widths":[1,1,1,1]}},
    {"target":"search","paint":{"type":"shadow","color":"border","x":0,"y":2,"blur":4}}
  ]
}
```

Compile once and retain the last good skin if input fails. Bind each window
with its current mode, host fonts, opacity and keyboard-focus reader.
Reuse the application signals when switching modes. For example,
`styles.Form().Toggle(c, enabled, "Show annotations")` keeps the same
accessible checkbox, keyboard handling and caller-owned value for all faces.
The caller owns any work triggered by the value change.

## What changes

| Optional field | Values | Where it applies |
| --- | --- | --- |
| `controls.toggle` | `switch`, `split`, `check`, `binary` | Form toggle, toggle field and switch face. Binary labels the two positions 0 and 1 |
| `controls.toolbar` | `button`, `circle`, `bare`, `console` | Header tools, scroll-to-top and ordinary or compact card actions. Console draws a grid and a width-dependent heading mark |
| `controls.search` | `field`, `capsule`, `underline` | Toolbar, standalone panel and navigation queries |
| `controls.tabs` | `segment`, `pill`, `line` | Filters, character tabs and segmented form choices |
| `controls.cards` | `card`, `floating`, `ruled` | Regular and compact item cards and section frames |
| `density` | `compact`, `regular`, `relaxed` | Tool and row sizes, section spacing, search, tabs and card insets |
| `transitionMs` | Integer from 0 to 500 | Transition duration in the scoped desktop patterns |
| `extends` | Host-approved ID | Optional sizes and radii from a geometry resolver |

The first value in each control row is the default. Default density is
`regular`. Omit timing to keep the host duration. Action-specific rules,
such as the check mark or a bare tool's underline, follow component paint.
Declared layers apply last. Custom form layouts and controls mounted directly
through a separate `controls.Kit` retain their own appearance.

The optional `ui-presets/recipes/native` package supplies `native.Geometry`
as the third argument to `CompileSkin`. Its six geometry sources contribute
tool size, search and tab height, and tool, card, section, search and tab radii.
Named variants can override these sizes. Missing parents fail compilation.
A parent never selects a material or substitutes its colors. Use
`native.Desktop(id, mode, options, focus)` for a complete historical appearance.
All of these routes implement `desktop.Styles`. Check the
[license boundaries](../LICENSE.md) before distributing preset data.

## Built-in skins in v0.8.4

The cross-renderer [Sci-Fi](../design/native-skins/scifi.json) and the
Native-only [Cove](../design/native-skins/cove.json) and
[Folio](../design/native-skins/folio.json) descriptors compile through the same
public path as an application skin. Both modules expose `IDs()`, `Read(id)`
and `ReadSkin(id)` from their respective data packages. The full
`ui-presets/recipes` catalog includes eight IDs. `ui-native/themes` includes
the five original designs. For the five cross-renderer presets without
a standalone skin document, `ReadSkin` reports `fs.ErrNotExist`.
Use `native.Desktop` for any of the eight. For a standalone skin,
`skin.Appearance(mode)` returns control paint by value for callers
building custom compositions. Keep interactive state in the mounted view.

## Window composition

`material` is required. The host can use system effects for `mica` and
`liquid-glass`. An `opaque` window requires no compositor. For `blur`,
supply a plain, softened underlay beneath the canvas when available.
The host must clip it to the window recipe's radius, converted from DIPs
at the current display scale. Disable any second system frame or tint.
The compatibility palette is independent of this choice. A theme does
not grant access to the desktop.

1. Call `skin.Backdrop(mode, systemAvailable)` and check the error.
2. Bind the result with `element.Material(backdrop)`. To react to changes,
   return a copy from `element.MaterialFunc`. Set `Opacity` to a percentage
   from 0 to 100. It scales the tint alpha. Set `OverImage` only when
   artwork has already been painted behind this element in the same window.
3. On a `blur` surface, the renderer casts a soft highlight and a subtle
   accent tint across the fill. An explicit window gradient takes priority.
   In-window artwork receives a Gaussian prefilter and a five-sample
   diffusion pass using the authored blur, strength and saturation.
   The controls above the material stay sharp. A missing compositor with no
   artwork, reduced transparency or an opaque skin selects the solid window
   fallback. Set the window recipe's `opaqueFill` to a solid role.
   High contrast selects a solid black or white window.
4. Use `skin.Window(mode, composited)` for the resolved fill, radius and
   border if the host draws its own chrome. The host controls shadow,
   clipping, native corners and the window border.

Cove uses one 16 DIP radius token for its window and cards. Both
ordinary and compact cards inherit that radius for every state. Omit a
`corners` layer to let the card recipe control all four corners. A host
can reuse the window recipe for a pinned preview or a list popover.

MyGo compares consecutive material values. From v0.8.2, the backdrop holds
only comparable paint data. It can be copied by value and returned directly.
The following also works with v0.8.0 and v0.8.1. The fresh pointer avoids
comparing the older backdrop's non-comparable fields.

```go
opacity := ui.NewSignal(65)
element.MaterialFunc(func() ui.Material {
    current := backdrop
    current.Opacity = opacity.Get()
    return &current
})
```

Keep the previous snapshot immutable. Mutating one shared pointer can hide a
change from MyGo. Transparent windows can keep their transparent background
when displaying `patterns.StatusBadge`. The badge uses the local control
surface and the current light or dark palette for an opaque, readable fill.
Use `form.StatusBadge` or `form.StatusActions` for the recipe's status roles.

## Layer contract

Lengths are logical pixels. Inputs are bounded to 256 KiB and 32 layers.
Colors name roles that exist in **both** compiled palettes.

| Paint | Fields and limits | Composition |
| --- | --- | --- |
| `stroke` | `color`, `widths` in top, right, bottom, left order, each 0–4 | Last matching stroke wins |
| `corners` | `radii` clockwise from top left, each 0–64 | Last matching corner set wins |
| `chamfer` | `size` from 1 to 16 and a `color` role for the marks, on `card` and `section` only | Cuts the upper-right and lower-left corners. The last shape (`corners` or `chamfer`) wins. Independent strokes meet halfway along each diagonal |
| `shadow` | `color`, `x` and `y` from −16 to 16, `blur` from 0 to 32, optional `spread` from −8 to 8 and `inset` boolean | Up to four declarations per target, stacked after the recipe shadow |

Every target accepts `default` (also used when state is omitted).
`card` and `toolbar` accept `hover`, `pressed` and `selected`.
`section` and `tab` also accept `selected`. For a section this means
expanded. `search` accepts only the default. The renderer applies resting
layers before matching states. No state may alter the action, focus target
or selection owner. Unsupported targets, states, paints, unknown fields
and out-of-range lengths fail compilation.
