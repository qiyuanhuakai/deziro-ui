# Deziro MyGo Native components

[Component contracts](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.5/docs/components.md) · [Runnable starter](https://github.com/qiyuanhuakai/deziro-ui/tree/v0.10.5/examples/native) · [Author a theme](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.5/docs/authoring.md) · [Support](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.5/docs/support.md)

## Start with a scoped window

Use [the complete window example](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.5/README.md#第一个-mygo-窗口) with Go 1.27.3+ and MyGo v1.0.0-beta.17.
Build a `dui.Kit` once with `dui.New(dui.Options{Theme: "cove", Mode: dui.System})` and check the returned error.
Inside a MyGo view, mount `kit.Scope(func() { ... })`. A child can use
`dui.Current().PrimaryButton("Save").OnClick(save)` without receiving a kit parameter.
The zero-value `controls.Kit{}` inherits the local recipes and dimensions when it builds controls.
Call `controls.Current(ui.Current())` to capture a kit before painting later.
Keep edited values, selection and open state in host signals outside the scope.
A change of effective light/dark mode in `System` updates mounted controls.
The input client retains its IME composition, focus, selection and caret.
Read the scoped kit's `Mode()` inside a binding for custom mode-dependent
paint. Use a stable host subtree around editors. Remounting an editor in
application code ends its session. See [the migration guide](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.5/docs/migration-0.10.md)
for custom desktop projections. Text scale and contrast remain reactive.

Choose one of the five original designs without an extra dependency.
For the full catalog, import `github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/recipes/native`
and supply `Resolve: native.Skin`. A name outside the selected catalog returns an error.
Use `dui.FromSkin` with a validated local skin. For components outside the
built-in catalog, see [the part contract and volume knob](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.5/docs/extensions.md).
The [Explorer](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.5/docs/explorer.md)
shows working data, input, feedback, navigation and layout examples.

## Choose an entry

All Go paths below start with `github.com/qiyuanhuakai/deziro-ui/packages/`.
The starter pins a public version and runs outside the repository.

```sh
go get github.com/qiyuanhuakai/deziro-ui/packages/ui-native@v0.10.5
```

| Need | Start here | What you supply |
| --- | --- | --- |
| New desktop window | `ui-native/dui` | A theme name and host signals. Use `kit.Controls()` and `kit.Desktop()` for lower-level options. |
| Standard controls or a single pattern | `ui-native/controls.Kit`, `ui-native/patterns` | Host signals, callbacks and accessible labels. A zero kit follows its context. |
| Custom local theme | `controls.ReadCompiledTheme` → `Kit(mode)` → `kit.Scope(c)` | Validated compiled JSON, either `light` or `dark`, and an error policy. |
| Five original designs | `ui-native/themes.IDs`, `themes.Read` and `themes.ReadSkin` | `macos` (FlatWhite), `liquid-glass` and `scifi`, plus `cove` and `folio` since v0.8.1. |
| A set of themed desktop composites | `ui-native/desktop.FromRecipe` | A kit, layout defaults, per-window font options and an optional keyboard-focus reader. No CSS required. |
| Native control variants, layers and material fallbacks (v0.8.0+) | `desktop.CompileSkin` → `desktop.FromSkin` | One compiled recipe, a [skin document](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.5/docs/native-skins.md) and an optional geometry resolver. |
| Portable archive and preview | `themefile.Read`, `themefile.Pack` and `cmd/themeview` | [Offline example](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.5/docs/native-packages.md) with local assets. Use `native.PackageCompiler()` from ui-presets for the complete catalog. |
| One hand-styled form | `patterns.NewForm` | A `theme.FormAppearance` with host font and opacity options. |
| All eight MyGo themes | Optional `ui-presets/recipes.Read` for compiled JSON or `ui-presets/recipes/native` for detailed desktop appearances | Use v0.10.5 for both Go modules. |
| Existing user CSS | `presets.Imported` → `CSSStyles` with `ui-native/csscompat.Options` | Retain the source and handle unsupported rules. This path is opt-in and specific to saved desktop skins. |

## Use an original theme

The optional `themes` package requires no `ui-presets` module or CSS.
For the five original recipes, choose either MITNC-1.0 or GPL-3.0-only
as described in [LICENSE](LICENSE). The GPL option has no MITNC exclusion.
Releases through v0.8.0 keep their original notices and include three recipes
starting with v0.7.4. The example below loads any of the five designs with v0.10.5.

Since v0.8.1, `desktop.FromRecipe` automatically loads the Native
desktop design for FlatWhite (`macos`) and Liquid Glass (`liquid-glass`).
This includes the segmented control, sliders, switches, inputs, toolbar,
cards and their interaction states. It also applies the shipped control
variants and layers for Cove and Folio. As of v0.8.3 the bundled Sci-Fi
recipe selects its console header, chamfered cards and sections, and
binary switches automatically. Reload the new `scifi` JSON if your
application embeds a copy. The preset ID stays the same.

Existing apps can keep compiled FlatWhite and Liquid Glass JSON from
v0.8.0. Both visual modes must match. Differences in metadata or key order
are harmless. Changing a visual rule creates a custom theme, even if it
keeps the same ID. The library respects its colors and component rules. If your build compares
bundled files byte for byte, update the JSON and licensing notices together.
The original v0.8.0 files retain their MIT grant.

Choose `desktop.CompileSkin` and `desktop.FromSkin` for explicit variants,
layers or a material. To read the original descriptor for Sci-Fi, Cove or Folio,
use `themes.ReadSkin(id)`. `skin.Backdrop(mode, systemAvailable)` supplies
the window treatment. A missing system effect falls back to an opaque fill
unless the host supplies in-window artwork.

Since v0.8.4 Cove uses a 16 DIP radius for its window and both card densities.
When hosting a `blur` skin, clip the softened underlay to the window radius
and let `skin.Backdrop` apply the tint. For custom artwork, set `OverImage`
after painting the image to enable diffusion beneath the controls.

From v0.8.2, return a fresh backdrop value from `MaterialFunc` on each
opacity or artwork change. The [window composition example](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.5/docs/native-skins.md#window-composition)
also covers older releases. `patterns.StatusBadge` and `patterns.StatusActions`
follow the current palette on transparent windows. Use `form.StatusBadge`
or `form.StatusActions` for the theme's explicit status colors.

```go
package main

import (
    "bytes"

    "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
    "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themes"
)

func originalKit(id, mode string) (controls.Kit, error) {
    data, err := themes.Read(id)
    if err != nil {
        return controls.Kit{}, err
    }
    recipe, err := controls.ReadCompiledTheme(bytes.NewReader(data))
    if err != nil {
        return controls.Kit{}, err
    }
    return recipe.Kit(mode)
}
```

Call `originalKit("macos", "dark")` and mount `kit.Scope(c)` around the
view. For desktop components, pass that kit to `desktop.FromRecipe` as
shown [below](#bind-a-portable-desktop-theme). The host window palette
from `kit.Theme(c)` uses the original window typeface. Nested scopes retain
the whole fallback stack. An explicit interface font takes priority.
To distribute a standalone JSON copy, include the module's `LICENSE`.

## Create a view

Import `controls` and `patterns` from this Go module. This source uses
MyGo `v1.0.0-beta.17` and its retained view API. Create application state
once, bind editable values through `ui.Signal`, and register callbacks on
the returned elements. A zero `controls.Kit` uses its view's theme.
Pass a caller-supplied palette to `controls.NewKit` or load a compiled
recipe for a separate scope.

Allocate the signals outside the view. Mount the returned function with
`ui.View(projectView())`. The [starter](https://github.com/qiyuanhuakai/deziro-ui/tree/v0.10.5/examples/native) includes a complete window.

```go
package main

import (
    "github.com/egoist/mygo/ui"
    "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
)

func projectView() func() {
    name := ui.NewSignal("Project")
    return func() {
        c := ui.Current()
        kit := controls.Kit{}
        ui.Column().Children(func() {
            kit.Field(c, name, controls.FieldOptions{Label: "Project name"})
            kit.Button(c, controls.ButtonOptions{Label: "Reset"}).
                OnClick(func() { name.Set("Project") })
        })
    }
}
```

## Bind a portable desktop theme

Pass compiled JSON to the following helper once per theme change. Preserve
signals such as `open` across changes. On a read or mode error, keep the
last working view.

```go
package main

import (
    "io"

    "github.com/egoist/mygo/ui"
    "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
    "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/desktop"
    "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
    "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func themedView(src io.Reader, mode string, open *ui.Signal[bool]) (func(), error) {
    compiled, err := controls.ReadCompiledTheme(src)
    if err != nil { return nil, err }
    kit, err := compiled.Kit(mode)
    if err != nil { return nil, err }
    styles := desktop.FromRecipe(kit, theme.Select(mode), desktop.Options{}, nil)
    cards, dialogs := styles.Cards(), styles.Dialogs()
    return func() {
        c := ui.Current()
        kit.Scope(c).Children(func() {
            cards.ItemCard(c, patterns.ContentCardOptions{
                Summary: "Review changes", Activate: func() { open.Set(true) },
            })
            dialogs.Confirmation(c, open, patterns.ConfirmationOptions{
                DialogViewOptions: patterns.DialogViewOptions{Title: "Review", Layout: patterns.ConfirmationDialog},
                Message: "Finish the review?", CancelLabel: "Cancel", ConfirmLabel: "Finish",
                Confirm: func() { open.Set(false) },
            })
        })
    }, nil
}
```

The desktop components take their appearance from the kit. No per-control
borders or text colors are needed. For Liquid Glass the default surface
level is 65%. A live `Options.SurfaceOpacity` takes precedence over a fixed
`Options.Opacity`, then `kit.WithSurfaceOpacity`. The app still owns the
host window, system effects and backdrop. `kit.DesktopWindow(false)`
returns a solid fallback when compositing is unavailable.

The desktop adapter applies `card` to content cards including compact rows,
information cards and unsegmented choices. `dialog` covers the editor,
confirmation and scrolling panel. Confirm/submit uses `primaryButton`,
cancel uses `button`. These mappings extend the initial v0.7.2 adapter.
Host metrics still determine gutters, panel widths and scrolling. A card
uses an inset interaction ring. Dialog glass uses `opaqueFill` or the
popup fallback when transparency is reduced or `WithOpaqueOverlays()`
is set. High contrast substitutes the contrast palette. See the
[per-control contract](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.5/docs/components.md) for specialized parts.

## Desktop appearances and interaction

The following snippets use `native` for `ui-presets/recipes/native`
and `presets` for the optional `ui-presets` module.

Use `patterns.NewToolbar` with a `theme.ToolbarAppearance`, an optional
font override and a live opacity callback. The preset module supplies
`native.Toolbar(id, mode)`. Supply header actions from a signal-reading
function and keep the search field in the header body. Updating actions
then leaves an active input method composition in place.

For narrow layouts, `NavigationPicker` takes caller-defined IDs, labels,
details and a match function. It returns the trigger and an open signal.
Use `RailChoice` with the same items in wide layouts. Keep the selected ID
and `controls.MenuState` in the host. `NavigationMenu` reads its actions
on demand. `SelectionToolbar` takes `controls.BatchToolbarOptions` for
both select-all and bulk operations. Text, icons and commands belong to
the caller. See the [independent report example](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.5/scripts/fixtures/native-controls/preset-recipes.go).

Build `patterns.NewCards(native.Cards(id, mode), host)` once per list.
Use `patterns.ContentCardOptions` for headings, metadata, badges and
optional leading, media and detail slots. The host supplies image sources,
text and callbacks. `patterns.StyledCardCommands` draws the same commands
inline or in a compact overlay, with a keyboard-focus callback for the
selected row. Hidden commands ignore pointer and keyboard input and leave
the accessibility tree until the overlay reopens. `SelectableItemCard`
routes activation through the selection control and suppresses commands.

If you use v0.5, follow the [v0.6.1 migration guide](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.5/docs/mygo-native-migration.md)
for the Go module upgrade, view changes, and retained input and settings examples.

Use `patterns.NewForm(appearance, font, opacityReader)` to scope a form
to its own navigation, section, label, switch and option styles. Provide
`theme.FormAppearance` from your own code or the optional Presets module.
`form.Choices` shows wrapping buttons or a segmented row. Pass the current
value as a reader and commit the requested value in the host after any
confirmation. `form.ChoiceCard` places one of those buttons in a grid
whose columns and accessible group label belong to the host. For immediate
radio selection with arrow keys, use `kit.RadioGroup`.

`form.Readout`, `form.Actions` and `form.Action` display a value and
host commands. `form.CommandRow` and `form.Footer` accept
`patterns.FormCommand` with a label, optional SVG, disabled state and
handler. Use `controls.Glyph("Download")` for bundled artwork or supply
your own SVG. An unknown glyph returns nil. `form.ChoiceLibrary` presents
default and user-defined options, while `form.FileChoice` displays a
filename with a host-provided detail slot. The caller handles all file
access, persistence and navigation. The [report designer example](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.5/scripts/fixtures/native-controls/preset-recipes.go)
exercises these APIs through a local model.

Use `form.Shortcuts("")` to display local modifier names or pass a
platform such as `"windows"` for a preview. `Binding` reads the value
and recording state from the host. `List` sends the original chord to
`OnRemove`. Supply `CanRemove` to protect reserved or required bindings.
`Row` keeps an optional clear action in the field help.

Use `form.ListHeading`, `form.CardGrid` and `form.InformationCard` to
present records. `form.InlineConfirmation` delegates busy, cancel and
confirm to the host and restores focus to the trigger on dismissal.
`form.SwitchGroup` wraps switches with labels. `form.ResizableTextArea`
returns the input for composition and editing callbacks. Choose
`patterns.FullWidthTextArea` or `patterns.IndentedTextArea`.

Use `form.ValuePair` with already formatted values. `form.Progress`
accepts a fraction, an accessible label, status and an optional note
with an icon. A negative fraction means the total is unknown.
`form.Commands` groups individual `form.Command` buttons. The host
supplies the icons and click handlers.

Use `kit.PasswordField` for a masked single-line editor. It uses the same
theme and field options as `Field`, reports a password input to assistive
technology, and prevents copying its contents.

`kit.RadioGroup` binds mutually exclusive choices to a caller-owned signal.
Tab enters the selected radio and arrow keys skip disabled choices.
`controls.RadioGroup` accepts optional appearance callbacks for hosts with
their own labels and paint, while preserving the same focus and selection.
`kit.Checkbox` applies local theme paint to a boolean input. It supports
a caller-supplied disabled state and keeps one keyboard focus target for
the mark and label.

`kit.TextArea` binds a multiline field to caller-owned text. Set the
editor's height in the host layout. `kit.DialogWithClose` adds a labeled
close action and applies the dialog's busy dismissal guard to it.

`kit.Confirmation` composes a scrollable message with Cancel and Confirm.
Cancel receives initial focus. Busy guards both actions, Close, Escape, and
backdrop dismissal. The caller decides when a confirmed action closes.

`kit.CommitField` selects the current value on focus and commits on Enter
or blur. Bind its read-only predicate to pending saves. The caller validates,
normalizes and persists the committed value.

`patterns.CardActions` and `patterns.CompactCardActions` render action triggers
with an optional focus-aware overlay. The host supplies the row actions and
their geometry. `kit.ActionButtonPaint` supplies portable themed paint for an
existing action button.

Use `theme.Window(tokens, dark)` for a new window palette. For an
existing CSS theme, pass the saved source to `presets.Imported` and call
`CSSStyles(csscompat.Options{InterfaceFont: font, SurfaceOpacity: opacity})`.
Use the resulting `Toolbar`, `Form`, `Cards`, `Characters`, `Dialogs` or
`Inputs` with the same host callbacks as built-in themes. Keep the
original CSS in host storage. The scoped control and preset recipe
entries have no dependency on this adapter.

`patterns.NewSearchTools(native.SearchTools(id, mode), font, opacity)`
provides an optional mode selector, match highlighting and recent
queries. The caller formats result counts. For a single search field
use `Toolbar.Search`. Use `Form.ToolSettings` for installed tools and
their guides. `patterns.NewFeedback(native.Feedback(id, mode), font, opacity)`
renders a toast or progress with a caller-supplied dismissal label.

Build `patterns.NewInputs(native.Inputs(id, mode), font, opacity)` for
text and number fields, searchable selectors, checkboxes and sliders.
The caller owns the values, validation, available width and action handlers.
Keep stable option identifiers even when the displayed labels match.

Build `patterns.NewCharacters(native.Characters(id, mode), font, opacity)`
once per picker. `CharacterList` draws visible groups and preserves the
original selection value when a glyph uses a bitmap, font or code preview.
`Favorites` accepts host-provided previews and add, drop and remove actions.

Use `patterns.NewPickerSurface` for a query, selectable results and retry
action in one window. The host decides when to focus the query. For a
pointer-only launcher, omit autofocus and focus it on an explicit edit.

`patterns.NewDialogs(native.Dialog(id, mode), native.ScrollDialog(id, mode), font, opacity)`
binds the editor, confirmation and scrollable layouts. Supply the open
signal and busy state. `Confirmation` initially focuses Cancel. For longer
forms, keep the actions in the footer and put the fields in the body.

Use `controls.NewViewer(native.Viewer(id, mode), font)` for the full
preset toolbar. The host supplies commands, optional icons and opacity.
Keep one `controls.ImageViewport` per open image and bind its zoom to
the toolbar. `patterns.Cards.AttachmentGallery` shares file styles with
the list. The host owns the lifetime of the player passed to the video
surface, including shutdown when the viewer closes.

`kit.ViewerToolbar` draws a named toolbar with momentary or selected
actions, an optional opacity slider, and magnification controls. The
toolbar stacks magnification below the title and actions on narrow
windows. Provide the caller-owned opacity signal and zoom callbacks.
It uses the current kit's card, button, and primary button recipes.
The host can mark its title as a drag region and retains control of
window lifetime and preference writes.

`kit.SearchField` binds caller-owned text and returns the native editor.
Use `OnEdit` to defer queries during IME composition and `Popup` to anchor
suggestions to the field. `kit.FilterGroup` binds an exclusive filter to a
separate signal. Activating the selected option clears the filter. Both
controls take their paint from the current kit.

Mount `kit.SearchSuggestions` from `SearchField.Popup` to show a virtualized
list connected to that field. Supply unique visible names and the active row.
The field keeps keyboard handling and the caller applies the chosen name.

The scoped `controls.Kit` applies the same menu paint and interaction to
`Menu` and `ContextMenu`. Set `MenuChoice.Children` on a branch and use
the callback for the selected leaf ID. Call `ContextMenu` with an existing
element inside its theme scope. It supports secondary click, the menu key
and Shift+F10 on the focused element.

Use `kit.AttachContextMenu` when actions need to be resolved at opening.
`ContextAction.ChildrenFor` updates an open branch when its data changes.
The root and submenu each fit their own scroll region within the window.

`controls.DisclosureView` connects a custom trigger to caller-owned expanded
content. The callback requests a change, and the content becomes visible
when the caller updates the `Expanded` signal.

`patterns.ItemCard` provides an accessible card with independent header,
body, details, footer, and overlay slots. Its body receives the width left
after the frame and leading control. Callers supply the text, state, and
callbacks. See the [v0.7 migration guide](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.5/docs/migration-0.7.md)
for the retired façade and the saved CSS adapter.

The separate ui-presets module contains eight compiled palettes, six
compatibility catalogs and three Native skin documents. These commands check generation and
Native control behavior.

    node scripts/compile-builtin-themes.mjs --check
    go -C packages/ui-native test ./...
    go -C packages/ui-presets test ./...

Build the gallery in packages/ui-presets/cmd/dzc-ui-gallery. It can create a native window or write a software-rendered PNG. The comparison script uses that executable and the browser gallery to check text, component states and foreground and background pixels for each theme and mode.

    go -C packages/ui-presets build -o ../../dzc-ui-gallery ./cmd/dzc-ui-gallery
    node scripts/compare-ui-components.mjs native=./dzc-ui-gallery
