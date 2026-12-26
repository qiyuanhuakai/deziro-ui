// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only
import { mkdirSync, readFileSync, readdirSync, writeFileSync } from "node:fs";
import { maintainLegacyDesktop } from "./legacy-desktop.mjs";
import { compileTheme } from "./compile-theme.mjs";
import { compileWebMenuAppearance } from "./compile-web-menu-appearance.mjs";
import { compileWebScrollbarAppearance } from "./compile-web-scrollbar-appearance.mjs";
import { compileWebSelectAppearance } from "./compile-web-select-appearance.mjs";
import { compileWebSettingsAppearance } from "./compile-web-settings-appearance.mjs";
import { compileWebSemanticAppearance } from "./compile-web-semantic-appearance.mjs";
import { compileNativeBackupAppearance } from "./compile-native-backup-appearance.mjs";
import { compileNativeCardAppearance } from "./compile-native-card-appearance.mjs";
import { compileNativeCardActionsAppearance } from "./compile-native-card-actions-appearance.mjs";
import { compileNativeCharacterAppearance } from "./compile-native-character-appearance.mjs";
import { compileNativeFieldAppearance } from "./compile-native-field-appearance.mjs";
import { compileNativeHeaderAppearance } from "./compile-native-header-appearance.mjs";
import { compileNativeHistoryDetailsAppearance } from "./compile-native-history-details-appearance.mjs";
import { compileNativeMediaAppearance } from "./compile-native-media-appearance.mjs";
import { compileNativeMenuAppearance } from "./compile-native-menu-appearance.mjs";
import { compileNativeModalAppearance } from "./compile-native-modal-appearance.mjs";
import { compileNativePalette } from "./compile-native-palette.mjs";
import { compileNativePreviewAppearance } from "./compile-native-preview-appearance.mjs";
import { compileNativeSearchCompatibilityAppearance } from "./compile-native-search-compatibility-appearance.mjs";
import { compileNativeSearchAppearance } from "./compile-native-search-appearance.mjs";
import { compileNativeSwitchAppearance } from "./compile-native-switch-appearance.mjs";
import { compileNativeTagAppearance } from "./compile-native-tag-appearance.mjs";
import { compileLayeredNativeAppearance } from "./native-appearance.mjs";

const args = process.argv.slice(2);
if (args.length > 1 || (args.length === 1 && args[0] !== "--check")) {
  throw new Error("Usage: node scripts/compile-builtin-themes.mjs [--check]");
}
const check = args[0] === "--check";
const source = new URL("../design/theme-recipes/", import.meta.url);
// A license string alone must never opt a new preset into the Native module.
// A shared theme can ship a Native skin without forfeiting its React recipe.
const nativeOnly = new Map([["cove.json", "cove"], ["folio.json", "folio"]]);
const originals = new Map([
  ...nativeOnly,
  ["scifi.json", "scifi"],
  ["flatwhite.json", "macos"],
  ["liquid-glass.json", "liquid-glass"],
]);
const nativeRecipes = new Map();
const recipes = new Map();
for (const name of readdirSync(source).filter(name => name.endsWith(".json")).sort()) {
  const compiled = compileTheme(JSON.parse(readFileSync(new URL(name, source), "utf8")));
  if (recipes.has(compiled.id) || nativeRecipes.has(compiled.id)) throw new Error(`Duplicate builtin theme ID: ${compiled.id}`);
  if (originals.has(name)) {
    if (compiled.id !== originals.get(name) || compiled.author !== "qiyuanhuakai" || compiled.license !== "LicenseRef-MITNC-1.0 OR GPL-3.0-only") {
      throw new Error(`Unexpected original theme identity or license: ${name}`);
    }
    nativeRecipes.set(compiled.id, compiled);
  }
  // Only the six cross-renderer presets own Web and compatibility catalogs.
  if (!nativeOnly.has(name)) recipes.set(compiled.id, compiled);
}
if (nativeRecipes.size !== originals.size) throw new Error("Missing original theme descriptor");

function writeAppearance(output, expected) {
  if (check) {
    if (readFileSync(output, "utf8") !== expected) throw new Error(`Generated theme file has drifted: ${output}`);
  } else {
    writeFileSync(output, expected, "utf8");
  }
}

function writeRecipes(destination, entries) {
  if (!check) mkdirSync(destination, { recursive: true });
  for (const name of readdirSync(destination)) {
    if (name.endsWith(".json") && !entries.has(name.slice(0, -5))) throw new Error(`Orphaned builtin recipe: ${new URL(name, destination)}`);
  }
  for (const [id, compiled] of entries) {
    writeAppearance(new URL(id + ".json", destination), JSON.stringify(compiled, null, 2) + "\n");
  }
}

// Emit portable recipes before reading any shared desktop appearance data.
writeRecipes(new URL("../packages/ui-native/themes/", import.meta.url), nativeRecipes);
const originalsLicense = readFileSync(new URL("../packages/ui-native/LICENSE", import.meta.url), "utf8");
const allNative = new Map([...recipes, ...nativeRecipes]);
const nativeSkins = new Map([...originals, ["retro.json", "retro"], ["mica.json", "mica"], ["acrylic.json", "acrylic"]]);
const skinSource = new URL("../design/native-skins/", import.meta.url);
for (const file of readdirSync(skinSource)) {
  if (file.endsWith(".json") && !nativeSkins.has(file)) throw new Error(`Unregistered Native skin: ${file}`);
}
const skins = new Map([...nativeSkins].map(([file, id]) => [
  id, JSON.parse(readFileSync(new URL(file, skinSource), "utf8")),
]));
writeRecipes(new URL("../packages/ui-native/themes/skins/", import.meta.url), new Map([...skins].filter(([id]) => nativeRecipes.has(id))));
writeRecipes(new URL("../packages/ui-presets/recipes/skins/", import.meta.url), skins);
for (const [path, catalog] of [["ui-react/src/recipes", recipes], ["ui-presets/recipes", allNative]]) {
  const destination = new URL(`../packages/${path}/`, import.meta.url);
  writeRecipes(destination, catalog);
  writeAppearance(new URL("LICENSE-ORIGINALS", destination), originalsLicense);
}

const paletteSource = new URL("../design/native-palette.json", import.meta.url);
const paletteOutput = new URL("../packages/ui-presets/builtin-presets.json", import.meta.url);
const palette = compileNativePalette(JSON.parse(readFileSync(paletteSource, "utf8")), recipes);
writeAppearance(paletteOutput, JSON.stringify(palette, null, 2) + "\n");

const semanticSource = new URL("../design/web-semantic-appearance.json", import.meta.url);
const { stylesheet, compat } = compileWebSemanticAppearance(JSON.parse(readFileSync(semanticSource, "utf8")), recipes);
writeAppearance(new URL("../packages/ui-react/src/styles/preset-semantic.css", import.meta.url), stylesheet);
const scrollbarSource = new URL("../design/web-scrollbar-appearance.json", import.meta.url);
const scrollbar = compileWebScrollbarAppearance(JSON.parse(readFileSync(scrollbarSource, "utf8")));
writeAppearance(new URL("../packages/ui-react/src/styles/preset-scrollbar.css", import.meta.url), scrollbar.stylesheet);
// Separate, opt-in GPL desktop compatibility output. Never feeds recipe compilation.
maintainLegacyDesktop(recipes, compat, scrollbar, writeAppearance);

for (const [family, compile] of [
  ["menu", compileWebMenuAppearance],
  ["select", compileWebSelectAppearance],
  ["settings", compileWebSettingsAppearance],
]) {
  const source = new URL(`../design/web-${family}-appearance.json`, import.meta.url);
  const output = new URL(`../packages/ui-react/src/styles/preset-${family}.css`, import.meta.url);
  const data = compile(JSON.parse(readFileSync(source, "utf8")), recipes);
  writeAppearance(output, data);
}

function writeNativeAppearance(destination, appearance) {
  const data = JSON.stringify(appearance, null, 2)
    .replace(/\[\s+(-?\d[\d.,\s-]*)\]/g, (_, numbers) => "[" + numbers.trim().replace(/\s+/g, " ") + "]") + "\n";
  writeAppearance(new URL("../packages/ui-presets/" + destination, import.meta.url), data);
}

const tagSource = new URL("../design/native-tag-appearance.json", import.meta.url);
const { tags, suggestions } = compileNativeTagAppearance(JSON.parse(readFileSync(tagSource, "utf8")), recipes, palette);
// Form paint belongs to a single optional Native entry. Keep each authored
// widget in one compiled catalog, also consumed by the compatibility kit.
const widgetSources = { tag: tags };
writeNativeAppearance("internal/tagsuggestionsappearance/appearance.json", suggestions);

const cardActionsSource = new URL("../design/native-card-actions-appearance.json", import.meta.url);
const cardActions = compileNativeCardActionsAppearance(JSON.parse(readFileSync(cardActionsSource, "utf8")), recipes, palette);
widgetSources["card-actions"] = cardActions.tags;
writeNativeAppearance("internal/cardactionsappearance/appearance.json", cardActions.actions);

for (const [family, compile, destination] of [
  ["search", compileNativeSearchAppearance],
  ["search-compatibility", compileNativeSearchCompatibilityAppearance],
  ["backup", compileNativeBackupAppearance],
  ["header", compileNativeHeaderAppearance],
  ["switch", compileNativeSwitchAppearance],
  ["card", compileNativeCardAppearance],
  ["character", compileNativeCharacterAppearance],
  ["field", (source, recipes) => compileNativeFieldAppearance(source, recipes, palette), "internal/fieldappearance/appearance.json"],
  ["modal", compileNativeModalAppearance],
  ["menu", (source, recipes) => compileNativeMenuAppearance(source, recipes, palette), "internal/menuappearance/appearance.json"],
  ["preview", compileNativePreviewAppearance],
  ["media", compileNativeMediaAppearance],
  ["settings", compileLayeredNativeAppearance],
  ["select", compileLayeredNativeAppearance],
  ["feedback", compileLayeredNativeAppearance],
  ["history-details", compileNativeHistoryDetailsAppearance],
  ["privacy", compileLayeredNativeAppearance],
  ["hotkey", compileLayeredNativeAppearance],
  ["support", compileLayeredNativeAppearance],
]) {
  const source = new URL(`../design/native-${family}-appearance.json`, import.meta.url);
  const appearance = compile(JSON.parse(readFileSync(source, "utf8")), recipes, family);
  if (destination) writeNativeAppearance(destination, appearance);
  else widgetSources[family] = appearance;
}

const formParts = {
  Readout: ["settings", "settingsDataBlock"],
  ReadoutHeading: ["settings", "settingsDataHeader"],
  ReadoutLabel: ["settings", "settingsDataLabel"],
  Value: ["settings", "settingsDataPath"],
  ValueHover: ["settings", "settingsDataPathHover"],
  ActionRow: ["settings", "settingsDataActions"],
  Action: ["settings", "settingsDataAction"],
  ActionHover: ["settings", "settingsDataActionHover"],
  Remove: ["settings", "settingsRemove"],
  RemoveIcon: ["settings", "settingsRemoveIcon"],
  FooterButton: ["settings", "settingsFooterCard"],
  FooterButtonHover: ["settings", "settingsFooterCardHover"],
  Caption: ["settings", "settingsFooterVersion"],
  FooterLink: ["settings", "settingsFooterLink"],
  FooterLinkHover: ["settings", "settingsFooterLinkHover"],
  Disclosure: ["settings", "disclosure"],
  DisclosureIcon: ["settings", "disclosureChevron"],
  Command: ["feedback", "updateAction"],
  CommandHover: ["feedback", "updateActionHover"],
  CommandDisabled: ["feedback", "updateActionDisabled"],
  ShortcutEditor: ["hotkey", "hotkeyEditor"],
  ShortcutHeader: ["hotkey", "hotkeyEditorHeader"],
  ShortcutRemove: ["hotkey", "hotkeyRemove"],
  ShortcutRow: ["hotkey", "hotkeyRow"],
  ShortcutGroup: ["hotkey", "hotkeyGroup"],
  Keycap: ["hotkey", "hotkeyCap"],
  RecordingKeycap: ["hotkey", "hotkeyCapRecording"],
  ShortcutError: ["hotkey", "hotkeyError"],
  ListHeading: ["privacy", "privacyRulesHeading"],
  ListHeadingLabel: ["privacy", "privacyRulesHeadingLabel"],
  InlineAction: ["privacy", "privacyRuleAction"],
  InlineCancel: ["privacy", "privacyRuleCancel"],
  InformationCard: ["privacy", "privacyRuleCard"],
  InformationTitle: ["privacy", "privacyRuleTitle"],
  InformationDetail: ["privacy", "privacyRuleSource"],
  InformationBody: ["privacy", "privacyRuleScope"],
  TextArea: ["privacy", "privacySourceExclusion"],
  TextAreaFocus: ["privacy", "privacySourceExclusionFocus"],
  Indent: ["privacy", "privacyPatternsContainer"],
  IndentedArea: ["privacy", "privacyPatternsField"],
  IndentedAreaFocus: ["privacy", "privacyPatternsFieldFocus"],
  SwitchGroup: ["privacy", "privacyDetectionOptions"],
  SwitchItem: ["privacy", "privacyDetectionOption"],
  SwitchLabel: ["privacy", "privacyDetectionLabel"],
  PairLabel: ["feedback", "updateVersion"],
  PairValue: ["feedback", "updateVersionValue"],
  ProgressText: ["feedback", "updateProgressText"],
  ProgressTrack: ["feedback", "updateProgressTrack"],
  ProgressFill: ["feedback", "updateProgressFill"],
  ProgressNote: ["feedback", "updateProgressVerified"],
  Commands: ["feedback", "updateActions"],
  Cards: ["settings", "settingsChoiceCards"],
  Card: ["settings", "settingsChoiceCard"],
  CardHover: ["settings", "settingsChoiceCardHover"],
  SelectedCard: ["settings", "settingsChoiceCardActive"],
  Segments: ["settings", "settingsSegments"],
  Segment: ["settings", "settingsSegment"],
  SegmentHover: ["settings", "settingsSegmentHover"],
  SelectedSegment: ["settings", "settingsSegmentActive"],
  Switch: ["switch", "settingsSwitch"],
  SwitchDisabled: ["switch", "settingsSwitchDisabled"],
  Track: ["switch", "settingsSwitchTrack"],
  TrackOn: ["switch", "settingsSwitchTrackOn"],
  Thumb: ["switch", "settingsSwitchThumb"],
  ThumbOn: ["switch", "settingsSwitchThumbOn"],
  Left: ["switch", "settingsSwitchLeft"],
  LeftOn: ["switch", "settingsSwitchLeftOn"],
  Right: ["switch", "settingsSwitchRight"],
  RightOn: ["switch", "settingsSwitchRightOn"],
  Frame: ["settings", "settingsGroup"],
  ExpandedFrame: ["settings", "settingsGroupOpen"],
  Heading: ["settings", "settingsGroupHeader"],
  ExpandedHeading: ["settings", "settingsGroupHeaderOpen"],
  Chevron: ["settings", "settingsGroupChevron"],
  Body: ["settings", "settingsGroupContent"],
  Label: ["settings", "settingsLabel"],
  Row: ["settings", "settingsToggleRow"],
  Description: ["settings", "settingsFieldHelpText"],
  Rail: ["settings", "settingsRail"],
  RailItem: ["tag", "settingsRailItem"],
  SelectedRailItem: ["tag", "settingsRailActive"],
  HelpButton: ["support", "help"],
  HelpHover: ["support", "helpActive"],
  HelpText: ["support", "helpText"],
};
const toolbarParts = {
  Frame: ["header", "header"],
  Row: ["header", "headerTop"],
  Title: ["header", "headerTitle"],
  Button: ["header", "headerButton"],
  Hover: ["header", "headerButtonHover"],
  Pressed: ["header", "headerButtonPressed"],
  Selected: ["header", "headerButtonActive"],
  SelectedHover: ["header", "headerButtonActiveHover"],
  SelectedPressed: ["header", "headerButtonActivePressed"],
  Panel: ["support", "windowContent"],
  Jump: ["support", "scrollToTop"],
  JumpHover: ["support", "scrollToTopHover"],
  Search: ["search-compatibility", "headerSearch"],
  Filters: ["search-compatibility", "headerFilters"],
  Filter: ["search-compatibility", "headerFilter"],
  SelectedFilter: ["search-compatibility", "headerFilterSelected"],
  Navigation: ["tag", "tagToolbar"],
  NavigationButton: ["tag", "tagToolbarButton"],
  NavigationSelected: ["tag", "tagToolbarButtonActive"],
  NavigationTitle: ["tag", "tagToolbarTitle"],
  NavigationIcon: ["tag", "tagToolbarTitleIcon"],
  PickerTrigger: ["tag", "tagPickerTrigger"],
  Batch: ["tag", "tagBatchToolbar"],
  BatchSelect: ["tag", "tagBatchSelect"],
  BatchCount: ["tag", "tagBatchCount"],
  BatchAction: ["tag", "tagBatchDelete"],
  Clear: ["tag", "tagSearchClear"],
  ClearIcon: ["tag", "tagSearchClearIcon"],
};
const dialogParts = {
  Confirmation: ["modal", "confirm"],
  ConfirmationBackdrop: ["modal", "confirmBackdrop"],
  ConfirmationTitle: ["modal", "confirmTitle"],
  ConfirmationMessage: ["modal", "confirmMessage"],
  Cancel: ["modal", "confirmCancel"],
  Primary: ["modal", "confirmPrimary"],
  Editor: ["modal", "tag"],
  EditorBackdrop: ["modal", "tagBackdrop"],
  EditorTitle: ["modal", "tagTitle"],
  Heading: ["modal", "tagHeading"],
  Close: ["modal", "tagClose"],
  CloseIcon: ["modal", "tagCloseIcon"],
  Field: ["modal", "tagField"],
  FieldLabel: ["modal", "tagFieldLabel"],
  Input: ["modal", "tagInput"],
  Prompt: ["modal", "tagConfirmMessage"],
  PromptActions: ["modal", "tagConfirmActions"],
  PromptCancel: ["modal", "tagConfirmCancel"],
  PromptPrimary: ["modal", "tagConfirmPrimary"],
};
const scrolldialogParts = {
  Backdrop: ["backup", "backupBackdrop"],
  Panel: ["backup", "backupDialog"],
  Title: ["backup", "backupTitle"],
  Field: ["backup", "backupField"],
  Label: ["backup", "backupLabel"],
  Choices: ["backup", "backupChoices"],
  Choice: ["backup", "backupChoice"],
  ChoiceSelected: ["backup", "backupChoiceSelected"],
  ChoiceHover: ["backup", "backupChoiceHover"],
  ChoiceSelectedHover: ["backup", "backupChoiceSelectedHover"],
  Radio: ["backup", "backupRadio"],
  RadioChecked: ["backup", "backupRadioChecked"],
  Input: ["backup", "backupInput"],
  InputFocus: ["backup", "backupInputFocus"],
  PathRow: ["backup", "backupPathRow"],
  Browse: ["backup", "backupBrowse"],
  BrowseHover: ["backup", "backupBrowseHover"],
  Actions: ["backup", "backupActions"],
  Cancel: ["backup", "backupCancel"],
  CancelHover: ["backup", "backupCancelHover"],
  Submit: ["backup", "backupSubmit"],
  SubmitHover: ["backup", "backupSubmitHover"],
  SubmitDisabled: ["backup", "backupSubmitDisabled"],
  Preview: ["backup", "backupPreview"],
  PreviewRow: ["backup", "backupPreviewRow"],
  Check: ["backup", "backupReplaceConfirmation"],
  CheckSelected: ["backup", "backupReplaceConfirmationChecked"],
  Mark: ["backup", "backupReplaceMark"],
  MarkChecked: ["backup", "backupReplaceMarkChecked"],
  MarkHover: ["backup", "backupReplaceMarkHover"],
  Error: ["backup", "backupError"],
};
const charactersParts = {
  Tabs: ["character", "emojiTabs"],
  Tab: ["character", "emojiTab"],
  TabActive: ["character", "emojiTabActive"],
  Content: ["character", "emojiContent"],
  Group: ["character", "emojiGroup"],
  GroupTitle: ["character", "emojiGroupTitle"],
  Grid: ["character", "emojiGrid"],
  Tile: ["character", "emojiTile"],
  TileHover: ["character", "emojiTileHover"],
  TilePressed: ["character", "emojiTilePressed"],
  AddTile: ["character", "emojiAddTile"],
  AddTileHover: ["character", "emojiAddTileHover"],
  FavoriteTile: ["character", "emojiFavoriteTile"],
  FavoriteRemove: ["character", "emojiFavoriteRemove"],
  FavoriteFrame: ["character", "emojiFavoriteFrame"],
  FavoriteGrid: ["character", "emojiFavoriteGrid"],
  FavoriteTip: ["character", "emojiFavoriteTip"],
  FavoriteEmpty: ["character", "emojiFavoriteEmpty"],
  FavoriteEmptyTitle: ["character", "emojiFavoriteEmptyTitle"],
  FavoriteEmptyHint: ["character", "emojiFavoriteEmptyHint"],
  FavoriteDrop: ["character", "emojiFavoriteDrop"],
};
const inputsParts = {
  Select: ["select", "select"],
  Indicator: ["select", "selectIndicator"],
  Hover: ["select", "selectHover"],
  Focus: ["select", "selectFocus"],
  Disabled: ["select", "selectDisabled"],
  Menu: ["select", "selectMenu"],
  MenuList: ["select", "selectMenuList"],
  Option: ["select", "selectOption"],
  Selected: ["select", "selectSelected"],
  OptionDisabled: ["select", "selectOptionDisabled"],
  Query: ["select", "selectSearchQuery"],
  OptionFocused: ["select", "selectOptionFocused"],
  SliderFocus: ["support", "settingsRangeFocus"],
  SliderTrack: ["support", "settingsRangeTrack"],
  SliderThumb: ["support", "settingsRangeThumb"],
  SliderFill: ["support", "settingsRangeFill"],
};
const feedbackParts = {
  Progress: ["feedback", "progress"],
  ProgressMessage: ["feedback", "progressMessage"],
  ProgressLabel: ["feedback", "progressLabel"],
  ProgressTrack: ["feedback", "progressTrack"],
  ProgressFill: ["feedback", "progressFill"],
  ProgressError: ["feedback", "progressError"],
  ProgressClose: ["feedback", "progressClose"],
  ProgressDone: ["feedback", "progressDone"],
  ProgressStatus: ["feedback", "progressStatus"],
  Toast: ["feedback", "toast"],
};
const searchtoolsParts = {
  Filter: ["search-compatibility", "filter"],
  FilterSelected: ["search-compatibility", "filterSelected"],
  FilterAction: ["search-compatibility", "filterAction"],
  SearchInput: ["search-compatibility", "searchInput"],
  SearchIcon: ["search-compatibility", "searchIcon"],
  SearchModes: ["search-compatibility", "searchModes"],
  SearchMode: ["search-compatibility", "searchMode"],
  SearchModeSelected: ["search-compatibility", "searchModeSelected"],
  SearchModeIcon: ["search-compatibility", "searchModeIcon"],
  SearchModeLabel: ["search-compatibility", "searchModeLabel"],
  SearchSpinner: ["search-compatibility", "searchSpinner"],
  SearchError: ["search-compatibility", "searchError"],
  SearchCount: ["search-compatibility", "searchCount"],
  SearchClear: ["search-compatibility", "searchClear"],
  Match: ["search-compatibility", "match"],
  History: ["search-compatibility", "history"],
  HistoryItem: ["search-compatibility", "historyItem"],
  HistoryIcon: ["search-compatibility", "historyIcon"],
  HistoryEmpty: ["search-compatibility", "historyEmpty"],
};
const viewerParts = {
  Panel: ["preview", "previewToolbar"],
  Title: ["preview", "previewToolbarTitle"],
  Button: ["preview", "previewToolbarButton"],
  ButtonHover: ["preview", "previewToolbarButtonHover"],
  Selected: ["preview", "previewToolbarActive"],
  SelectedHover: ["preview", "previewToolbarActiveHover"],
  Actual: ["preview", "previewToolbarActual"],
  ActualHover: ["preview", "previewToolbarActualHover"],
  Track: ["preview", "previewOpacityTrack"],
  Thumb: ["preview", "previewOpacityThumb"],
  Frame: ["preview", "frame"],
};
const cardParts = {
  Filename: ["media", "attachmentName"],
  CompactFilename: ["media", "attachmentNameCompact"],
  FileIcon: ["media", "attachmentIcon"],
  Frame: ["card", "historyCard"],
  Selected: ["card", "historyCardSelected"],
  Hover: ["card", "historyCardHover"],
  Pressed: ["card", "historyCardPressed"],
  Compact: ["card", "historyCardCompact"],
  CompactHover: ["card", "historyCardCompactHover"],
  CompactPressed: ["card", "historyCardCompactPressed"],
  Badges: ["card-actions", "historyTags"],
  Badge: ["card-actions", "historyTag"],
  CompactBadges: ["card-actions", "historyTagsCompact"],
  CompactBadge: ["card-actions", "historyTagCompact"],
  Meta: ["history-details", "historyMeta"],
  CompactMeta: ["history-details", "historyMetaCompact"],
  Heading: ["history-details", "historySource"],
  Detail: ["history-details", "historyTime"],
  Content: ["history-details", "historyContent"],
  CompactContent: ["history-details", "historyContentCompact"],
  Muted: ["history-details", "historyConcealed"],
  Marker: ["history-details", "historyCompactPin"],
  Placeholder: ["history-details", "historyPreviewPlaceholder"],
  Rich: ["history-details", "historyRichContent"],
  CompactRich: ["history-details", "historyRichContentCompact"],
  Code: ["history-details", "historyCode"],
  Positive: ["history-details", "historyOCRBadgeDone"],
  Pending: ["history-details", "historyOCRBadgeProcessing"],
  Negative: ["history-details", "historyOCRBadgeFailed"],
  Neutral: ["history-details", "historyOCRBadgeUnsupported"],
  Section: ["history-details", "historyOCRSection"],
  Trigger: ["history-details", "historyOCRButton"],
  Body: ["history-details", "historyOCRContent"],
  Inset: ["tag", "tagHistoryEntry"],
  Check: ["tag", "tagHistorySelection"],
  Checked: ["tag", "tagHistorySelectionChecked"],
  PlainMeta: ["tag", "historyMetaWithoutActions"],
  Highlight: ["search-compatibility", "mark"],
  Image: ["media", "attachmentImage"],
  ImageLoading: ["media", "attachmentImagePending"],
  ImageMissing: ["media", "attachmentImageMissing"],
  ImageUnavailable: ["media", "attachmentImageUnavailable"],
  CompactImage: ["media", "attachmentImageCompact"],
  CompactImageLoading: ["media", "attachmentImageCompactPending"],
  CompactImageMissing: ["media", "attachmentImageCompactMissing"],
  CompactImageUnavailable: ["media", "attachmentImageCompactUnavailable"],
};
const querySlots = {
  Query: "header",
  PanelQuery: "character",
  ContentQuery: "tagSearch",
  RailQuery: "tagRailSearch",
  PopupQuery: "tagPickerSearch",
};

// Each widget is emitted once, even when its author source also supplies
// the optional CSS adapter. Reject accidental ownership overlaps.
function takeParts(id, mode, parts) {
  const result = {};
  for (const [part, [family, name]] of Object.entries(parts)) {
    const source = widgetSources[family][id][mode];
    if (!source[name]) throw new Error("Missing widget " + [id, mode, name].join("/"));
    result[part] = source[name];
    delete source[name];
  }
  return result;
}

const forms = {};
const dialogStyles = {};
const scrolldialogStyles = {};
const charactersStyles = {};
const inputsStyles = {};
const feedbackStyles = {};
const searchtoolsStyles = {};
const viewers = {};
const cards = {};
const toolbars = {};
for (const id of recipes.keys()) {
  forms[id] = {};
  dialogStyles[id] = {};
  scrolldialogStyles[id] = {};
  charactersStyles[id] = {};
  inputsStyles[id] = {};
  feedbackStyles[id] = {};
  searchtoolsStyles[id] = {};
  viewers[id] = {};
  cards[id] = {};
  toolbars[id] = {};
  for (const mode of ["light", "dark"]) {
    const TransitionMs = palette[id][mode].TransitionMs;
    const { colors } = recipes.get(id).modes[mode];
    const Status = Object.fromEntries(["PositiveText", "PositiveBackground", "PositiveIndicator", "NeutralText", "NeutralBackground"]
      .map(part => [part, colors["status" + part]]));
    if (Object.values(Status).some(value => !/^#[0-9a-f]{6}$/.test(value))) throw new Error("Missing opaque status role for " + id + "/" + mode);
    forms[id][mode] = { TransitionMs, Status, ...takeParts(id, mode, formParts) };
    dialogStyles[id][mode] = { TransitionMs, ...takeParts(id, mode, dialogParts) };
    scrolldialogStyles[id][mode] = { TransitionMs, ...takeParts(id, mode, scrolldialogParts) };
    charactersStyles[id][mode] = { TransitionMs, ...takeParts(id, mode, charactersParts) };
    inputsStyles[id][mode] = { TransitionMs, ...takeParts(id, mode, inputsParts) };
    feedbackStyles[id][mode] = { TransitionMs, ...takeParts(id, mode, feedbackParts) };
    searchtoolsStyles[id][mode] = { TransitionMs, ...takeParts(id, mode, searchtoolsParts) };
    const viewer = { TransitionMs, ...takeParts(id, mode, viewerParts) };
    viewer.Frame.BackdropTintPower = palette[id][mode].SystemBackdropTintPower ?? 0;
    viewers[id][mode] = viewer;
    cards[id][mode] = { TransitionMs, ...takeParts(id, mode, cardParts) };
    const toolbar = { TransitionMs, ...takeParts(id, mode, toolbarParts) };
    for (const [part, prefix] of Object.entries(querySlots)) {
      toolbar[part] = takeParts(id, mode, {
        Field: ["search", prefix + "Input"],
        Placeholder: ["search", prefix + "InputPlaceholder"],
        Icon: ["search", prefix + "InputIcon"],
      });
    }
    toolbars[id][mode] = toolbar;
  }
}
writeNativeAppearance("internal/dialogappearance/appearance.json", dialogStyles);
writeNativeAppearance("internal/scrolldialogappearance/appearance.json", scrolldialogStyles);
writeNativeAppearance("internal/charactersappearance/appearance.json", charactersStyles);
writeNativeAppearance("internal/inputsappearance/appearance.json", inputsStyles);
writeNativeAppearance("internal/feedbackappearance/appearance.json", feedbackStyles);
writeNativeAppearance("internal/searchtoolsappearance/appearance.json", searchtoolsStyles);
writeNativeAppearance("internal/viewerappearance/appearance.json", viewers);
writeNativeAppearance("internal/cardappearance/appearance.json", cards);
writeNativeAppearance("internal/toolbarappearance/appearance.json", toolbars);
for (const [family, data] of Object.entries(widgetSources)) {
  for (const modes of Object.values(data)) {
    for (const parts of Object.values(modes)) {
      if (Object.keys(parts).length) throw new Error("Unassigned " + family + " paint");
    }
  }
}
writeNativeAppearance("internal/formappearance/appearance.json", forms);
