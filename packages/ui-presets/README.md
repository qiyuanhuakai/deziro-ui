# Deziro UI theme presets

This module distributes the six Deziro UI themes for MyGo Native. Each
theme supports light and dark mode.

## Scoped recipes

Use `recipes.Read` to load a compiled theme with the MIT Native controls.

```go
import (
	"bytes"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/recipes"
)

data, err := recipes.Read("macos")
if err != nil {
	return err
}
resolved, err := controls.ReadCompiledTheme(bytes.NewReader(data))
if err != nil {
	return err
}
kit, err := resolved.Kit("light")
if err != nil {
	return err
}
```

Mount `kit.Scope(c)` around the view. The MIT loader uses only the Go
standard library and embeds **all six** files, each with its own license.

* FlatWhite (`macos.json`), `liquid-glass.json` and `scifi.json` are MIT.
  Include [LICENSE-MIT](recipes/LICENSE-MIT) with standalone copies.
  For a Native application using only these recipes, import
  `github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themes` and call
  `themes.Read` instead. This entry was added after v0.7.3.
* `retro.json`, `mica.json` and `acrylic.json` retain GPL-3.0-only and
  attribution to DezirClip and tiez-clipboard.

To draw a native numeric setting with a built-in theme's authored geometry
and focus paint, pass `recipes/native.NumberField(id, mode)` as the
`Appearance` in `controls.NumberFieldOptions`, then call
`controls.CommitNumberField`. The host validates and saves the value.

For an authored two-level context menu, return `recipes/native.ContextMenu(id, mode)`
from `controls.ContextMenuOptions.Appearance` when calling
`controls.AttachStyledContextMenu`. The appearance and actions resolve when
the menu opens.

Use `recipes/native.TagSuggestions(id, mode)` as the appearance for
`controls.StyledTagSuggestions` when preserving a built-in suggestion
panel's heading, row, status and retry styles.

`recipes/native.CardActions(id, mode)` supplies both toolbar layouts and
their button states to `patterns.StyledCardActions` and
`patterns.StyledCompactCardActions`.

Use `patterns.NewForm(native.Form(id, mode), font, opacityReader)` for
a navigation rail, collapsible sections, responsive grids and labeled
rows, toggles, wrapping choices and segmented controls. Import `native` from `ui-presets/recipes/native`. Keep the selected
page, column count, open signals and field values in the host. The
[project settings example](../../scripts/fixtures/native-controls/preset-recipes.go)
exercises all six built-ins with independent help, selection, group and
option disabling, and keyboard actions.

## Catalogs and imported CSS

Use `presets.Select(id, mode).Tokens()` for palette access. For saved CSS,
use `presets.Imported(id, mode, css)` and pass `csscompat.Options` to
`Preset.CSSStyles`. The [imported form](../../scripts/fixtures/native-controls/legacy.go)
uses this path and checks the input, toggle and commit behavior.
See the [v0.7 migration guide](../../docs/migration-0.7.md) for alternatives
to `Preset.Kit()`.

`retro`, `mica`, `acrylic`, `liquid-glass`, `macos`, and `scifi` each accept
`light` and `dark`. FlatWhite, Liquid Glass, and Sci-Fi are original
designs by qiyuanhuakai. The other themes build on upstream styles. Each
desktop appearance catalog also includes shared Web control styles.
These catalogs and `recipes/native` remain GPL for all six themes.

The native comparison gallery is under `cmd/dzc-ui-gallery`. See the top-level
README for screenshots and reproduction commands.

`presets.ReadRecipe` continues to return the same compiled data as
`recipes.Read`. New scoped consumers can import the smaller recipe entry
directly.
