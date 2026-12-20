# Reviewing a legacy DezirClip CSS theme

The review tool reads a DezirClip v1 CSS theme export and an authored base with
the same base ID. It writes a separate review to a new file.

```sh
node scripts/review-legacy-theme.mjs legacy.json base-author.json review.json
```

The review records the legacy ID and input SHA-256, the base ID, revision and
license, any diagnostics, and the proposed author descriptor in `recipe`.
The descriptor keeps the legacy ID. `convertible` means the declared inputs
fit the supported mapping below. `partial` means the proposed palette is
available for preview and remaining rules need attention. `blocked` means the
review could not produce a valid portable descriptor. The command requires
a new output file, and publishing or selecting a theme is a separate host
operation.

Keep the original export and the review with the derived recipe. The legacy
format carries no license field. The proposed descriptor records
`NOASSERTION` and the review records the declared base license. The source
terms continue to apply to GPL-derived base data.

## Supported mapping

| Legacy variable | Portable role |
| --- | --- |
| `--dc-surface-window`, `--dc-surface-input`, `--dc-surface-raised` | Background, control surface and popup |
| `--dc-surface-panel` | Default Card fill |
| `--dc-text-primary`, `--dc-text-secondary`, `--dc-text-on-accent` | Normal, muted and on-accent text |
| `--dc-border`, `--dc-accent`, `--dc-accent-soft` | Border, accent and selection |
| `--dc-success`, `--dc-warning`, `--dc-danger` | Status colors |
| `--dc-radius` | One radius from 0 to 32 logical pixels |

The adapter understands the product's `theme-custom` class on the document
root and body, including `light-mode` and `dark-mode` qualifiers. It applies
specificity, declaration order and `!important` within each supported
element. Root values resolve on the root before being inherited by the body.
Simple custom-property references use those values, a supported base role
or an explicit fallback. Cycles and unresolved references produce diagnostics.

Colors use hex or integer RGB channels with an optional alpha from 0 to 1.
Alpha is stored in the portable eight-digit color representation. The
authored base provides any omitted roles and the opaque popup fallback.
A panel color can replace the default card gradient. If just one mode
supplies a panel color, both gradient stops use that color in that mode
and the other mode keeps its original endpoints.

Element selectors, layouts, keyframes and conditional rules are reported at
their source locations for manual review. The scoped consumer loads the
resulting tokens and recipes as data. For themes that still need legacy layout
or unsupported rules, DezirClip's original legacy window remains the
compatibility path.

The packaged React and Native fixtures both consume a palette translated
from a legacy export. The example maps the Mica base ID to a separate
authored test palette.

The [FlatWhite author descriptor](../design/theme-recipes/flatwhite.json)
keeps the stored theme ID `macos` and targets the scoped Button, Field, Card,
Dialog and Menu in both modes. Its colors and corner sizes use the existing
FlatWhite window palette, settings cards, backup controls and tag menu as
references. The standalone descriptor and its compiled JSON are [dual licensed](../LICENSE.md).
Recipes can set a corner radius on the default state of each
component. The shared radius supplies the remaining defaults.

The [Liquid Glass author descriptor](../design/theme-recipes/liquid-glass.json)
uses the existing light and dark settings, backup and tag-menu colors for the
same scoped controls. Its overlay samples the backdrop with a 0.8-DIP blur
and a strength of 0.14. The dialog uses a translucent tint at roughly 65%
opacity so the title remains readable over both dark and light backdrops.
The host can choose an opaque fallback. Themes that
omit the optional `blurStrength` use full-strength blur. The standalone
descriptor and its compiled JSON are [dual licensed](../LICENSE.md). The legacy multilayer edges and host-specific
window layout remain part of the compatibility CSS.

The dual-licensed [Sci-Fi author descriptor](../design/theme-recipes/scifi.json) uses
the existing mint and cyan modes, rounded console surfaces, and diagonal
control gradients. Buttons, menu items and cards can declare a two-stop
`gradient` with named `from` and `to` colors and an `angle` in degrees
clockwise from up. A state can supply either a gradient or a solid fill.
States that only change text or border keep the preceding fill. The scoped
recipe uses a higher-contrast focus color in light mode. The scoped window
uses the diagonal base gradient and tinted shadow. Its interface uses
0.26 DIP of letter spacing. The legacy radial lighting and grid textures
remain available through the compatibility CSS.

The [Retro descriptor](../design/theme-recipes/retro.json) carries the square
button outline, thick border, and hard shadow that changes between rest,
hover and press. [Mica](../design/theme-recipes/mica.json) and
[Acrylic](../design/theme-recipes/acrylic.json) keep their separate card tints
and dark gradients. Their scoped dialog uses a 20-DIP blur in light mode.
In dark mode Mica uses 22 DIP with 1.5 saturation, and Acrylic uses 26 DIP
with 1.6 saturation. Their menus use the select-menu tint without blur.
Retro, Mica and Acrylic carry the existing GPL-3.0 licensing and retain the
upstream attribution in the package notice.

Button, field, card and popup recipes accept a `shadow` with horizontal and
vertical offsets, blur in DIP, and a named color role. A transparent shadow
clears the previous state's shadow. A dialog or menu can override the theme's
blur via a `backdropBlur` length role. The optional `backdropSaturation` token
sets the saturation multiplier for blurred backdrops. Both effects are
disabled for opaque popup fallbacks.

Run `node scripts/compile-builtin-themes.mjs` after editing an author
descriptor. It refreshes six React recipes, eight Go presets and the
five dual-licensed originals in [Native themes](../packages/ui-native/themes).
Cove and Folio add [Native descriptors](native-skins.md) only. CI checks
each copy against its author source. See [file licenses](../LICENSE.md)
for the separate GPL desktop outputs and earlier release boundary.
Independent consumers load the React JSON export or the Go preset's embedded
bytes, alongside fixtures that supply their own recipes to the independent Native controls.

The [Native palette source](../design/native-palette.json) shares compatible
semantic values with the six compiled themes and explicitly declares
compatibility sizes, palette differences and window tint. Native widget
appearance comes from the corresponding author files.

Native presets use [the search appearance source](../design/native-search-appearance.json)
for the clipboard, character, tag contents, tag rail, and tag picker search
fields. Each mode shares its field paint across the five layouts and reads
the interface font from the compiled theme. The compiler writes these styles
to the GPL preset package. Imported
CSS can still override its clipboard search field through the existing preset
adapter. Portable themes continue to use the public field recipe.

Native backup dialogs use [the backup appearance source](../design/native-backup-appearance.json).
It declares dialog sizing, opacity stops, and styles for backup fields,
radio choices, overwrite confirmation, and actions. Focus, hover, selected,
and disabled styles inherit their base control. The dialog width cap, preview
height cap, and control heights describe layout. The sampler no longer
records gallery sizes for these controls.

Native presets compile the window header, toolbar row, title and action
button states from [the header appearance source](../design/native-header-appearance.json).
Each theme defines shared geometry and per-mode paint. Button states
inherit geometry and reuse the active and hover paints where applicable.
The imported CSS adapter uses the same catalog for its supported
`header` and `.header-title` overrides.

Native settings switches use [the switch appearance source](../design/native-switch-appearance.json).
It declares the outer dimensions, thumb positions, captions, paint and
disabled opacity for the six built-in themes. Settings rows supply their
own layout and typography.

The [history card appearance source](../design/native-card-appearance.json)
defines the Native standard and compact frames, selection paint, and
pointer states. The frames take their width from the host. The CSS
adapter applies supported card overrides to the compiled base.

Native character pickers use [the character appearance source](../design/native-character-appearance.json)
for tabs, glyph tiles, favorite cards and their interaction states. The
layout calculates its columns from the available space. The author data
supplies paint, spacing, control heights and the favorite hint width cap.

The [field appearance source](../design/native-field-appearance.json)
defines Native text and numeric inputs, including their focus paint,
padding and translucent fill stops. The standalone multiline field uses
the text field appearance. Hosts choose the input width.

Ordinary Native editors and confirmation dialogs use [the modal appearance source](../design/native-modal-appearance.json).
It defines panel width caps, minimum heights, backdrop and title paint,
editor fields, close glyphs and confirmation actions. The layouts share
base paint, including the Liquid Glass opacity stops and inset shadows.

Native menus use [the menu appearance source](../design/native-menu-appearance.json).
The six presets define root and submenu paint, widths, and normal and
active rows. Menu placement, scroll limits, and focus remain part of the
shared Native menu behavior.

The [tag appearance source](../design/native-tag-appearance.json) defines
Native tag toolbar actions, navigation picker triggers, shared rail
choices, batch selection controls, tagged history rows and search
suggestions. Related buttons share their appearance with per-mode
overrides. The existing picker and list controls supply filtering,
keyboard navigation and selection state.

The [settings appearance source](../design/native-settings-appearance.json)
defines Native section cards and entrances, choice cards and segments,
field spacing and labels, disclosure controls, and data and footer actions.
The settings host supplies the width, selected values and available sections.

The [select appearance source](../design/native-select-appearance.json)
defines Native select triggers, query typography, popup material,
and option paint for ordinary and searchable selectors. A searchable
selector uses its field width for the popup and keeps its committed
value when the user edits or dismisses the query.

The [privacy appearance source](../design/native-privacy-appearance.json)
defines rule cards, inline confirmation actions, detection options, and
the resizable application exclusion and pattern editors. The host owns
rule confirmation, preference updates and protection decisions.

The [shortcut appearance source](../design/native-hotkey-appearance.json)
defines recorder rows, keycaps, conflict messages and the dedicated
remove control. The host owns shortcut capture, registration and removal.

The [support appearance source](../design/native-support-appearance.json)
defines the Native window content fill, scroll-to-top control, slider
track and focus outline, and help affordance. Gallery fixtures supply
their own padding. The deprecated preset method still returns the
original values for existing callers.

All six recipes cover the scoped Button, Field, Card, Dialog, Menu and Tabs.
Tabs use their own `tab` recipe for the fill, text and border at rest,
when selected, hovered or pressed, and when disabled. Set the corner radius
on the default state and use the optional `tabHeight` and `tabBorderWidth`
tokens to size the controls. Existing recipes without a tab entry continue
to inherit the button paint.
When a theme sets `tabSurfaceOpacityReference`, the host's surface opacity
scales the default fill's alpha relative to that percentage. Liquid Glass
uses a reference of 65. The separate selected paint keeps its own alpha.
React passes the setting to `ThemeRoot` and Native uses `Kit.WithSurfaceOpacity`.
All six author descriptors carry their interface font stacks in `fontFamilies`.
Use one to eight local family names or generic fallbacks, in display order.
Each mode can supply its own stack. A change to the stack updates the React
layout identity so that virtual lists can restore their reading position. Native
uses the same order within the themed scope. Both renderers resolve fonts from
the host environment.
The host can apply a selected interface font through
`--deziro-font-family-override` in React or `Kit.WithInterfaceFont` in Native.
Clearing the override restores the recipe stack.

Use `monospaceFontFamilies` for the separate fixed-width text role. It resolves
by mode and shares the same ordered-name validation. React fields opt in with
`monospace`, and other scoped text can use the `deziro-monospace` class.
Native fields opt in with `FieldOptions.Monospace`, and other controls can read
`Kit.MonospaceFont()`. The host can set `--deziro-font-monospace-override` or
`Kit.WithMonospaceFont` independently. Themes without this role use the
renderer’s generic monospace family.

The scoped `window` recipe describes the local surface. Use the React
`WindowSurface` inside `ThemeRoot`, or `kit.WindowSurface(c).Children(...)`
in Native. The host supplies the width, layout, background content and OS
window appearance. All six authored themes provide a window surface in both
modes. Retro keeps the hard shadow, FlatWhite uses a solid rounded surface,
and Liquid Glass, Mica and Acrylic use separate tints and blur treatments.
Mica and Acrylic specify shell blur and saturation independently of dialogs.

The optional `opaqueFill` role on a window, dialog or menu must resolve to
an opaque color. Reducible backdrops use that color when the host selects
an opaque appearance or the OS requests reduced transparency. The React
renderer also uses it when backdrop filters are unavailable. Forced colors
use the browser's Canvas and CanvasText. In Native, scoped controls respond
to MyGO's live high-contrast and text-scale signals.

Native `RadialMenuWithReducedMotion` and `PickerStyle.WithReducedMotion`
apply to one pattern instance. They settle the library's radial highlight
and picker row color changes immediately while neighboring patterns keep
their transitions. Both patterns also follow the live desktop reduce-motion
preference. The local options affect only these library-owned transitions.
MyGO's setting for transitions supplied by the host still applies to the
whole window, and a host can suppress an individual element transition
with `ui.Animate(nil)`.

`letterSpacing` is optional and can be overridden per mode. React inherits
it inside the theme. Native applies it to built-in controls and exposes
`Kit.LetterSpacing()` for host-drawn labels.

Author `tokens.typography` supplies named text roles. Each value sets a
`weight` in steps of 100 from 100 through 900 and a unitless `lineHeight`
from 1 through 2. A mode can replace a complete role. A recipe references
the role in its default paint, keeping text geometry stable while it changes
interactive state. Both renderers apply those metrics to action and tab
labels, field values, choice labels, and dialog titles. In a React
`DialogView`, a title uses this treatment when it is an `h2` directly
inside the standard dialog content element. Host-rendered card and window
content own their typography and layout. An omitted role preserves the
renderer or consumer's existing defaults.

Saved Web CSS and the compiled Native compatibility catalog supply
detailed layout and product-specific effects. See the
[architecture specification](specs/general-purpose-multitheme-library.md)
for the six-theme migration and parity requirements.
