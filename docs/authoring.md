# Create a portable theme

One author JSON file produces two modes in one compiled file. Use it in
[React](../examples/react) and [Native](../examples/native). The
[component table](components.md) says which components consume each role.

## 1. Set up the compiler

The compiler lives in the repository. The published UI packages load
its output. Use Node 22.13 or newer and pnpm 11.0.9. From an empty
directory, use the release compatible with the examples.

```sh
git clone --depth 1 --branch v0.10.1 https://github.com/qiyuanhuakai/deziro-ui.git compiler
cd compiler
pnpm install --frozen-lockfile
```

The pinned checkout supplies the [v1 schema](../design/theme-author.schema.json)
and compiler. The two reading-list projects linked above were added after
that tag. Copy the current example directories separately. If you already
have this checkout, run the install step at its root and use it directly.

## 2. Write a minimal theme

Save the following complete document as `paper.json` in the compiler
directory. Both modes are required. Empty mode objects inherit all base
tokens, so this first test has identical palettes in the two modes.
Choose the license for your own work and distribute its terms alongside the
compiled file. The example uses the [originals license](../LICENSE.md).

```json
{
  "format": "deziro-theme",
  "schemaVersion": 1,
  "id": "paper",
  "revision": "1",
  "name": "Paper",
  "author": "Example team",
  "license": "LicenseRef-MITNC-1.0 OR GPL-3.0-only",
  "tokens": {
    "colors": {
      "background": "#f5f7fa", "surface": "#ffffff", "popup": "#ffffff",
      "text": "#162134", "muted": "#48576d", "border": "#70829c",
      "accent": "#1853a3", "onAccent": "#ffffff", "focus": "#144787",
      "selected": "#e2eeff", "success": "#147047", "warning": "#825215", "danger": "#a12a33"
    },
    "lengths": {
      "radius": { "value": 8, "unit": "dip" },
      "blur": { "value": 0, "unit": "dip" },
      "borderWidth": { "value": 1, "unit": "dip" }
    }
  },
  "modes": { "light": {}, "dark": {} },
  "recipes": {}
}
```

Use a lowercase, hyphenated ID and record the actual author, license
and revision. The ID stays stable when a palette changes. The author
schema rejects unknown keys. The compiler also checks the required
roles after mode inheritance.

## 3. Compile and diagnose

```sh
node scripts/compile-theme.mjs paper.json theme.json
node scripts/compile-theme.mjs paper.json theme.json --check
```

The first command writes `deziro-compiled-theme` only after validation.
The second compares the exact generated file without replacing it. Keep
the original author JSON. Edit the author file and regenerate the output. For a worked theme, repeat these commands using
[Harbor](../examples/harbor.json) as the input.

| Diagnostic | Correction |
| --- | --- |
| Schema path such as `/tokens/lengths/radius` | Supply a numeric `value` and the literal unit `dip`. Use six or eight hex digits for colors. |
| `dark has no color token` or `unknown color` | Define the referenced role in base tokens or in every mode that uses it. |
| `token cycle` | Break the reported chain with a literal in the affected mode. |
| `popupFallback must be opaque` | Give `colors.popupFallback` an opaque color when `surface` has alpha. Component `opaqueFill` must also be opaque. |
| `cannot combine gradient and solid fill` | Choose one background for that state. A later solid fill replaces an earlier gradient. |
| Unsupported effect or typography | Check the matrix below and move renderer-only effects to an explicit adapter. |
| `Compiled theme has drifted` | Regenerate from the right revision and inspect the diff. |

On failure keep using the previous validated artifact. The CLI writes
through a temporary file. The React example uses a build-time import and
assumes trusted compiled data. Validate user input before activation.
Native additionally checks the compiled document and mode on load.

## 4. Add roles and states

Read [Harbor](../examples/harbor.json) alongside this table. Change its
`modes.dark.colors.tide`, then recompile. The dark `accent` follows the
alias. The light palette stays unchanged. Change `card.default.radius`
from `panelCorner` to `radius` to affect only the card corner.

| Role | Meaning |
| --- | --- |
| `background`, `surface`, `popup` | Window, ordinary controls and overlays. Color literals are `#RRGGBB` or `#RRGGBBAA`. |
| `text`, `muted`, `accent`, `onAccent` | Reading text, secondary text, primary fill and primary ink. A component can override either fill or ink. |
| `border`, `selected`, `focus` | Edge, selection and independent keyboard focus. Keep focus visible over invalid and selected states. |
| `success`, `warning`, `danger` | Semantic signals. For status badges provide `statusPositiveText`, `statusPositiveBackground`, `statusPositiveIndicator`, `statusNeutralText` and `statusNeutralBackground` separately. |
| `radius`, `borderWidth`, `blur` | Required length roles. Named lengths accept 0–64 logical pixels. The renderer handles device scale. |
| Optional lengths | `controlHeight` and `tabHeight` 24–64, `controlPadding` 0–32, `fontSize` 8–32 and `tabBorderWidth` 0–8. Compact control height scales by 5/6 and inline padding by 2/3. |
| Fonts | `fontFamilies` and `monospaceFontFamilies` are ordered arrays of family names. `letterSpacing` is a number from 0 to 4. Named `typography` entries pair a weight from 100 to 900 in steps of 100 with a unitless line height from 1 to 2. |

Use `{"ref":"role"}` for same-kind aliases in colors or lengths. Paint
entries take role names directly. Base and mode dictionaries merge by
role before aliases resolve. Each mode can replace a font stack. The
same recipe structure resolves separately for each mode.

State precedence runs from `default` through `selected`, `hover`,
`pressed` and `invalid` to `disabled`. Only states exposed by the control
participate. Disabled and busy controls skip hover and press paint.
Focus has a separate outline. Missing properties keep the applicable
earlier paint. Specify ink when a strong fill changes. Test the real ink
against the composited background in both modes, including both ends
of a gradient. The library checks active text at 4.5:1 and focus at 3:1.

| Recipe | Paint and geometry |
| --- | --- |
| `button`, `primaryButton`, `tab` | State colors, gradient, shadow, default radius and typography. |
| `field` | State colors, shadow, default radius and typography. |
| `menuItem` | State colors, gradient, default radius and typography. No shadow. |
| `card` | Default colors, radius, shadow and gradient. Interactive cards can override paint by state. The pattern or host supplies selection. |
| `dialog`, `menu` | Default colors, radius, shadow, backdrop and opaque fallback. Dialog typography applies to the title. |
| `window` | Default colors, radius, shadow, gradient and material settings. Native skips blur behind a gradient. |

Gradients use two color roles and a 0–360 degree angle. A shadow holds
`x`, `y` and `blur` in logical pixels and a color role. Component
`backdropBlur` refers to a length. `blurStrength` ranges from 0 to 1,
`backdropSaturation` from 0 to 3. A translucent surface reveals the
backdrop. A solid fill hides it. For reduced transparency or an opaque
host, overlays use their own `opaqueFill`, then `popupFallback`, then
opaque `surface`. A window defaults to its background. See
[renderer limits](support.md) for high contrast and unavailable effects.

## 5. Load in either renderer

For the React starter replace `src/theme.json`. With `resolveJsonModule`
enabled, a small local scope looks like this.

```tsx
import { Button } from "@deziro/ui-react/controls";
import { ThemeRoot } from "@deziro/ui-react/theme";
import "@deziro/ui-react/styles/core.css";
import theme from "./theme.json";

export function Preview({ mode }: { mode: "light" | "dark" }) {
  return <ThemeRoot theme={{ ...theme.modes[mode], mode }} density="comfortable">
    <Button tone="primary">Apply</Button>
  </ThemeRoot>;
}
```

Keep the component tree mounted on a mode change. Use `material="opaque"`
to test the opaque path. A document preset is optional. Custom themes
need no preset selector.

For the Native starter replace `theme.json` and rebuild. Read the compiled
file outside the render loop, keep the last good kit on errors and place
host-owned signals outside the theme branch.

```go
package main

import (
    "io"

    "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
    "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/desktop"
    "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func loadScope(src io.Reader, mode string) (controls.Kit, desktop.Styles, error) {
    compiled, err := controls.ReadCompiledTheme(src)
    if err != nil { return controls.Kit{}, nil, err }
    kit, err := compiled.Kit(mode)
    if err != nil { return controls.Kit{}, nil, err }
    return kit, desktop.FromRecipe(kit, theme.Select(mode), desktop.Options{}, nil), nil
}
```

Mount with `kit.Scope(c).Children(...)` or `kit.WindowSurface(c)`. Set
`kit = kit.WithOpaqueOverlays()` or `kit = kit.WithCompactControls()`
before creating the desktop adapter to test those variants. The
[Native guide](../packages/ui-native/README.md) shows a card and a dialog
using the same kit.

For a third-party control, add a qualified component such as
`community.audio.knob`. See the [part recipe](extensions.md) and
[Harbor source](../examples/harbor.json). Built-in component names remain
reserved. Use [Explorer](explorer.md) for complete Native packages.

## 6. Check a change

Run the [starter checks](../examples/README.md) with the same compiled
file. Try an invalid field, disabled action, keyboard-opened menu,
confirmation, narrow window and theme switch while editing. Check
legibility on light and dark content behind translucent panels. The
[legacy CSS guide](legacy-theme-migration.md) covers preserving and
reviewing saved user styles. The v1 compiler accepts author JSON only.
