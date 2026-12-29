# Upgrade to Deziro UI 0.10

The Go entry for a new window is [`dui`](../packages/ui-native/dui).
Existing `controls`, `patterns`, `desktop`, `theme` and React imports remain
available. The version is 0.10.4. MyGo is still a beta dependency.

## Moving from 0.10.3

For transparent desktop windows, pass a live `desktop.Options.TransparentCanvas`
callback. Return true when the compositor should show through. If you also
paint an image with partial opacity, set `Backdrop.TranslucentImage` on the
window material. Opaque images still use the MyGo lens.
See [window composition](native-skins.md#window-composition).

## Moving from 0.10.2

Upgrade both Go modules to v0.10.4. Liquid Glass uses MyGo's glass plugin
for Native surfaces. Draw artwork before the glass and mark the window
backdrop with `OverImage`. Keep system window material behind the canvas
when the desktop should show through. See [window composition](native-skins.md#window-composition).

## Moving from 0.10.0 or 0.10.1

Upgrade both Go modules together if you use the optional presets.
In 0.10.2, `dui.System` applies light and dark paint to the same mounted
editors. The old scope rebuilt its children on a mode change and could
discard uncommitted IME text. Existing `kit.Scope` calls need no changes.

If your view depended on the old rebuild, read `Mode()` or `Material()`
inside a binding, such as `ui.Text(func() string { return string(k.Mode()) })`
with `k := dui.Current()`. Keep the host's editor identity stable. Avoid
wrapping it in a mode-keyed `DynamicOn`. Capture `Controls()` while building
the view. The facade's controls follow the mounted palette. For custom
one-time desktop projections, read `Desktop()` again when the mode changes.
Fixed scopes keep their selected palette. Text scale and contrast also
update the mounted controls.

## Choose a catalog

Use Go 1.27.3 or later. In your application's Go module, update the modules you import together.

```sh
go get github.com/egoist/mygo@v1.0.0-beta.17 github.com/qiyuanhuakai/deziro-ui/packages/ui-native@v0.10.4
# Only when using the presets module
go get github.com/qiyuanhuakai/deziro-ui/packages/ui-presets@v0.10.4
go mod tidy
go test ./...
```

| Intended use | Read the data | Compile or mount |
| --- | --- | --- |
| Five original designs | `ui-native/themes` | `dui.New` with no resolver. For raw data use `desktop.CompileSkin`. |
| All eight, including Retro, Mica and Acrylic | `ui-presets/recipes` | Import `ui-presets/recipes/native`. Set `dui.Options.Resolve` to `native.Skin`. For raw data call `native.CompileSkin`. |
| An offline bundle with any supported control set | Local `.dezirotheme` file | `native.PackageCompiler().Read(reader, paint.Options{})` then `dui.FromSkin(pkg.Skin, options)`. |
| Existing portable recipe without a skin | `controls.ReadCompiledTheme`, choose the mode | `kit.Scope(c)` or `desktop.FromRecipe`. |
| Saved legacy CSS | Preserve the original source | Continue using the explicit [compatibility adapter](legacy-theme-migration.md). |

The presets module supplies additional control geometry. Sending a skin with
one of those control sets to the standalone compiler can return an unknown
control set error. Respect [the license of each collection](../LICENSE.md).
A host that embeds the catalog must refresh the recipe, skin and notices
together. Iterate the catalog's `IDs()` instead of assuming three snapshots.
Keep `macos` as the persisted ID for FlatWhite. A release-0.9.1
[fixture](../packages/ui-native/themefile/testdata/README.md) checks the
older package reader path and deterministic repacking.

## Adopt a scope incrementally

1. Keep application data in signals created before the view branch. Store IDs
   separately from translated labels. Give each table or tree row a stable key.
2. Call `dui.New` once for the chosen design. Check its error before replacing
   a working theme. Mount `kit.Scope(func() { ... })` inside a MyGo view.
3. Read `dui.Current()` in descendants. Access `.Controls()` and `.Desktop()`
   when you need an existing pattern or a control-specific option. A zero
   `controls.Kit` resolves its owner when building a control. Capture
   `controls.Current(c)` before a custom draw callback that uses `Part`.
4. A nested scope overrides its subtree and overlays. The outer scope resumes
   for siblings. `dui.System` follows the enclosing MyGo palette. A change in
   effective mode preserves the mounted branch, including preedit, caret,
   focus and open pickers. Host-driven removal of a subtree still ends its
   local editor session.
5. If the application pins a fork, replace directive, patch file or a vendored
   copy of MyGo, verify that separately. A transitive version upgrade cannot
   rebase host patches. Inspect `go list -m -json github.com/egoist/mygo`
   and `go version -m <binary>` for the actual toolkit.

Select now brings the highlighted row into view. Large lists use MyGo's
virtual items. For a multi-selection use a `ui.NewSignalFunc` with slice
equality and a new slice on change. Busy and invalid button state is
reported to the accessibility tree. For user-defined controls see
[qualified parts](extensions.md).

## React

```sh
pnpm add https://github.com/qiyuanhuakai/deziro-ui/releases/download/v0.10.4/deziro-ui-react-0.10.4.tgz
```

Keep your existing named imports and core stylesheet. The React package
includes the six shared designs. It accepts qualified recipe keys and
exports `useThemePart` from `/theme`. Upgrade both readers before sending
a new extension to an older app. The Native data and navigation components
are Go APIs. See [entry stability](support.md) and [the 0.7 guide](migration-0.7.md)
for earlier removals.
