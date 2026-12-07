# Deziro MyGo Native components

Import the uikit package from this MIT Go module. This source uses MyGo
`v1.0.0-beta.2` and its retained view API. Set the Kit's Mode to light or
dark and call Apply at the start of the view. Create application state
once, bind editable values through `ui.Signal`, and register callbacks
such as `OnClick` or `OnChange` on the returned elements. NewKit accepts
a caller-supplied palette and widget styles.

If you use v0.5, follow the [v0.6.1 migration guide](../../docs/mygo-native-migration.md)
for the Go module upgrade, view changes, and retained input and settings examples.

```go
name := ui.NewSignal("Project")
view := func() {
    c := ui.Current()
    kit := uikit.Kit{Mode: "light"}
    kit.Apply(c)
    ui.Column().Children(func() {
        kit.TextField(c, name, "Project name")
        kit.Button(c, uikit.ButtonOptions{Label: "Reset"}).
            OnClick(func() { name.Set("Project") })
    })
}
```

The scoped `controls.Kit` applies the same menu paint and interaction to
`Menu` and `ContextMenu`. Set `MenuChoice.Children` on a branch and use
the callback for the selected leaf ID. Call `ContextMenu` with an existing
element inside its theme scope. It supports secondary click, the menu key
and Shift+F10 on the focused element.

`controls.DisclosureView` connects a custom trigger to caller-owned expanded
content. The callback requests a change, and the content becomes visible
when the caller updates the `Expanded` signal. Native history cards accept
`MetaTrailing` and `Details` slots. `uikit.ItemCardStatus` and
`uikit.ItemCardTextDetails` give those slots the established card styles.

`patterns.ItemCard` provides an accessible card with independent header,
body, details, footer, and overlay slots. Its body receives the width left
after the frame and leading control. Callers supply the text, state, and
callbacks. The `uikit.Kit` methods `ItemCard`, `InsetItemCard`, and `SelectableItemCard` use
the desktop catalog for the frame, badges, metadata, reordering grip, and
compact hover toolbar. Existing HistoryCard callers use the same layout.

`uikit.Kit.AttachContextMenu` uses the same menu behavior with a legacy
Kit's widget styles. Its action callback runs while the menu is open so
callers can refresh availability without building choices for every row.

The separate GPL ui-presets module contains six palettes and widget measurements generated from the corresponding Web styles. From the repository root, use the following commands to verify the generated styles and the native control behavior.

    node scripts/generate-native-ui-themes.mjs --check
    go -C packages/ui-native test ./...
    go -C packages/ui-presets test ./...

Build the gallery in packages/ui-presets/cmd/dzc-ui-gallery. It can create a native window or write a software-rendered PNG. The comparison script uses that executable and the browser gallery to check text, component states and foreground and background pixels for each theme and mode.

    go -C packages/ui-presets build -o ../../dzc-ui-gallery ./cmd/dzc-ui-gallery
    node scripts/compare-ui-components.mjs native=./dzc-ui-gallery
