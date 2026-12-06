# Library inventory and migration ownership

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
| Hotkeys | `HotkeyBinding` | `HotkeyBinding`, `HotkeyError`, `HotkeyList`, `HotkeyListEditor`, `HotkeyListWithOptions`, `HotkeyRow`, `HotkeyRowWithOptions`, `WithHotkeyPlatform` | Capturing and displaying a chord can be a library primitive. Product owns OS registration, reserved shortcuts, help text and conflict rules. |
| Appearance | `SettingsAppearance` | `SettingsBackground`, `SettingsThemeManager` | DezirClip owns importing, saving and assigning themes, fonts and backgrounds. Library scope and theme resolution accept the supplied appearance. |
| Privacy | `PrivacySettings` | `PrivacyDetectionOptions`, `PrivacyPatternsField`, `PrivacyRuleCard`, `PrivacyRuleGrid`, `PrivacyRulesHeading`, `SourceExclusionField` | DezirClip owns rule validation, privacy semantics and source matching. UI can use generic fields, cards and choices. |
| Capture and CLI | `SettingsCapture`, `CLISettings` | `CaptureEngineStatus`, `CaptureSettingsActions`, `CaptureSettingsHeading`, `FixedCaptureRenderer`, `SettingsStatusBadge`, `CLISettings` | DezirClip owns capability state, platform actions and copy. Generic status, section and action components can render the resulting values. |
| Data and release | `SettingsData`, `BackupDialog`, `SettingsUpdate` | `SettingsDataAction`, `SettingsDataActions`, `SettingsDataPath`, `BackupActions`, `BackupChoices`, `BackupDialog`, `BackupError`, `BackupField`, `BackupPreview`, `BackupReplaceConfirmation`, `UpdateAction`, `UpdateActions`, `UpdateProgress`, `UpdateVersionRow` | DezirClip owns import, export, updater state, channel labels and confirmations. Library pieces include dialog, progress, choice and field patterns. |
| Palette configuration | `/themes`, `/native-appearance` | `NewKit`, `Apply`, `ApplyAppearance`, `DefaultWidgetStyle`, `WithBackdropTintPower`, `WithFloatingTheme`, `WithInterfaceFont`, `WithMonospaceFont`, `WithSurfaceOpacity` | Library theme resolution and renderer capabilities. Consumers own which appearance is chosen and can preserve their old global shell during migration. |

The old React root and `/components/*` expose those same modules. The legacy
helpers `/fuzzy`, `/attachment-layout`, `/preview-image-geometry` and
`/scroll-coalesce` retain their current consumers. Keep helper code with the
area that owns its policy. Pure layout and matching helpers can be assessed
separately from the component migration.

The new React `/controls` contains Button, Field, Dialog, Menu and Select.
`/patterns` exposes FieldGroup and Card. `/theme` provides ThemeRoot, OverlayHost and
OverlayPortal. `/dialog` exposes the same Dialog as the controls entry. The
core stylesheet and optional desktop shell are separate exports. Native
`controls.Kit` contains Button, Field, Dialog, Menu and Card, scoped palettes
and deferred palette capture. `patterns.LabeledField` combines the label and
field. Deferred overlays can use the captured scope.
[Current verification](verification.md)

## Theme sources and compatibility

| Input or output | Owner and license | Current behavior |
| --- | --- | --- |
| Standard roles in `design/tokens.json` | Shared design source. The generated Native defaults are MIT. | Generates the default Native palette and the React surface variables. Used by an independent MIT runtime without presets. |
| FlatWhite (`macos`), Liquid Glass and Sci-Fi | Original styles by qiyuanhuakai. The distributed React CSS and sampled Native package retain GPL-3.0. | Legacy CSS is authoritative in light and dark. |
| Retro, Mica and Acrylic | Styles derived from the upstream theme work. The distributed React CSS and sampled Native package retain GPL-3.0. | Legacy CSS is authoritative in light and dark. |
| `builtin-presets.json` and `builtin-widget-styles.json` | Generated GPL Native data | The browser samples React CSS in the showcase. There are 12 palettes and 338 widget records per theme and mode. `presets.Select(...).Kit()` combines the results with the MIT renderer. |
| `theme.WidgetStyle` | MIT drawing interface with no built-in sampled data | Covers fill ranges, borders, corners, outlines, gradients, shadows, blur, fonts and motion. Layout constraints such as max lines and min dimensions are mixed with computed coordinates, entrance geometry and gallery padding. The recipe transition needs to keep useful constraints and move gallery-only measurements into fixtures. |
| Scoped `ResolvedTheme` and `Kit.Scope` | Scoped render APIs in their existing package licenses | All six compiled recipes style Button, Field, Dialog, Menu and Card in both modes. The remaining component recipes and the migration away from legacy CSS are tracked in the [verification status](verification.md#implementation-status). |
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
