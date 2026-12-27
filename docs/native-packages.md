# Offline Native themes in 0.10.2

## Try the Iris notebook

The [small viewer](../packages/ui-native/cmd/themeview) uses a synthetic
reading list, a form and local icons. It has no clipboard client, registry or
service. With Go 1.27.3 and the [MyGo desktop prerequisites](support.md),
install it once. The installed executable works offline. Use fresh output
paths. On Windows the executable has an additional `.exe` suffix.

```sh
go install github.com/qiyuanhuakai/deziro-ui/packages/ui-native/cmd/themeview@v0.10.2
themeview -write iris.dezirotheme
themeview iris.dezirotheme
themeview -png day.png iris.dezirotheme
themeview -dark -hover -phase 0.5 -png night.png iris.dezirotheme
```

Start with the [Iris author palette](../examples/iris.json) and the
[Native skin, compiled recipe and assets](../packages/ui-native/examples/iris).
The example uses no preset or geometry parent. To refresh the palette from
the repository root, install the locked dependencies and run

```sh
node scripts/compile-theme.mjs examples/iris.json packages/ui-native/examples/iris/recipe.json
```

## Use a package

In the module `github.com/qiyuanhuakai/deziro-ui/packages/ui-native`
import `themefile`, `paint`, `desktop` and `theme`. See
[the example writer](../packages/ui-native/examples/iris/iris.go).
Give `themefile.Pack` a `themefile.Document` and a slice of
`themefile.Input` with ID, relative package path and selected file bytes.
No path is read by the writer. It checks and reopens the archive.
Use `themefile.Read(reader, nil)` for independent recipes or
`themefile.ReadWithOptions` for a visibility signal and preview time.

```go
pkg, err := themefile.ReadWithOptions(reader, nil, paint.Options{Active: visible})
if err != nil {
    return err
}
report, err := pkg.Skin.ResolveMaterial(mode, desktop.Environment{Tint: true})
if err != nil {
    return err
}
styles, err := desktop.FromSkin(pkg.Skin, mode, theme.Select(mode), desktop.Options{}, nil)
if err != nil {
    return err
}
showWindow(styles, report)
```

Here `visible` is a host-owned function returning a boolean. `showWindow`
is the application's entry point. Compile both modes before replacing a
running theme. Keep the previous view on any error. Drop old package and
view references together. `ResolveMaterial` distinguishes supported,
approximate and fallback results. Pass only the effects available on that
window. System high contrast and reduced transparency override translucent
materials. The host provides any system backdrop or authorized image.

The full optional `ui-presets/recipes/native` module exposes
`native.PackageCompiler()`. Use its `Read(reader, paint.Options{})` and
`Pack(doc, inputs)` methods for the five named [control sets](native-skins.md)
and the six original geometry parents. The standalone viewer uses the core
compiler. It reports missing providers. Preserve [license notices](../LICENSE.md)
when distributing artwork.

## Archive version 1

A `.dezirotheme` is a bounded ZIP. Use stored or deflated regular files.
The mandatory UTF-8 `manifest.json` contains, for example,

```json
{
  "format": "dezirotheme",
  "version": 1,
  "id": "notebook",
  "entry": "theme.json",
  "author": "Notebook authors",
  "license": "GPL-3.0-only",
  "requires": ["recipe", "gradients"],
  "resources": []
}
```

Use a lower-case ASCII ID with digits and optional separating hyphens
(up to 48 bytes). The mandatory `theme.json` is a
`deziro-native-theme` document with `version: 3`, matching `id` and
`author`, a display `name`, the compiled `recipe` (including the same
license) and its `native` skin object. Optional `description`, `source` and
`notices` preserve provenance. Optional `components: "components.json"`
in the manifest splits out `controls`, `typography` or `layers` from
`native`. Each field must have a single owner. Application-specific window
layouts and actions belong in the host's own format.

Each resource has a unique `id`, `path`, MIME `type`, uncompressed `size`
in bytes and lower-case hexadecimal `sha256`. Use a relative path under
`assets/` with lower-case ASCII letters, digits, underscore and hyphen.
Use `.png`, `.webp` or `.svg`. The optional `preview.webp` is also a
declared resource. A skin references only the asset ID. A static SVG has one
`svg` with `xmlns` and `viewBox` and only filled path children. Use
`currentColor` or a six-digit hex fill and space-separated absolute
`M L Q C Z` commands. See the [example](../packages/ui-native/examples/iris/assets).
Scripts, style sheets, remote references, embedded images and XML
directives are rejected.

| Limit | Budget |
| --- | --- |
| Whole ZIP, expanded contents, member count | 8 MiB, 32 MiB, 128 |
| All JSON including manifest | 256 KiB |
| Bitmaps | 4096 per side, at most 16,777,216 pixels combined |
| Static SVG | 64 KiB per file |
| Description | 32 layers total, four shadows per surface |

## Drawing

The [machine-readable contract](../packages/ui-native/themecontract/native.json)
lists exact target states, parameters, capabilities, operators and limits.
The [shared fixtures](../packages/ui-native/themecontract/cases.json)
contain valid and invalid examples. Use `desktop.CheckCapabilities` to
report missing required effects before mounting.

- A layer has `target`, optional `state` and `paint`. Name colors in both
  palettes. Card and section programs can use a single normalized contour
  (up to 256 commands, starting with M and ending with Z), independent
  corners or a chamfer. The same outline clips fill, textures and strokes.
- Linear and radial paint use 2–16 ordered `{at,color}` stops. Use `grid`,
  `stripes`, `noise`, `texture` and `icon` for decoration. Outer shadows go
  behind the fill. Interior light, strokes and focus indicators follow.
  Input and content remain under the host's control.
- Set `transitionMs` from 0 to 500 and `easing` to `linear`, `ease-in`,
  `ease-out` or `ease-in-out`. A paint animation has `durationMs`,
  `loop` and 2–32 `keyframes` with normalized `at` and `value`. Use
  `paint.Options.Sample` to freeze a frame at a phase in [0, 1].
  Hidden views, reduced motion and offscreen widgets stop requesting frames.
- `expression` is prefix JSON with at most 64 nodes. For example
  `["clamp", ["mul", "width", 0.001], 0.1, 0.6]` controls opacity.
  Only normalized state weights, dimensions and time are available. Invalid
  runtime math uses the static opacity. No calls into the host are possible.
- `typography` styles `card`, `heading`, `detail` and `section`. Use local
  font families, size 8–32 DIP, weight in hundreds from 100 to 900, line height
  1–2.5 and tracking from −1 to 6 DIP. User font overrides retain priority.

The [Iris skin](../packages/ui-native/examples/iris/native.json) combines
a path, radial gradient, local texture, icon, shadow and hover animation.
Use its actual asset manifest and test fixed phases before distributing.
