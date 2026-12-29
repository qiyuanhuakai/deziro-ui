# Deziro React components

[Component contracts](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.4/docs/components.md) · [Runnable starter](https://github.com/qiyuanhuakai/deziro-ui/tree/v0.10.4/examples/react) · [Author a theme](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.4/docs/authoring.md) · [Support](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.4/docs/support.md)

React 19 remains an independent target. It shares the portable recipe roles
and six designs with Native. The MyGo Explorer and advanced desktop widgets
use the Go API. In React, `useThemePart` from `@deziro/ui-react/theme` resolves
an optional third-party part in the nearest `ThemeRoot`. See the
[part contract](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.4/docs/extensions.md).

## First view

Use React 19 and a bundler that handles ESM, JSON and CSS imports.
From an existing React project, install the pinned public archive.

```sh
pnpm add https://github.com/qiyuanhuakai/deziro-ui/releases/download/v0.10.4/deziro-ui-react-0.10.4.tgz
```

Use `/controls` for individual controls, `/patterns` for assembled views
and `/theme` for a local scope. Import `/styles/core.css` once. The
package has no default root entry. With TypeScript, enable
`resolveJsonModule` and the `react-jsx` transform.

Components receive their state and actions through props. Applications supply
their own host bindings and data. Start with a scope and a recipe. The package
includes authored light and dark recipes for
Retro, Mica, Acrylic, FlatWhite, Liquid Glass and Sci-Fi.

In v0.8.3 the Sci-Fi recipe supplies the console grid for `Header` and
chamfered edges for `Card` and `ItemCard`. Keep `styles/core.css` loaded
and use `recipes/scifi.json` in the local scope. With forced colors the
host's normal borders and focus indicators remain available.

```tsx
import "@deziro/ui-react/styles/core.css";
import { useState } from "react";
import { Button, ComboBox, Field } from "@deziro/ui-react/controls";
import { Card } from "@deziro/ui-react/patterns";
import { ThemeRoot } from "@deziro/ui-react/theme";
import liquidGlass from "@deziro/ui-react/recipes/liquid-glass.json";

export function Project({ save }: { save: (name: string, stage: string) => void }) {
  const [name, setName] = useState("");
  const [stage, setStage] = useState("draft");
  return <ThemeRoot theme={{ ...liquidGlass.modes.dark, mode: "dark" }}>
    <Card>
      <Field label="Project name" value={name} onChange={event => setName(event.target.value)} />
      <ComboBox label="Stage" value={stage} onChange={setStage} emptyMessage="No stages"
        options={[{ value: "draft", label: "Draft" }, { value: "ready", label: "Ready" }]} />
      <Button tone="primary" disabled={!name.trim()} onClick={() => save(name, stage)}>Save</Button>
    </Card>
  </ThemeRoot>;
}
```

The recipe export IDs are `retro`, `mica`, `acrylic`, `macos` (FlatWhite),
`liquid-glass` and `scifi`. For the standalone FlatWhite, Liquid Glass and
Sci-Fi JSON files in this checkout, choose MITNC-1.0 or GPL-3.0-only.
Both alternatives are in `dist/recipes/LICENSE-ORIGINALS`. Retro, Mica
and Acrylic JSON retain GPL-3.0-only. React components and CSS remain GPL.
Cove and Folio are Native-only presets.

Import `BUILTIN_THEMES` and `isBuiltinTheme` from
`@deziro/ui-react/theme-ids` to read this list without depending on a
CSS loader. The `@deziro/ui-react/themes` entry exports the same metadata.
See the [v0.7 migration guide](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.7.0/docs/migration-0.7.md)
for the removed root, page and stylesheet imports.

## Optional host styles

For an optional reset, import `@deziro/ui-react/styles/reset.css` and set
`data-deziro-reset` on an explicitly owned container. That subtree uses
border-box sizing, form controls inherit fonts and lose margins, and
headings, paragraphs and figures lose their block margins. The reset leaves
focus outlines, text selection, scrolling and all other subtrees alone.
The desktop shell in `styles/desktop-shell.css` applies only to
`.deziro-desktop-shell`. Neither stylesheet is loaded by `styles/core.css`.

A desktop document can opt into the built-in semantic colors, default fonts
and control radius with `@deziro/ui-react/styles/preset-semantic.css`. Set
`data-deziro-preset-semantic` to the selected recipe ID on the document
root. Toggle the existing `dark-mode` class there for dark appearance.
The [semantic palette](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.4/design/web-semantic-appearance.json) is also
the author source for the original CSS compatibility entries. The palette
expects the host or shell to supply layout and window material.

Opt into built-in scrollbar colors and Liquid Glass material with
`@deziro/ui-react/styles/preset-scrollbar.css` using the same document marker
and light/dark class. The [scrollbar appearance](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.4/design/web-scrollbar-appearance.json)
also supplies the WebKit thumb, hover and track paint in the compatibility
theme. Load this preset after the generic scrollbar stylesheet so it can set
the theme's default thumb color while individual views keep their own scrollbar
styles.

Desktop hosts migrating existing icon buttons, search inputs and dialogs
can load `@deziro/ui-react/styles/desktop-widgets.css` alongside the
component styles. Set `data-deziro-desktop-widgets` on `html` to the
built-in theme ID and keep the matching `theme-<id>` and mode classes on
`html` and `body`. Remove the attribute when applying a user theme.
The build selects widget rules and palette variables from the corresponding
theme source. This entry leaves window geometry and wallpaper to the host.

Opt into capability report and disabled fieldset styles with
`@deziro/ui-react/styles/capability-status.css`. Apply
`data-deziro-capability-report` to a report that can contain a definition list,
`data-deziro-capability-boundary` to a fieldset, and
`data-deziro-capability-reason` to its accompanying explanation. The document
or nearest theme supplies the colors. The host supplies the labels, platform
state and native fieldset behavior.

## Inputs, menus and media

`Field` applies the scoped defaults for a labelled input. Use `FieldView`
when your form supplies the layout classes or an adjacent action, such as a
file picker. The shared field still associates its label, description and
error with the input. The caller supplies any custom paint and action state.

`SearchInput` uses the scoped field paint and a search icon while forwarding
native input props and the input ref. A custom picker can pass its render
props to it. The caller owns the query, suggestion state and adjacent action.

Hosts that supply their own layout can import `@deziro/ui-react/styles/field.css`
and add `deziro-field-paint` to their chosen inputs. The stylesheet supplies
field paint and interaction states without loading overlays or pattern layout.

Hosts migrating existing document CSS can keep the [explicit legacy
adapter](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.4/docs/legacy-theme-migration.md) while replacing their
global theme loading and product-specific components.

`CharacterGrid` in `patterns` displays caller-supplied Unicode characters
with optional names, glyph previews, and code labels for missing fonts.
The caller owns the catalog, query, and selection action. Pass
`onLoadMore` to request another page when the last tile approaches the
scroll viewport.

`ImageViewer` in `patterns` accepts caller-owned image sources, alternative
text and a controlled zoom. In a scrollable viewer, use the wheel or
`+`/`-` to zoom. Use `onReady` to distinguish successful layout from a
load error before updating the surrounding view.

`VideoPlayer` accepts a source and labels from the caller. It starts
paused by default, releases the media element's source on replacement or
unmount, and leaves any object URL or host resource lease with its caller.

Pass nested choices through `MenuOption.children`. The same options work in
`Menu` and `ContextMenu`, and `onPick` receives the selected leaf ID.
Mount `ContextMenu` under the theme of its `anchor`. Pass a viewport
`point` from the context-menu event and unmount on `onDismiss`. Omit the
point for keyboard invocation. Choosing an action or dismissing with Escape
returns focus to the trigger. Escape in a submenu returns to its parent item.
Windows that still load the desktop theme CSS can set `appearance="desktop"`
on `ContextMenu` or `AnchoredMenu`. Supply an `OverlayHost` in that window
when a `ThemeRoot` does not already provide one.

For the built-in desktop menu finish, import
`@deziro/ui-react/styles/preset-menu.css` and wrap the menu's `ThemeRoot`
with `data-deziro-preset-menu`. Keep the menu and submenu in that scope's
overlay host. The selected preset supplies the radius, layered shadow and,
where supported, glass tint. Use the ordinary recipe path for custom themes.
The preset stylesheet is generated from
[Web menu appearance](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.4/design/web-menu-appearance.json).

For a fixed set of values, `Select` renders a labelled button and opens a
listbox in the same overlay host. It accepts disabled options and restores
focus to the button after selection or Escape. A desktop settings form can
opt in to its select variables with `appearance="desktop"` and
`styles/components/desktop-select.css` from the package's styles export.

Import `@deziro/ui-react/styles/preset-select.css` and set
`data-deziro-preset-select` to a built-in recipe ID and `data-mode` to
`light` or `dark` on the view containing the controls and their overlay
host. The [authored select palette](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.4/design/web-select-appearance.json)
supplies paint to `Select` and searchable `ComboBox` when each opts in
with `appearance="desktop"`. Use
`--deziro-select-text`, `--deziro-select-muted`, `--deziro-select-accent`
and `--deziro-select-opacity` to bind the palette to host appearance tokens.
Opacity is a fraction from zero to one.

Hosts that render a settings section card or navigation rail can import
`@deziro/ui-react/styles/preset-settings.css` and provide the preset ID
through `data-deziro-preset-settings` on the view. Set `data-mode` and
`--settings-opacity` on that view. The
[settings appearance source](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.10.4/design/web-settings-appearance.json)
provides the card, heading, type and rail variables. The host owns the
disclosure state, route, layout and controls inside the sections.

`ComboBox` from the same entry accepts a label, a value, and searchable
options. It matches each option's label and value with the packaged fuzzy
index, which is created on the first search. An option can set `fontFamily`
to preview a typeface. Supply a localized `emptyMessage` for unmatched
queries. The popup stays with the nearest theme or dialog. The default
control, panel and options use `field`, `menu` and `menuItem`. Their sizes
follow the current scope. Pass `invalid` and `aria-errormessage` for
validation. Scoped ComboBox paint and density require v0.7.3 or later. Desktop
hosts can set `appearance="desktop"` to use their existing select styles.

## Cards, feedback and shortcuts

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
and positions each stack. The components import the scoped notification
stylesheet automatically. `appearance="desktop"` emits the legacy class
names for applications supplying their own desktop styles.

`ShortcutKeys` and `ShortcutRemove` from `patterns` use
`@deziro/ui-react/styles/components/shortcut-keys.css`. Supply display-ready
key names and a localized remove label. The application handles recording,
validation and persistence. Map multiple bindings to these primitives
with stable React keys.

```tsx
import "@deziro/ui-react/styles/core.css";
import "@deziro/ui-react/styles/components/shortcut-keys.css";
import { ProgressToastStack, ShortcutKeys, ShortcutRemove, ToastStack } from "@deziro/ui-react/patterns";

export function Feedback({ remove, dismiss }: { remove: () => void; dismiss: (id: string) => void }) {
  return <>
    <ShortcutKeys keys={["Ctrl", "S"]} />
    <ShortcutRemove label="Remove save shortcut" onClick={remove} />
    <ToastStack toasts={[{ id: "ready", msg: "Ready" }]} />
    <ProgressToastStack toasts={[{ id: "sync", status: "running", message: "Sync", progress: 0.5 }]}
      dismissLabel="Dismiss" onDismiss={dismiss} />
  </>;
}
```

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

The [showcase](https://github.com/qiyuanhuakai/deziro-ui/tree/v0.10.4/packages/ui-react/showcase) uses synthetic data.
Run `pnpm dev` in a repository checkout. The component catalog opens first.
The migration gallery accepts `fixture`, `theme`, `mode` and `state` query parameters.
