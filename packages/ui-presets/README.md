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

Mount `kit.Scope(c)` around the view. The scoped entry embeds the generated
recipe files and uses only the Go standard library. The loader source is
MIT. Each theme file retains its declared GPL license.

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

## Legacy catalogs

The top-level `presets` package provides the built-in catalogs and the
adapter for imported CSS. Its palettes and widget appearance are compiled
from the shared theme descriptors and Native author files. Existing callers
can apply the catalog's Kit to the current MyGo UI context.

```go
import presets "github.com/qiyuanhuakai/deziro-ui/packages/ui-presets"

kit := presets.Select("macos", "light").Kit()
kit.Apply(c)
```

`retro`, `mica`, `acrylic`, `liquid-glass`, `macos`, and `scifi` each accept
`light` and `dark`. FlatWhite, Liquid Glass, and Sci-Fi are original
designs by qiyuanhuakai. The other themes build on upstream styles. Each
generated catalog also includes shared Web control styles.

The native comparison gallery is under `cmd/dzc-ui-gallery`. See the top-level
README for screenshots and reproduction commands.

`presets.ReadRecipe` continues to return the same compiled data as
`recipes.Read`. New scoped consumers can import the smaller recipe entry
directly.
