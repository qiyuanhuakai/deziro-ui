# Library inventory and migration ownership

For new work start with [component contracts](components.md), [runnable examples](../examples)
and [current support](support.md). This inventory records origins and migration ownership.

This inventory maps the v0.4.1 compatibility components to their intended
owners and records the independent controls tested at `4e0729a`. The DezirClip
reference checkout is `2da6d20f`. Its Web and Native manifests both consume
v0.4.1. There are 62 React source files importing the package and 60 Go
source files referencing the old Kit or presets in that checkout.

The groups below cover the 47 React component modules re-exported at the
package root and the public methods of the Native compatibility Kit. Names
within a group identify where to check callers and tests before changing an
entry. Product wrappers keep the settings, history and actions they own.
Controls own transient interaction such as focus, highlighting and popup
visibility. The host owns controlled values, user-facing copy and callbacks.

| Area | React compatibility modules | Native compatibility methods | Intended owner and migration |
| --- | --- | --- | --- |
| Buttons and removal | `RemoveButton` | `Button` (Kit and package), `IconButton`, `PreviewAction`, `HotkeyRemoveButton`, `SettingsRemoveButton`, `TagToolbarButton` | Library Button and IconButton own interaction. The consumer supplies purpose, tooltip, icon and action. Remove and window close each get an accessible name. |
| Fields and controls | `TextField`, `SettingsField`, `SettingsToggle`, `SettingsSlider`, `SettingHelp` | `TextField`, `NumberField`, `TextArea`, `Checkbox`, `Slider`, `SettingHelp`, `SettingsField`, `SettingsFieldLabel`, `SettingsInlineLabel`, `SettingsLabel`, `SettingsNumberField`, `SettingsDetailToggle`, `SettingsToggle`, `SettingsToggleField` | Library field, check, toggle, slider and help patterns own interaction and indications. DezirClip owns validation, settings bindings, units and messages. |
| Selection and choice layouts | `ThemedSelect`, `SettingsChoices`, `FilterChips` | `Combo`, `Select`, `SearchSelect`, `SettingsChoices`, `Filters`, `PickerRow`, `TileButton`, `TileGrid` | Library Select, ComboBox, choice group, tile and chip patterns. The caller owns filter meanings, row summaries and values. |
| Modal and context menu | `ConfirmDialog`, `ContextMenu` | `ConfirmDialog`, `Dialog`, `ContextMenu` | Library Dialog and Menu own popup layering, navigation and dismissal. The host supplies action identifiers, menu text and confirmation semantics. |
| Notification and scroll | `ProgressToast`, `ToastContainer`, `ScrollToTopButton`, `WheelHotZone` | `ProgressToast`, `Toast`, `ScrollToTopButton`, `WheelHotZone` | React `ToastStack` and `ProgressToastStack` own status presentation. Library scroll controls handle gestures and focus. The host schedules notifications and owns their wording and document position. |
| Settings layout | `SettingsDisclosure`, `SettingsRail`, `SettingsFooter`, `SettingsSectionCard` | `SettingsDisclosure`, `SettingsRail`, `SettingsRailWidth`, `SettingsFooter`, `SettingsSectionCard`, `SettingsSectionContentWidth`, `SettingsSectionGrid`, `SettingsSectionStack` | Library disclosure, navigation and section layout patterns. DezirClip owns which pages open, when they open and their contents. |
| Window shell | `AppHeader` | `Header`, `FloatingPanel`, `WindowContent` | The optional desktop shell and generic window actions are separate from the browser core. DezirClip supplies appearance policy, window routing, pinning and toolbar order. |
| Search and history | `SearchBar`, `SearchHistory`, `ClipboardSearch`, `VirtualClipboardList`, `HistoryCard`, `HistoryOCR`, `MatchHighlight` | `SearchBar`, `SearchField`, `SearchHistory`, `ClipboardSearch`, `HistoryList`, `HistoryCard`, `HistoryCardActions`, `HistoryCardMeta`, `HistoryCardTags`, `HistoryImage`, `HistoryOCRBadge`, `HistoryOCRResult`, `MatchHighlight`, `ParseHistoryRichText` | The library can provide search input, card slots, list viewport and highlighted spans. DezirClip owns query semantics, history, paging and selection policy, sensitive data and OCR status. |
| Quick paste | `QuickPastePanel`, `QuickPasteRings` | `QuickPastePanel`, `QuickPasteRings`, `QuickPasteRow`, `QuickPasteSearch` | DezirClip owns targeting, paste and ranking. Generic list, selection and radial geometry are renderer capabilities if shared by a second consumer. |
| Media and preview | `AttachmentPreview`, `PreviewImage`, `PreviewText`, `PreviewToolbar`, `VideoPlayer` | `AttachmentGallery`, `AttachmentPreview`, `HistoryAttachments`, `AttachmentFilenameHeight`, `AttachmentGalleryHeight`, `ParsePreviewAttachments`, `PinnedVideo`, `PreviewImage`, `PreviewText`, `PreviewToolbar`, `PreviewResizeHandles`, `PreviewMetadataIcon`, `VideoCover` | Library media, toolbar and resizable layout patterns can consume supplied data. DezirClip owns attachment policy, pinning, open actions and source wording. |
| Tags | `TagDialog`, `TagSuggestions`, `TagToolbar` | `TagBatchToolbar`, `TagConfirmation`, `TagHistoryEntry`, `TagNameField`, `TagNavigation`, `TagPicker`, `TagRailChoice`, `TagSearch`, `TagSuggestions`, `TagToolbar`, `TagToolbarTitle`, `MatchesTagName` | DezirClip owns tag existence, assignment and management. Library pieces are Dialog, Field, Menu, rail and toolbar. |
| Characters | `EmojiPicker`, `EmojiFavoriteTiles` | `CharacterContent`, `CharacterGrid`, `CharacterList`, `CharacterPanel`, `CharacterSearch`, `CharacterTabs`, `EmojiAddTile`, `EmojiFavorites`, `EmojiFavoriteTile`, `EmojiGrid`, `EmojiTabs` | Library grid, tabs and tiles. DezirClip owns catalog, Unicode search, favorite mutations and paste. |
| Hotkeys | `HotkeyBinding` | `HotkeyBinding`, `HotkeyError`, `HotkeyList`, `HotkeyListEditor`, `HotkeyListWithOptions`, `HotkeyRow`, `HotkeyRowWithOptions`, `WithHotkeyPlatform` | `patterns.Form.Shortcuts` displays the caller’s recording state and formats keycaps. Product owns OS registration, removal policy, reserved shortcuts, help text and conflict rules. |
| Appearance | `SettingsAppearance` | `SettingsBackground`, `SettingsThemeManager` | DezirClip owns importing, saving and assigning themes, fonts and backgrounds. Library scope and theme resolution accept the supplied appearance. |
| Privacy | `PrivacySettings` | `PrivacyDetectionOptions`, `PrivacyPatternsField`, `PrivacyRuleCard`, `PrivacyRuleGrid`, `PrivacyRulesHeading`, `SourceExclusionField` | DezirClip owns rule validation, privacy semantics and source matching. UI can use generic fields, cards and choices. |
| Capture and CLI | `SettingsCapture`, `CLISettings` | `CaptureEngineStatus`, `CaptureSettingsActions`, `CaptureSettingsHeading`, `FixedCaptureRenderer`, `SettingsStatusBadge`, `CLISettings` | DezirClip owns capability state, platform actions and copy. Generic status, section and action components can render the resulting values. |
| Data and release | `SettingsData`, `BackupDialog`, `SettingsUpdate` | `SettingsDataAction`, `SettingsDataActions`, `SettingsDataPath`, `BackupActions`, `BackupChoices`, `BackupDialog`, `BackupError`, `BackupField`, `BackupPreview`, `BackupReplaceConfirmation`, `UpdateAction`, `UpdateActions`, `UpdateProgress`, `UpdateVersionRow` | DezirClip owns import, export, updater state, channel labels and confirmations. Library pieces include dialog, progress, choice and field patterns. |
| Palette configuration | `/themes`, `/native-appearance` | `NewKit`, `Apply`, `ApplyAppearance`, `DefaultWidgetStyle`, `WithBackdropTintPower`, `WithFloatingTheme`, `WithInterfaceFont`, `WithMonospaceFont`, `WithSurfaceOpacity` | Library theme resolution and renderer capabilities. Consumers own which appearance is chosen and can preserve their old global shell during migration. |

The old React root and `/components/*` expose those same modules. The pure
layout and matching helpers have their own exports and can migrate on the
schedule of the consumers that own the surrounding behavior.

## Current additions in 0.10

Use [`ui-native/dui`](../packages/ui-native/dui) for a new desktop window.
The scoped binding retains typed recipes and skin material choices. The
[Explorer](explorer.md) and [mixer](../examples/native/cmd/knob) are
independent Native consumers. The [extension contract](extensions.md)
covers the same namespaced parts in author JSON, Native and React.
Use the [upgrade guide](migration-0.10.md) and [checked API inventory](../scripts/api)
for current versions and names. Earlier sections below record the migration history.

## Public entry points and migration

| Status in v0.7.0 | React | Native | Consumer contract |
| --- | --- | --- | --- |
| Stable scoped entry points | [`/controls`](../packages/ui-react/src/controls.tsx), [`/patterns`](../packages/ui-react/src/patterns.tsx), [`/theme`](../packages/ui-react/src/theme.tsx), `/dialog`, `/styles/core.css` | [`controls`](../packages/ui-native/controls), [`patterns`](../packages/ui-native/patterns), [`theme`](../packages/ui-native/theme), [`desktop`](../packages/ui-native/desktop) | The host supplies state, translated copy, media and actions. An overlay uses the nearest `ThemeRoot` or a captured Go `controls.Kit` for deferred presentation. |
| Stable opt-in | Named CSS entries in the [export map](../packages/ui-react/package.json), `/recipes/*.json`, `/theme-ids`, the theme identifiers and types from `/themes` | [Original themes](../packages/ui-native/themes), [`ui-presets`](../packages/ui-presets) recipe and palette access via `ReadRecipe`, `Select` and `Preset.Tokens`, [recipes](../packages/ui-presets/recipes) and [Native appearances](../packages/ui-presets/recipes/native) | The desktop shell applies to the declared host. Native consumers can supply their own recipe, use five dual-licensed originals or opt into the eight-theme MyGo collection. React exposes six themes. |
| Stable utilities | `/fuzzy`, `/attachment-layout`, `/preview-image-geometry`, `/scroll-coalesce` | [`searchtext`](../packages/ui-native/searchtext) | Keep query interpretation, media policy and scroll behavior in the consuming feature. |
| Removed product compatibility | Package root, `/components/*`, `/styles/base.css`, wildcard `/styles/*`, `/native-appearance`, and `loadBuiltinTheme` from `/themes` | `uikit`, `Preset.Kit` and the fixture-only `Preset.ShowcasePadding` | Map views to scoped controls and patterns using the component inventory above. Resolve paint in `ThemeRoot` or `controls.Kit`, move the shell to the explicit desktop entry or product shell, and keep gallery padding in fixtures. |
| Stable legacy theme adapter | The legacy stylesheet path in a host document that explicitly opts into imported CSS | `presets.Imported`, `Preset.CSSStyles` and `ui-native/csscompat` | Saved CSS stays in the product's storage and retains its current behavior through the optional adapter. New scoped views use the compiled-recipe entry. |
| Experimental capabilities | The legacy CSS recipe review tool and cross-platform transparent window effects | The legacy CSS recipe review tool and `Preset.SurfaceTint`, `Preset.WindowBackground` and `Preset.SystemBackdropBackground` material results | Review conversion diagnostics and choose the fallback. Verify the host's transparent window and system backdrop on the target platform. |

### Retirement status

The React and Native source manifests in [DezirClip's v0.6.1 migration](https://github.com/qiyuanhuakai/dezirclip/commit/6de405bb138c618155a4bdd96d6f6d3a59c4c87c)
pin the released packages. [DezirClip v0.3.0-beta.3](https://github.com/qiyuanhuakai/dezirclip/releases/tag/v0.3.0-beta.3)
pins the released React, Native and Presets `v0.6.2` packages. It still
uses `/components/*`, explicit legacy styles and `uikit` in production
views. [DezirClip at 0ef25bda](https://github.com/qiyuanhuakai/dezirclip/tree/0ef25bdabae4595f174804baf643f00645606610)
pins the public v0.6.4 packages. It removes the React `/components/*`
imports and all direct Go `uikit` imports, including gallery and test
files. The remaining `recipe.Kit(mode)` builds a scoped kit from a
compiled theme. This is separate from the removed `Preset.Kit()`.

[DezirClip at 4331dc44](https://github.com/qiyuanhuakai/dezirclip/tree/4331dc44c34f3ba9ee0bd8beb03062571e7686f5)
also owns page layout and saved CSS. Its theme audit rejects imports outside
the named widget, shell and preset entries. The five explicit component
stylesheets are buttons, desktop-select, header-layout, shortcut-keys and
viewer-toolbar. See the [v0.7 upgrade table](migration-0.7.md).

The [v0.5.0 inventory](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.5.0/docs/library-inventory.md#public-entry-points-and-migration)
documents the migration to scoped entry points. The
[v0.6.0 Native guide](https://github.com/qiyuanhuakai/deziro-ui/blob/v0.6.0/packages/ui-native/README.md)
describes retained views, signals and callbacks. The public release notes for
[v0.5.0](https://github.com/qiyuanhuakai/deziro-ui/releases/tag/v0.5.0) and
[v0.6.0](https://github.com/qiyuanhuakai/deziro-ui/releases/tag/v0.6.0) record
artifact provenance. The retained-view guide supplements the API migration and
the [v0.6.1 release](https://github.com/qiyuanhuakai/deziro-ui/releases/tag/v0.6.1)
is a patch in the same minor series.

Version 0.7.0 retires the product entry points under the
[published compatibility policy](specs/general-purpose-multitheme-library.md#8-兼容与版本政策).
The optional saved CSS adapter remains available.

[React consumer guide](../packages/ui-react/README.md) · [Native consumer guide](../packages/ui-native/README.md) · [Theme authoring and migration](legacy-theme-migration.md) · [Verification](verification.md)

## Theme sources and compatibility

| Input or output | Owner and license | Current behavior |
| --- | --- | --- |
| Standard roles in `design/tokens.json` | Shared design source. The generated Native defaults are [dual licensed](../LICENSE.md). | Generates the default Native palette and the React surface variables. Used by an independent Native runtime without presets. |
| FlatWhite (`macos`), Liquid Glass and Sci-Fi | Original dual-licensed author descriptors and compiled recipes by qiyuanhuakai. Shared React CSS and Native desktop appearances retain GPL-3.0. | These three JSON recipes ship in Native, Go Presets and React. |
| Cove and Folio | Original [Native skins](native-skins.md) and portable recipes under the same dual license. | `ui-native/themes` embeds all five originals. Go Presets adds the three upstream-derived themes. |
| Retro, Mica and Acrylic | Styles derived from the upstream theme work. The distributed React CSS and sampled Native package retain GPL-3.0. | The author descriptors supply scoped recipes in light and dark. Legacy CSS supplies the compatibility output and its widget samples. |
| `builtin-presets.json` and `builtin-*-appearance.json` | Generated GPL Native data | The compiler uses the shared theme descriptors, Native palette overrides and appearance sources. `presets.ReadRecipe` loads compiled data for the Native renderer. The G0 baseline used 338 browser-sampled widget records per theme and mode. |
| `theme.WidgetStyle` | Dual-licensed drawing interface with no built-in sampled data | Covers fill ranges, borders, corners, outlines, gradients, shadows, blur, fonts and motion. Layout constraints such as max lines and min dimensions are mixed with computed coordinates, entrance geometry and gallery padding. The recipe transition needs to keep useful constraints and move gallery-only measurements into fixtures. |
| Scoped `ResolvedTheme` and `Kit.Scope` | Scoped render APIs in their existing package licenses | All six compiled recipes style Button, Field, Dialog, Menu, Card and Tabs in both modes. The remaining component recipes and legacy CSS migration are tracked in the [verification status](verification.md#implementation-status). |
| DezirClip `dezirclip-theme` version 1 | DezirClip owns import, storage and the saved source | The JSON carries the identifier, display metadata, base theme and CSS. It allows at most 32 catalog entries and 256 KiB per package. Web consumes the CSS using the legacy path. Native `presets.Imported` interprets the supported CSS declarations for the selected base and mode. |

The legacy release tarball is 202,156 bytes. The locally packed trial at
`4e0729a` is 208,836 bytes. These archives include their exported source and
build artifacts. The two standalone Go modules resolved 187 dependency
packages for the independent MIT form and 213 for the compatibility form
with GPL presets. Transitive Go package counts and compressed React archive
sizes measure distribution inputs. First presentation, overlay latency,
long-list scroll and idle resources require matched live runtime observations.
[Published baseline](https://github.com/qiyuanhuakai/deziro-ui/releases/tag/v0.4.1)
[Scoped trial workflow](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/47277367123)

## 0.7.2 desktop boundaries

The optional [legacy Web desktop styles](../design/web-desktop/README.md) have their own maintenance scope. They remain CSS, outside the portable recipe and Native renderers. G4 covers the shared author model and renderer extensions, without claiming retirement of this opt-in export.

G3/A13 checks both badge states in every built-in light and dark mode. The text and opaque background use separate role pairs. The bright positive indicator is decorative. The React browser test reads computed foreground, background and dot colors. The Native test compares the compiled roles with typed form paint and checks each text pair at 4.5 or higher.

For G5 use `ui-native/desktop.FromRecipe` with a validated `controls.Kit`, host metrics and per-window options. The desktop renderer shares layout defaults with the saved-style adapter. It needs no selector catalog, CSS parsing, or GPL preset module.

Version 0.8.1 recognizes the original FlatWhite and Liquid Glass modes, including their v0.8.0 compiled JSON. Both `FromRecipe` and `FromSkin` apply the desktop component appearances to these modes. The window uses its original face and scoped controls retain the compiled font stack. A visual change to either mode is treated as a custom theme. Cove and Folio select their bundled Native skin through `FromRecipe`, while explicit `FromSkin` choices have priority. See the [binding guide](native-skins.md).

Use `Form.StatusActions` for themed status rows and `Form.StatusBadge` for a single badge. Standalone helpers use the local context palette and resolve the control surface on transparent windows.
