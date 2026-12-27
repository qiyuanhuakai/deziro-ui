# Deziro UI theme presets

Version 0.10.0 provides eight MyGo themes in light and dark modes. Six
are shared with React. Cove and Folio are Native designs.

```sh
go get github.com/qiyuanhuakai/deziro-ui/packages/ui-presets@v0.10.0
```

| Name | ID | Materials and controls |
| --- | --- | --- |
| Cove | `cove` | Diffused background with opaque fallback, capsule search, circular buttons, split switches and raised cards with a uniform 16 DIP radius |
| Folio | `folio` | Solid paper, underlined search, bare tools, square checkboxes and ruled rows |
| Sci-Fi | `scifi` | Opaque console with a gridded header, chamfered frames, selection marks and binary switches |
| FlatWhite, Liquid Glass | `macos`, `liquid-glass` | Original palettes and their existing detailed desktop appearances |
| Retro, Mica, Acrylic | `retro`, `mica`, `acrylic` | Upstream-derived desktop appearances |

Use `recipes.IDs()` for the installed list and `native.Desktop(id, mode,
desktop.Options{}, nil)` for ready-to-use controls. When
`skin, ok := native.Skin(id)` succeeds, the preset also provides a window
material via `skin.Backdrop(mode, systemAvailable)`. The host enables
the actual OS backdrop. Use `recipes.ReadSkin(id)` for the portable Native
descriptor and `skin.Appearance(mode)` for independent paint data.

## Native Explorer

Run `go install github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/cmd/deziro-explorer@v0.10.0`.
Start `deziro-explorer` or print the supported component IDs with `deziro-explorer -list`.
The [Explorer guide](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.0/docs/explorer.md) covers headless previews and local packages.
In an application, use `dui.New(dui.Options{Theme: "retro", Resolve: native.Skin})`
and handle its error. Use `native.CompileSkin` for all eight control sets.

## Named controls and offline packages

All eight designs expose both `recipes.Read` and `recipes.ReadSkin`.
For author-supplied JSON, parse the palette with `controls.ReadCompiledTheme`
and call `native.CompileSkin(compiled, rawSkin, paint.Options{})`.
For `.dezirotheme` use `native.PackageCompiler().Read(reader, paint.Options{})`.
Call `desktop.FromSkin` with the resulting skin and `presets.FromSkin`
for the matching host palette. [Control sets](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.0/docs/native-skins.md#built-in-skins-in-v0100)
are optional and independent of `extends`. The complete preset catalog
includes GPL-licensed data. Preserve the licenses when redistributing.

## Scoped recipes

Use `recipes.Read` to load a compiled theme with the Native controls.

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

Mount `kit.Scope(c)` around the view. The loader uses only the Go
standard library and embeds **all eight** recipes with their file licenses.

* FlatWhite, Liquid Glass, Sci-Fi, Cove and Folio are available under
  MITNC-1.0 or GPL-3.0-only. Include [both texts](recipes/LICENSE-ORIGINALS)
  with the original files. Using the full preset module under GPLv3
  does not add the MITNC exclusion. For an application using only the
  five original designs, import
  `github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themes`.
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
[project settings example](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.0/scripts/fixtures/native-controls/preset-recipes.go)
exercises all eight built-ins with independent help, selection, group and
option disabling, and keyboard actions.

## Catalogs and imported CSS

Use `presets.Select(id, mode).Tokens()` for palette access. For saved CSS,
use `presets.Imported(id, mode, css)` and pass `csscompat.Options` to
`Preset.CSSStyles`. The [imported form](../../scripts/fixtures/native-controls/legacy.go)
uses this path and checks the input, toggle and commit behavior.
See the [v0.7 migration guide](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.0/docs/migration-0.7.md) for alternatives
to `Preset.Kit()`.

`retro`, `mica`, `acrylic`, `liquid-glass`, `macos`, and `scifi` each accept
`light` and `dark`. FlatWhite, Liquid Glass, and Sci-Fi are original
designs by qiyuanhuakai. The other themes build on upstream styles. Each
desktop appearance catalog also includes shared Web control styles.
The six historical compatibility catalogs retain their GPL licenses. Loader files and independent recipes have their own notices.

The native comparison gallery is under `cmd/dzc-ui-gallery`. See the top-level
README for screenshots and reproduction commands.

`presets.ReadRecipe` continues to return the same compiled data as
`recipes.Read`. New scoped consumers can import the smaller recipe entry
directly.
