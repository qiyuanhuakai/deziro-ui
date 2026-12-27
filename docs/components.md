# Component contracts

Use this table to choose a control, see which theme edits will reach it
and decide what state to keep in the application. It covers the current
source. The [support matrix](support.md) separates published versions,
candidate checks, experiments and compatibility-only entries.

**Start here** · [React example](../examples/react) · [Go example](../examples/native) · [Theme authoring](authoring.md) · [Migration from v0.6](migration-0.7.md)

## Native window API

Use `github.com/qiyuanhuakai/deziro-ui/packages/ui-native/dui` for the
[quick start](../README.md#第一个-mygo-窗口). Call `dui.Current()` in a view to
resolve its nearest scope. Signals, labels and business callbacks belong to
the caller. Hover, focus, keyboard navigation and close behavior come from
the underlying MyGo controls. See [Explorer](explorer.md) for working examples.
The following methods are Native additions. The cross-renderer tables follow.

| Methods on `dui.Kit` | Theme and interaction | State and extension |
| --- | --- | --- |
| `Button`, `PrimaryButton`, `TextField`, `SearchField`, `Switch`, `Checkbox`, `Slider`, `Card` | Scoped control or form appearance. Attach layout and click handlers to the returned elements. | Bind host signals. Use `Controls()` and `Desktop()` for detailed states and paint. |
| `Select`, `SearchSelect`, `MultiSelect` | Input and popup appearance, scroll to highlighted value, virtualized long lists. | Pass stable choice IDs. Use a slice signal with equality for multiple values. Search keeps the draft query local and reports committed choices. |
| `NumberInput`, `DecimalInput` | Scoped field colors and metrics, focus, range and step. | Supply float or exact decimal string signals. Invalid float drafts revert on blur. |
| `Chip` | Palette, density, focus and selected paint. | Omit selection for a tag. The optional remove button has a separate label and callback. |
| `Menu`, `Dialog`, `Popover`, `Tooltip`, `Drawer` | Scope-owned popups and focus, placement on an anchor for popovers, modal drawer and dialog. | Host supplies open signals and slots. Tooltip uses the owner's delay. Close stale overlays when removing their owner. |
| `Alert`, `EmptyState`, `Spinner`, `Skeleton` | Semantic palette, severity and status announcements. Loading indicators honor reduced motion. | Host supplies localized text, action slots and task lifetime. Placeholders are inert. |
| `Separator`, `SplitPane` | Palette divider with optional horizontal title. Pointer and keyboard resizing. | Split size is a host signal in logical pixels or percent. Supply both content slots. |
| `DataTable`, `TreeTable`, `TreeView` | MyGo virtual rows, keyboard movement and scoped selection. Column sorting projects a new slice. | Provide unique keys and child/row slots. Choose single or multiple selection. Keep order and expanded keys externally. |
| `PropertyGrid` | Labels stack above editors at narrow widths. | Return an editor element for a field. Resizing preserves mounted editors. |
| `CommandPalette` | Fresh search per open, keyboard navigation and virtual results. | Host provides unique IDs and executable actions. The shortcut is a display hint. |
| `Sidebar`, `Breadcrumb` | Tree navigation and focus, current location text and ancestor links. | Bind a selected destination ID or supply an ancestor activation callback. |
| `ColorPicker` | Scoped MyGo color editor with keyboard support. | The caller owns the color signal and any save action. |

For a custom part, resolve `kit.Controls().Part` or React's `useThemePart`
with a fallback and state. [The contract](extensions.md) includes a working
widget with a replaceable pointer.

## First import

| Goal | React 19 | MyGo Native |
| --- | --- | --- |
| Use a control | Import named controls from `@deziro/ui-react/controls` and load `@deziro/ui-react/styles/core.css` once. | Import `github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls`. Start with `controls.Kit{}`. |
| Compose views | Import from `@deziro/ui-react/patterns`. Keep the core stylesheet. | Import `github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns`. A function accepting an appearance needs that appearance from its caller. |
| Apply a theme | `ThemeRoot` from `@deziro/ui-react/theme` accepts a mode from `/recipes/<id>.json` or your own compiled file. | Use `controls.ReadCompiledTheme` → `Kit(mode)` → `kit.Scope(c)`. Use `controls.NewKit` for an application palette without component recipes. |
| Build a desktop view | Opt into desktop appearance on the individual controls that expose it. See the [CSS guide](../packages/ui-react/README.md#optional-host-styles). | `ui-native/desktop.FromRecipe` supplies cards, dialogs, inputs, forms, characters, toolbars and menu helpers from the local kit and host defaults. [Example](../packages/ui-native/README.md#bind-a-portable-desktop-theme) |
| Supply detailed legacy appearances | Set the named preset markers only on the intended host. | Optional GPL `ui-presets/recipes/native` supplies typed appearances. For saved CSS, explicitly use `presets.Imported` and `CSSStyles`. |

The [React guide](../packages/ui-react/README.md#first-view) and
[Native guide](../packages/ui-native/README.md#create-a-view) contain
minimal examples compiled by the independent consumers. In the tables,
`kit` means `controls.Kit`. Other capitalized receivers such as `Form`,
`Cards` and `Dialogs` denote objects from `patterns`. A trailing `{}`
indicates a state struct. “Host” means the application using the library.

## Shared rules

* The host owns durable data, selection, controlled values, query semantics,
  error messages, permission checks and writes. Store Go signals outside
  the render function. A control may update a supplied signal directly.
* Callbacks run on the interaction that requests a change. A callback that
  starts work owns its errors, stale results and cancellation. Set `busy`
  or `disabled` explicitly. A returned promise does not save a value,
  retry a command or provide a general busy lock.
* The library owns keyboard traversal, input composition plumbing, popup
  placement and focus restoration on supported dismissal paths. Stable
  keys retain user input. A React unmount resets local popup/query state.
  A Go view rebuild retains host signals, not arbitrary internal widgets.
  Close obsolete overlays and release host subscriptions on teardown.
* A recipe name in the paint column means component paint is read. “Palette”
  means semantic colors, fonts or layout tokens only. “Appearance” means
  a typed Native skin or explicit desktop classes. Host slots keep their
  own paint. All text, accessible labels and user-facing errors come from
  the caller unless a default is noted.
* A state can change only the parts it declares. The common order is
  default, selected, hover, pressed, invalid, disabled. Focus is separate.
  See [supported paint properties](authoring.md#4-add-roles-and-states).
  Slot renderers must forward supplied props, IDs, handlers and refs.

## Controls

| React `/controls` | Native entry | Theme and states | State, event, extension and lifetime |
| --- | --- | --- | --- |
| `Button` | `kit.Button`, `kit.PaintCommand` | `button` or `primaryButton`. Fill, ink, border, gradient, shadow, radius, typography, height and padding. Hover, press, invalid where exposed, busy/disabled. Primary ink defaults to `onAccent`. | Host provides label, active flags and click handler. React accepts a button ref, children/icons, style and native props. Go returns the element. Painting a composite command preserves its existing busy predicate. |
| `Field`, `FieldView`, `SearchInput` | `kit.Field`, `kit.PasswordField`, `kit.TextArea`, `kit.CommitField`, `kit.ResizableTextArea`, `patterns.LabeledField` | `field`, control metrics, focus, invalid and disabled ink. Optional monospace. `FieldView` supplies label wiring and leaves classes and custom paint to the caller. | Host owns a value or default value and validation. Input edits update callbacks/signals. Go commit fields commit on Enter or blur. Pass ref, description, error and optional adjacent action. The application decides whether to persist. |
| `Slider` | `kit.Slider`, `Inputs.Slider` | Accent and range metrics or typed appearance. Focus, disabled and horizontal RTL. | Host supplies min, max, step, value and label. React forwards range events and input ref. Go binds a signal. Keyboard and drag update the range, the host schedules any commit. |
| `Select` | `Inputs.Select` | React `button` trigger plus `menu` and `menuItem`. Selected, keyboard focus, hover, press, disabled. Go uses the select appearance. | Host owns a single ID and options. Choosing an enabled option emits a change. The component owns popup and navigation. Escape restores trigger focus. Desktop preset opt-in is independent of a scoped theme. |
| `ComboBox` | `Inputs.Combo`, `Inputs.ComboWithHeight`, `Inputs.SearchSelect` | React `field`, `menu`, `menuItem`, including local fonts, density, invalid/busy/disabled, menu material and option states. Only `appearance="desktop"` reads `--select-*`. Go uses a typed searchable select. | React host owns `value`, `busy`, `emptyMessage` and optional error ID. Internal query, open and filtered choices. `onChange` can start async work. Busy closes the popup without stealing focus. `fontFamily` previews individual options. Go accepts caller matching for custom search. |
| `Menu`, `AnchoredMenu`, `ContextMenu` | `kit.Menu`, `kit.ContextMenu`, `kit.AttachContextMenu`, `controls.MenuState{}` | `menu` surface and `menuItem` state paint. A standard trigger uses `button`. Branches, disabled leaves and focus have separate behavior. | Host provides actions with stable IDs, optional icons and children. A leaf emits its ID. React `Menu` owns open. Mount anchored/context menus with an anchor, optional point and dismiss callback. Go uses host open signals. Escape closes one level and restores parent or opener focus. |
| `Dialog`, `DialogView`, `DialogActions` | `kit.Dialog`, `kit.PaintDialog`, `kit.DialogTitle`, `kit.DialogWithOptions`, `kit.DialogWithClose`, `kit.Confirmation`, `Dialogs.Confirmation`, `controls.DialogView`, `controls.DialogActions`, `Dialogs.DialogActions` | `dialog` with title typography, material, shadow and opaque fallback. React `DialogView` needs `scoped` to opt in. Bare action rows accept classes or a painter. Use themed buttons for authored actions. | Host owns open, validation, busy and persistence. `Dialog` takes children and optional `initialFocus`. View slots receive a title ID or panel. Busy guards dismissal. Unmount/close returns focus to a surviving opener when appropriate. Confirmation initially focuses Cancel in Go. |
| `Tabs`, `TabsView` | `kit.Tabs`, `kit.TabStrip`, `controls.TabPanel` | `tab` or button fallback. Selected, hover, pressed, disabled, tab height and border width. | Host owns active ID. Arrow keys navigate enabled tabs. React supports automatic/manual activation, orientation and a trigger renderer. Inactive React panels stay mounted and inert. Go retains the selection signal. |
| `Disclosure`, `DisclosureView` | `kit.Disclosure`, `controls.DisclosureView`, `Form.Disclosure` | Button or supplied trigger/section appearance. Expanded and disabled semantics. | Host owns open. A trigger requests toggling. Pass label, body and optional custom trigger. Collapsing moves focus out of the hidden panel. |
| Use a host checkbox or radio group | `kit.Checkbox`, `kit.RadioGroup`, `controls.SwitchGroup`, `Form.ToggleField` | Palette check mark and label, radio button paint or typed switch appearance. | Host supplies a bool or option signal. The widget updates it and notifies the host. Radio navigation and disabled items stay in the widget. |

## Patterns

| React `/patterns` | Native entry | Theme and states | State, event, extension and lifetime |
| --- | --- | --- | --- |
| `FieldGroup`, `Card` | `kit.Card`, `kit.PaintCard`, `kit.SurfaceBorderWidth`, `patterns.FormStack`, `Form.Section`, `Form.InformationCard` | Fieldset layout or `card` surface. Default fill or gradient, ink, border, radius and shadow. | Host renders children, heading and actions. React exposes the fieldset/article ref and native attributes. Plain cards own no selection or activation. |
| `Header`, `SearchField`, `FilterGroup` | `Toolbar.Header`, `kit.SearchField`, `kit.SearchSuggestions`, `kit.FilterGroup`, `patterns.NewSearchTools` | Header slots, `field` for search, buttons for filters. The toolbar can use typed appearances. | Host owns query and results. Forward the suggestion ID and keyboard ref. React exposes composition state, leading/actions and row attributes. Go exposes editor and popup hooks. A second filter activation clears the selection. |
| `ChoiceButtons` | `Form.Choices`, `Form.ChoiceCard` | Button/primary paint. Portable Native choice cards use `card`. Segmented rows retain their own appearance. | Host owns the active value and can defer a change. Clicking the active option does nothing. Pass group label, disabled options and layout. |
| `InlineConfirmation` | `controls.InlineConfirmation`, `Form.InlineConfirmation` | Host classes and confirm slot, or typed destructive and cancel appearances. | Host supplies open and request/cancel/confirm handlers. Preserve supplied focus props on a custom confirm renderer. |
| `StatusActions` | `Form.StatusActions`, `Form.StatusBadge`, `patterns.StatusActions`, `patterns.StatusBadge` | Forms use positive/neutral text and background pairs and a decorative indicator. Standalone Go helpers follow the local palette, including transparent windows. | Host supplies status, variant and any commands. Changes announce the status. The host determines whether an operation succeeded. |
| `ShortcutKeys`, `ShortcutRemove` | `Form.Shortcuts` | Load `@deziro/ui-react/styles/components/shortcut-keys.css`. Keys, placeholder, recording, unset, remove and disabled. | Host supplies key names, placeholder, accessible remove label, handlers and recording state. The library displays the binding. Registration and conflicts stay in the application. |
| `VirtualList` | `patterns.VirtualList`, `patterns.VirtualListState{}` | Layout, row slots, theme layout key, overscan and caller status renderer. | Host owns rows, stable keys, selection and page key/phase. Library retains a logical scroll position and requests a ready page once per key. Async failure and retry state belong to the host. React exposes a list ref. Reset Go list state for a new collection. |
| `SelectableRow`, `BatchToolbar` | `controls.SelectableRow`, `controls.BatchToolbar`, `Toolbar.SelectionToolbar` | Selection, disabled and action slots. | Host supplies checked state, count and toggle/batch handlers. Selection mode routes activation through the selection control and suppresses nested commands. |
| `ItemCard`, `ItemCardMeta`, `ItemCardContent`, `ItemCardPlaceholder` | `patterns.ItemCard`, `Cards.ItemCard`, `Cards.InsetItemCard`, `Cards.SelectableItemCard` | `card` in portable content cards. Compact, selected, read-only, leading, body and details. The low-level Go function also accepts a frame painter. | Host owns selection, content, badges, reordering and activation. React forwards a div ref. The Go body receives available width. Keep stable row keys when editing or reordering. |
| `ItemCardAction`, `ItemCardActions`, `ItemCardBadge`, `ItemCardBadges` | `patterns.CardActions`, `patterns.CompactCardActions`, `patterns.StyledCardCommands` | Button, pressed state and semantic badges. Compact commands can be a floating layer. | Host supplies icons, accessible names, command handlers and badge colors. Hidden commands leave tab order and pointer hit testing. |
| `ItemCardImage`, `AttachmentGallery`, `attachmentKind` | `Cards.CardImage`, `Cards.AttachmentGallery` | Thumbnail layout, compact/expanded, placeholder, pending and error slots. | Host provides display names, safe sources, alt text and leases. Release resources on replacement/unmount. `attachmentKind` is a presentation helper. |
| `SearchablePicker`, `VirtualPicker` | `patterns.AnchoredPicker`, `patterns.PickerResults`, `patterns.NewPickerSurface` | Palette, row/empty slots, highlight, busy and optional recipe query. | Host owns query, result set and chosen data. Searchable picker accepts active index and move/highlight/activate handlers. Virtual picker takes trigger and input/row renderers. The component manages key routing and popup focus. |
| `RadialMenu` | `patterns.RadialMenu`, `patterns.RadialMenuWithReducedMotion` | Inner/outer slots, empty sectors, active state and dock geometry. | Host supplies band items and pointer/select callbacks. Window placement, auto-hide, command semantics and confirmation policy stay outside the renderer. |
| `CharacterGrid` | `patterns.NewCharacters`, `Characters.CharacterList`, `Characters.Favorites` | Grid, preview and fallback glyphs. | Host supplies groups, names, glyph assets and selection callback. Near the end React requests more through `onLoadMore`. The original character remains the value. |
| `ViewerToolbar`, `ViewerAction`, `ViewerMagnification`, `ViewerPercentage` | `kit.ViewerToolbar`, `controls.NewViewer`, `controls.ImageViewport{}` | Toolbar geometry, pressed actions, icon and title slots. | Host supplies labels, zoom, fit scale, changes and commands. The component owns local pointer/keyboard handling. Host binds actual window drag regions. |
| `ImageViewer`, `VideoPlayer` | `controls.ImageViewport{}`, `kit.VideoSurface` | Media surface, zoom and playback controls. Platform playback capabilities differ. | Host provides sources, labels and resource lifetime. React image reports readiness, fit and zoom changes. Video starts paused by default and releases the media source on replacement/unmount. Handle `onError` and revoke host URLs separately. |
| `ToastStack`, `ProgressToastStack` | `patterns.NewFeedback`, `Feedback.Toast`, `Feedback.ProgressToast` | React imports notification CSS automatically. Semantic surface, progress, done, error and motion. Desktop class names require the host skin. | Host owns stable IDs, messages, expiry and placement. Progress uses 0–1. Supply localized dismissal text and remove the matching ID in the callback. |

## Native desktop paint boundaries

Use `desktop.FromRecipe` to bind a kit to a single desktop surface. A
host with an existing typed appearance can opt in with `WithRecipe(&kit)`
on `patterns.Form`, `Cards`, `Dialogs` or `Inputs`. The returned object
retains the layout and callbacks. Keep the supplied kit immutable. Pass
`nil` to use just the original typed paint. For a standalone control,
prefer the kit's constructors. `PaintCommand`, `PaintCard` and `PaintDialog`
apply the same paint to a host-created element. The host keeps its
handlers, focus rules and layout.

`desktop.FromRecipe` is the full typed composition route. Its methods
keep application state outside the renderer. This table identifies the
parts affected by portable recipes in the current source.

| Route | Through the scoped kit | Retained appearance or fallback |
| --- | --- | --- |
| `Cards().ItemCard` and compact variants, `Form().InformationCard`, nonsegmented choices | `card.default`, including gradients and main text | Host width, padding, metadata, badges and explicit rich-text runs. Interactive `PaintCard` accepts selected, hover, pressed and disabled paint. A focus or selection ring stays visible for default-only themes. A host-painted skin can provide its own state layers. |
| `Dialogs().DialogView` and `Confirmation` | `dialog.default` for editor, confirmation and scrolling panel, title typography, backdrop and fallback | Layout widths, gutters, close icon, field labels, custom children and footer arrangement. |
| `Dialogs().DialogActions`, `Dialogs().Button`, `Inputs().Button` | `primaryButton` for confirm or primary, `button` for cancel/ordinary, live busy or disabled predicates | Host action order, labels and callbacks. Explicit disabled ink or fill avoids a second dimming pass. |
| `Inputs`, `Form`, `Toolbar`, `Characters` | Semantic palette, host font, selected field/button paint and status roles | Do not assume every specialized icon, segment, grid, rail or input implements every recipe state. Use direct kit controls for full field state paint. |
| `CardCommands`, `TagSuggestions`, `AttachContextMenu` | Action paint uses the kit. Suggestions and context menus use typed palette appearances | Host data and keyboard-focus policy. Window and file operations remain with the host. |

## Other public entries

`@deziro/ui-react/theme` also exports `WindowSurface`, `OverlayHost`,
`OverlayPortal`, `useOverlayHost`, `useThemeLayout` and `useThemeMotion`.
The nearest overlay host owns the popup. Dialog descendants use a local
host. `/theme-ids` and `/themes` expose metadata. `/dialog` exposes the
dialog primitives. `/fuzzy`, `/attachment-layout`, `/preview-image-geometry`
and `/scroll-coalesce` are helpers. See the [export map](../packages/ui-react/package.json)
for optional CSS entries. Go `theme` provides typed defaults and
`searchtext` provides matching helpers. See the [inventory](library-inventory.md)
for historical names and product ownership.
