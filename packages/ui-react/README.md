# Deziro React components

The package contains the Web styles and themes used by DezirClip. Components receive their state and actions through props, so an application can supply its own host bindings and data.

Import the shared styles and then load a theme before displaying the interface.

    import "@deziro/ui-react/styles/base.css";
    import "@deziro/ui-react/styles/components/index.css";
    import { loadBuiltinTheme } from "@deziro/ui-react/themes";

    await loadBuiltinTheme("mica");

Apply the corresponding theme and color-mode classes to the HTML and body elements. The available themes are Retro, Mica, Acrylic, Liquid Glass, macOS, and Sci-Fi.

For scoped controls, the package includes authored light and dark recipes for
Retro, Mica, Acrylic, FlatWhite, Liquid Glass and Sci-Fi.

```tsx
import "@deziro/ui-react/styles/core.css";
import { Button } from "@deziro/ui-react/controls";
import { ThemeRoot } from "@deziro/ui-react/theme";
import liquidGlass from "@deziro/ui-react/recipes/liquid-glass.json";

<ThemeRoot theme={{ ...liquidGlass.modes.dark, mode: "dark" }}>
  <Button tone="primary">Save</Button>
</ThemeRoot>;
```

The recipe export IDs are `retro`, `mica`, `acrylic`, `macos` (FlatWhite),
`liquid-glass` and `scifi`.

Pass nested choices through `MenuOption.children`. The same options work in
`Menu` and `ContextMenu`, and `onPick` receives the selected leaf ID.
Mount `ContextMenu` under the theme of its `anchor`. Pass a viewport
`point` from the context-menu event and unmount on `onDismiss`. Omit the
point for keyboard invocation. Choosing an action or dismissing with Escape
returns focus to the trigger. Escape in a submenu returns to its parent item.
Windows that still load the desktop theme CSS can set `appearance="desktop"`
on `ContextMenu` or `AnchoredMenu`. Supply an `OverlayHost` in that window
when a `ThemeRoot` does not already provide one.

For a fixed set of values, `Select` renders a labelled button and opens a
listbox in the same overlay host. It accepts disabled options and restores
focus to the button after selection or Escape. A desktop settings form can
opt in to its select variables with `appearance="desktop"` and
`styles/components/desktop-select.css` from the package's styles export.

`ComboBox` from the same entry accepts a label, a value, and searchable
options. It matches each option's label and value with the packaged fuzzy
index, which is created on the first search. An option can set `fontFamily`
to preview a typeface. Supply a localized `emptyMessage` for unmatched
queries. The popup stays with the nearest theme or dialog. Desktop hosts
can set `appearance="desktop"` to use their existing select styles.

`ItemCard` from `@deziro/ui-react/patterns` lays out display content. Use
`ItemCardMeta` for the heading, optional icon, actions, status, and detail.
`ItemCardAction` accepts button props and exposes a controlled pressed state.
`ItemCardBadges` and `ItemCardBadge` lay out caller-supplied labels. The card
forwards its div ref so animated lists can attach their existing motion
adapter. Existing desktop card skins can opt in with `appearance="desktop"`.

`AttachmentGallery` from the same entry takes an accessible group label and
an array of `AttachmentTile` objects with a name and optional image source.
Supply display-ready files and previews from your application. The gallery
adapts to its available width and supports compact and expanded views.
`thumbnailClassName` can select an existing thumbnail skin during migration.

`ToastStack` and `ProgressToastStack` from `patterns` render controlled
notifications in the current theme. Give each notification a stable ID.
Progress values range from zero to one. Supply a localized `dismissLabel`
and an `onDismiss` callback for errors. Your application schedules expiry
and positions each stack. Existing desktop themes can use
`appearance="desktop"` with the `toast.css` and `progress-toast.css` files
from the package's component styles.

`ShortcutKeys` and `ShortcutRemove` from `patterns` use
`@deziro/ui-react/styles/components/shortcut-keys.css`. Supply display-ready
key names and a localized remove label. The application handles recording,
validation and persistence. Existing `HotkeyBinding` and `HotkeyList`
consumers can opt into these styles with `appearance="scoped"`.

`StatusActions` renders a status badge by default. Use `variant="message"`
for plain text, `leading` for controls before the status, and children
for controls after it. Keep the status mounted with an empty string when
an action will supply its message later. Your application supplies the
copy and operation state.

`Header` from `@deziro/ui-react/patterns` lays out a heading, an optional leading
control, actions, and content below the top row. Supply the controls and handlers
from your application. Set `rowAttributes` for host-specific data attributes on
the top row. Existing `AppHeader` consumers can migrate by moving navigation and
action state to their application and rendering those controls in the slots.

`SearchField` takes a query and emits query changes. Supply an optional inline
suggestion list through `suggestions.render`. Use the supplied ID for the listbox,
and forward its keyboard handler through the slot ref. The caller owns matching
and what selecting a result does. `FilterGroup` accepts labeled options and emits
the active option ID or `null` when that option is toggled off.

`ChoiceButtons` displays a controlled option group with a pressed state
on the current value. It accepts disabled options and a group label.
Choosing the current value leaves the selection alone. Use a `null`
value when the group has no current choice. Desktop callers that load
the older settings stylesheet can use `appearance="desktop"`.

The gallery under showcase uses synthetic data. Run the development server and open the gallery path with theme, mode, fixture and state query parameters to see one component state.
