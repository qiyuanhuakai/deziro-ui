// Package presets provides the eight built-in MyGo themes. See LICENSE.md for file licenses.
package presets

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/csscompat"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/desktop"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/cardactionsappearance"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/cardappearance"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/charactersappearance"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/dialogappearance"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/feedbackappearance"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/fieldappearance"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/formappearance"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/inputsappearance"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/menuappearance"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/scrolldialogappearance"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/searchtoolsappearance"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/tagsuggestionsappearance"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/toolbarappearance"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/viewerappearance"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/recipes/native"
)

//go:embed builtin-presets.json
var paletteJSON []byte

type palette struct {
	theme.Tokens
	SurfaceTint             string
	SystemBackdropTintPower float64
}

var palettes = decode[palette](paletteJSON)

// Only CSS selectors and pre-migration consumers need a name-indexed view.
var compatibilityCatalog = sync.OnceValue(builtinWidgets)

func builtinWidgets() map[string]map[string]map[string]theme.WidgetStyle {
	catalog := make(map[string]map[string]map[string]theme.WidgetStyle, len(palettes))
	for name, palettesByMode := range palettes {
		modes := make(map[string]map[string]theme.WidgetStyle, len(palettesByMode))
		for mode := range palettesByMode {
			modes[mode] = make(map[string]theme.WidgetStyle)
		}
		catalog[name] = modes
	}
	add := func(name, mode string, styles map[string]theme.WidgetStyle) {
		builtin := catalog[name][mode]
		if builtin == nil {
			panic(fmt.Errorf("missing widget catalog for theme %s/%s", name, mode))
		}
		for key, style := range styles {
			if _, exists := builtin[key]; exists {
				panic(fmt.Errorf("duplicate %s appearance for theme %s/%s", key, name, mode))
			}
			builtin[key] = style
		}
	}
	for name, modes := range dialogappearance.Catalog() {
		for mode, look := range modes {
			add(name, mode, map[string]theme.WidgetStyle{
				"confirm":           look.Confirmation,
				"confirmBackdrop":   look.ConfirmationBackdrop,
				"confirmTitle":      look.ConfirmationTitle,
				"confirmMessage":    look.ConfirmationMessage,
				"confirmCancel":     look.Cancel,
				"confirmPrimary":    look.Primary,
				"tag":               look.Editor,
				"tagBackdrop":       look.EditorBackdrop,
				"tagTitle":          look.EditorTitle,
				"tagHeading":        look.Heading,
				"tagClose":          look.Close,
				"tagCloseIcon":      look.CloseIcon,
				"tagField":          look.Field,
				"tagFieldLabel":     look.FieldLabel,
				"tagInput":          look.Input,
				"tagConfirmMessage": look.Prompt,
				"tagConfirmActions": look.PromptActions,
				"tagConfirmCancel":  look.PromptCancel,
				"tagConfirmPrimary": look.PromptPrimary,
			})
		}
	}
	for name, modes := range scrolldialogappearance.Catalog() {
		for mode, look := range modes {
			add(name, mode, map[string]theme.WidgetStyle{
				"backupBackdrop":                   look.Backdrop,
				"backupDialog":                     look.Panel,
				"backupTitle":                      look.Title,
				"backupField":                      look.Field,
				"backupLabel":                      look.Label,
				"backupChoices":                    look.Choices,
				"backupChoice":                     look.Choice,
				"backupChoiceSelected":             look.ChoiceSelected,
				"backupChoiceHover":                look.ChoiceHover,
				"backupChoiceSelectedHover":        look.ChoiceSelectedHover,
				"backupRadio":                      look.Radio,
				"backupRadioChecked":               look.RadioChecked,
				"backupInput":                      look.Input,
				"backupInputFocus":                 look.InputFocus,
				"backupPathRow":                    look.PathRow,
				"backupBrowse":                     look.Browse,
				"backupBrowseHover":                look.BrowseHover,
				"backupActions":                    look.Actions,
				"backupCancel":                     look.Cancel,
				"backupCancelHover":                look.CancelHover,
				"backupSubmit":                     look.Submit,
				"backupSubmitHover":                look.SubmitHover,
				"backupSubmitDisabled":             look.SubmitDisabled,
				"backupPreview":                    look.Preview,
				"backupPreviewRow":                 look.PreviewRow,
				"backupReplaceConfirmation":        look.Check,
				"backupReplaceConfirmationChecked": look.CheckSelected,
				"backupReplaceMark":                look.Mark,
				"backupReplaceMarkChecked":         look.MarkChecked,
				"backupReplaceMarkHover":           look.MarkHover,
				"backupError":                      look.Error,
			})
		}
	}
	for name, modes := range charactersappearance.Catalog() {
		for mode, look := range modes {
			add(name, mode, map[string]theme.WidgetStyle{
				"emojiTabs":               look.Tabs,
				"emojiTab":                look.Tab,
				"emojiTabActive":          look.TabActive,
				"emojiContent":            look.Content,
				"emojiGroup":              look.Group,
				"emojiGroupTitle":         look.GroupTitle,
				"emojiGrid":               look.Grid,
				"emojiTile":               look.Tile,
				"emojiTileHover":          *look.TileHover,
				"emojiTilePressed":        *look.TilePressed,
				"emojiAddTile":            look.AddTile,
				"emojiAddTileHover":       look.AddTileHover,
				"emojiFavoriteTile":       look.FavoriteTile,
				"emojiFavoriteRemove":     look.FavoriteRemove,
				"emojiFavoriteFrame":      look.FavoriteFrame,
				"emojiFavoriteGrid":       look.FavoriteGrid,
				"emojiFavoriteTip":        look.FavoriteTip,
				"emojiFavoriteEmpty":      look.FavoriteEmpty,
				"emojiFavoriteEmptyTitle": look.FavoriteEmptyTitle,
				"emojiFavoriteEmptyHint":  look.FavoriteEmptyHint,
				"emojiFavoriteDrop":       look.FavoriteDrop,
			})
		}
	}
	for name, modes := range inputsappearance.Catalog() {
		for mode, look := range modes {
			add(name, mode, map[string]theme.WidgetStyle{
				"select":               look.Select,
				"selectIndicator":      look.Indicator,
				"selectHover":          look.Hover,
				"selectFocus":          look.Focus,
				"selectDisabled":       look.Disabled,
				"selectMenu":           look.Menu,
				"selectMenuList":       look.MenuList,
				"selectOption":         look.Option,
				"selectSelected":       look.Selected,
				"selectOptionDisabled": look.OptionDisabled,
				"selectSearchQuery":    look.Query,
				"selectOptionFocused":  look.OptionFocused,
				"settingsRangeFocus":   look.SliderFocus,
				"settingsRangeTrack":   look.SliderTrack,
				"settingsRangeThumb":   look.SliderThumb,
				"settingsRangeFill":    look.SliderFill,
			})
		}
	}
	for name, modes := range feedbackappearance.Catalog() {
		for mode, look := range modes {
			add(name, mode, map[string]theme.WidgetStyle{
				"progress":        look.Progress,
				"progressMessage": look.ProgressMessage,
				"progressLabel":   look.ProgressLabel,
				"progressTrack":   look.ProgressTrack,
				"progressFill":    look.ProgressFill,
				"progressError":   look.ProgressError,
				"progressClose":   look.ProgressClose,
				"progressDone":    look.ProgressDone,
				"progressStatus":  look.ProgressStatus,
				"toast":           look.Toast,
			})
		}
	}
	for name, modes := range searchtoolsappearance.Catalog() {
		for mode, look := range modes {
			add(name, mode, map[string]theme.WidgetStyle{
				"filter":             look.Filter,
				"filterSelected":     look.FilterSelected,
				"filterAction":       look.FilterAction,
				"searchInput":        look.SearchInput,
				"searchIcon":         look.SearchIcon,
				"searchModes":        look.SearchModes,
				"searchMode":         look.SearchMode,
				"searchModeSelected": look.SearchModeSelected,
				"searchModeIcon":     look.SearchModeIcon,
				"searchModeLabel":    look.SearchModeLabel,
				"searchSpinner":      look.SearchSpinner,
				"searchError":        look.SearchError,
				"searchCount":        look.SearchCount,
				"searchClear":        look.SearchClear,
				"match":              look.Match,
				"history":            look.History,
				"historyItem":        look.HistoryItem,
				"historyIcon":        look.HistoryIcon,
				"historyEmpty":       look.HistoryEmpty,
			})
		}
	}
	for name, modes := range viewerappearance.Catalog() {
		for mode, viewer := range modes {
			add(name, mode, map[string]theme.WidgetStyle{
				"previewToolbar":            viewer.Panel,
				"previewToolbarTitle":       viewer.Title,
				"previewToolbarButton":      viewer.Button,
				"previewToolbarButtonHover": *viewer.ButtonHover,
				"previewToolbarActive":      viewer.Selected,
				"previewToolbarActiveHover": *viewer.SelectedHover,
				"previewToolbarActual":      viewer.Actual,
				"previewToolbarActualHover": *viewer.ActualHover,
				"previewOpacityTrack":       viewer.Track,
				"previewOpacityThumb":       viewer.Thumb,
			})
		}
	}
	for name, modes := range cardappearance.Catalog() {
		for mode, card := range modes {
			add(name, mode, map[string]theme.WidgetStyle{
				"attachmentName":                    card.Filename,
				"attachmentNameCompact":             card.CompactFilename,
				"attachmentIcon":                    card.FileIcon,
				"historyCard":                       card.Frame,
				"historyCardSelected":               card.Selected,
				"historyCardHover":                  *card.Hover,
				"historyCardPressed":                *card.Pressed,
				"historyCardCompact":                card.Compact,
				"historyCardCompactHover":           *card.CompactHover,
				"historyCardCompactPressed":         *card.CompactPressed,
				"historyTags":                       card.Badges,
				"historyTag":                        card.Badge,
				"historyTagsCompact":                card.CompactBadges,
				"historyTagCompact":                 card.CompactBadge,
				"historyMeta":                       card.Meta,
				"historyMetaCompact":                card.CompactMeta,
				"historySource":                     card.Heading,
				"historyTime":                       card.Detail,
				"historyContent":                    card.Content,
				"historyContentCompact":             card.CompactContent,
				"historyConcealed":                  card.Muted,
				"historyCompactPin":                 card.Marker,
				"historyPreviewPlaceholder":         card.Placeholder,
				"historyRichContent":                card.Rich,
				"historyRichContentCompact":         card.CompactRich,
				"historyCode":                       card.Code,
				"historyOCRBadgeDone":               card.Positive,
				"historyOCRBadgeProcessing":         card.Pending,
				"historyOCRBadgeFailed":             card.Negative,
				"historyOCRBadgeUnsupported":        card.Neutral,
				"historyOCRSection":                 card.Section,
				"historyOCRButton":                  card.Trigger,
				"historyOCRContent":                 card.Body,
				"tagHistoryEntry":                   card.Inset,
				"tagHistorySelection":               card.Check,
				"tagHistorySelectionChecked":        card.Checked,
				"historyMetaWithoutActions":         *card.PlainMeta,
				"mark":                              card.Highlight,
				"attachmentImage":                   card.Image,
				"attachmentImagePending":            card.ImageLoading,
				"attachmentImageMissing":            card.ImageMissing,
				"attachmentImageUnavailable":        card.ImageUnavailable,
				"attachmentImageCompact":            card.CompactImage,
				"attachmentImageCompactPending":     card.CompactImageLoading,
				"attachmentImageCompactMissing":     card.CompactImageMissing,
				"attachmentImageCompactUnavailable": card.CompactImageUnavailable,
			})
		}
	}
	for name, modes := range toolbarappearance.Catalog() {
		for mode, toolbar := range modes {
			styles := map[string]theme.WidgetStyle{
				"header":                          toolbar.Frame,
				"headerTop":                       toolbar.Row,
				"tagToolbar":                      toolbar.Navigation,
				"tagToolbarButton":                toolbar.NavigationButton,
				"tagToolbarButtonActive":          toolbar.NavigationSelected,
				"tagToolbarTitle":                 toolbar.NavigationTitle,
				"tagToolbarTitleIcon":             toolbar.NavigationIcon,
				"tagPickerTrigger":                toolbar.PickerTrigger,
				"tagBatchToolbar":                 toolbar.Batch,
				"tagBatchSelect":                  toolbar.BatchSelect,
				"tagBatchCount":                   toolbar.BatchCount,
				"tagBatchDelete":                  toolbar.BatchAction,
				"headerTitle":                     toolbar.Title,
				"headerButton":                    toolbar.Button,
				"headerButtonActive":              toolbar.Selected,
				"windowContent":                   toolbar.Panel,
				"scrollToTop":                     toolbar.Jump,
				"scrollToTopHover":                toolbar.JumpHover,
				"headerSearch":                    toolbar.Search,
				"headerFilters":                   toolbar.Filters,
				"headerFilter":                    toolbar.Filter,
				"headerFilterSelected":            toolbar.SelectedFilter,
				"tagSearchClear":                  toolbar.Clear,
				"tagSearchClearIcon":              toolbar.ClearIcon,
				"headerInput":                     toolbar.Query.Field,
				"headerInputPlaceholder":          toolbar.Query.Placeholder,
				"headerInputIcon":                 toolbar.Query.Icon,
				"characterInput":                  toolbar.PanelQuery.Field,
				"characterInputPlaceholder":       toolbar.PanelQuery.Placeholder,
				"characterInputIcon":              toolbar.PanelQuery.Icon,
				"tagSearchInput":                  toolbar.ContentQuery.Field,
				"tagSearchInputPlaceholder":       toolbar.ContentQuery.Placeholder,
				"tagSearchInputIcon":              toolbar.ContentQuery.Icon,
				"tagRailSearchInput":              toolbar.RailQuery.Field,
				"tagRailSearchInputPlaceholder":   toolbar.RailQuery.Placeholder,
				"tagRailSearchInputIcon":          toolbar.RailQuery.Icon,
				"tagPickerSearchInput":            toolbar.PopupQuery.Field,
				"tagPickerSearchInputPlaceholder": toolbar.PopupQuery.Placeholder,
				"tagPickerSearchInputIcon":        toolbar.PopupQuery.Icon,
			}
			if toolbar.Hover != nil {
				styles["headerButtonHover"] = *toolbar.Hover
			}
			if toolbar.Pressed != nil {
				styles["headerButtonPressed"] = *toolbar.Pressed
			}
			if toolbar.SelectedHover != nil {
				styles["headerButtonActiveHover"] = *toolbar.SelectedHover
			}
			if toolbar.SelectedPressed != nil {
				styles["headerButtonActivePressed"] = *toolbar.SelectedPressed
			}
			add(name, mode, styles)
		}
	}
	for name, modes := range formappearance.Catalog() {
		for mode, form := range modes {
			add(name, mode, map[string]theme.WidgetStyle{
				"settingsDataBlock":           form.Readout,
				"settingsDataHeader":          form.ReadoutHeading,
				"settingsDataLabel":           form.ReadoutLabel,
				"settingsDataPath":            form.Value,
				"settingsDataPathHover":       form.ValueHover,
				"settingsDataActions":         form.ActionRow,
				"settingsDataAction":          form.Action,
				"settingsDataActionHover":     form.ActionHover,
				"settingsRemove":              form.Remove,
				"settingsRemoveIcon":          form.RemoveIcon,
				"settingsFooterCard":          form.FooterButton,
				"settingsFooterCardHover":     *form.FooterButtonHover,
				"settingsFooterVersion":       form.Caption,
				"settingsFooterLink":          form.FooterLink,
				"settingsFooterLinkHover":     *form.FooterLinkHover,
				"disclosure":                  form.Disclosure,
				"disclosureChevron":           form.DisclosureIcon,
				"updateAction":                form.Command,
				"updateActionHover":           form.CommandHover,
				"updateActionDisabled":        form.CommandDisabled,
				"hotkeyEditor":                form.ShortcutEditor,
				"hotkeyEditorHeader":          form.ShortcutHeader,
				"hotkeyRemove":                form.ShortcutRemove,
				"hotkeyRow":                   form.ShortcutRow,
				"hotkeyGroup":                 form.ShortcutGroup,
				"hotkeyCap":                   form.Keycap,
				"hotkeyCapRecording":          form.RecordingKeycap,
				"hotkeyError":                 form.ShortcutError,
				"privacyRulesHeading":         form.ListHeading,
				"privacyRulesHeadingLabel":    form.ListHeadingLabel,
				"privacyRuleAction":           form.InlineAction,
				"privacyRuleCancel":           form.InlineCancel,
				"privacyRuleCard":             form.InformationCard,
				"privacyRuleTitle":            form.InformationTitle,
				"privacyRuleSource":           form.InformationDetail,
				"privacyRuleScope":            form.InformationBody,
				"privacySourceExclusion":      form.TextArea,
				"privacySourceExclusionFocus": form.TextAreaFocus,
				"privacyPatternsContainer":    form.Indent,
				"privacyPatternsField":        form.IndentedArea,
				"privacyPatternsFieldFocus":   form.IndentedAreaFocus,
				"privacyDetectionOptions":     form.SwitchGroup,
				"privacyDetectionOption":      form.SwitchItem,
				"privacyDetectionLabel":       form.SwitchLabel,
				"updateVersion":               form.PairLabel,
				"updateVersionValue":          form.PairValue,
				"updateProgressText":          form.ProgressText,
				"updateProgressTrack":         form.ProgressTrack,
				"updateProgressFill":          form.ProgressFill,
				"updateProgressVerified":      form.ProgressNote,
				"updateActions":               form.Commands,
				"settingsChoiceCards":         form.Cards,
				"settingsChoiceCard":          form.Card,
				"settingsChoiceCardHover":     form.CardHover,
				"settingsChoiceCardActive":    form.SelectedCard,
				"settingsSegments":            form.Segments,
				"settingsSegment":             form.Segment,
				"settingsSegmentHover":        form.SegmentHover,
				"settingsSegmentActive":       form.SelectedSegment,
				"settingsSwitch":              form.Switch,
				"settingsSwitchDisabled":      form.SwitchDisabled,
				"settingsSwitchTrack":         form.Track,
				"settingsSwitchTrackOn":       form.TrackOn,
				"settingsSwitchThumb":         form.Thumb,
				"settingsSwitchThumbOn":       form.ThumbOn,
				"settingsSwitchLeft":          form.Left,
				"settingsSwitchLeftOn":        form.LeftOn,
				"settingsSwitchRight":         form.Right,
				"settingsSwitchRightOn":       form.RightOn,
				"settingsGroup":               form.Frame,
				"settingsGroupOpen":           form.ExpandedFrame,
				"settingsGroupHeader":         form.Heading,
				"settingsGroupHeaderOpen":     form.ExpandedHeading,
				"settingsGroupChevron":        form.Chevron,
				"settingsGroupContent":        form.Body,
				"settingsLabel":               form.Label,
				"settingsToggleRow":           form.Row,
				"settingsFieldHelpText":       form.Description,
				"settingsRail":                form.Rail,
				"settingsRailItem":            form.RailItem,
				"settingsRailActive":          form.SelectedRailItem,
				"help":                        form.HelpButton,
				"helpActive":                  form.HelpHover,
				"helpText":                    form.HelpText,
			})
		}
	}
	for name, modes := range fieldappearance.Catalog() {
		for mode, fields := range modes {
			add(name, mode, map[string]theme.WidgetStyle{
				"textField": fields.TextField, "textFieldFocus": fields.TextFieldFocus,
				"numberField": fields.NumberField, "numberFieldFocus": fields.NumberFieldFocus,
			})
		}
	}
	for name, modes := range menuappearance.Catalog() {
		for mode, menu := range modes {
			add(name, mode, map[string]theme.WidgetStyle{
				"contextMenu": menu.ContextMenu, "contextMenuItem": menu.ContextMenuItem,
				"contextMenuItemActive": menu.ContextMenuItemActive, "contextSubmenu": menu.ContextSubmenu,
				"contextSubmenuItem": menu.ContextSubmenuItem, "contextSubmenuItemActive": menu.ContextSubmenuItemActive,
			})
		}
	}
	for name, modes := range tagsuggestionsappearance.Catalog() {
		for mode, popup := range modes {
			add(name, mode, map[string]theme.WidgetStyle{
				"tagSuggestions": popup.TagSuggestions, "tagSuggestionHeading": popup.TagSuggestionHeading,
				"tagSuggestionCount": popup.TagSuggestionCount, "tagSuggestionRow": popup.TagSuggestionRow,
				"tagSuggestionOption": popup.TagSuggestionOption, "tagSuggestionOptionActive": popup.TagSuggestionOptionActive,
				"tagSuggestionDot": popup.TagSuggestionDot, "tagSuggestionStatus": popup.TagSuggestionStatus,
				"tagSuggestionRetry": popup.TagSuggestionRetry,
			})
		}
	}
	for name, modes := range cardactionsappearance.Catalog() {
		for mode, card := range modes {
			add(name, mode, map[string]theme.WidgetStyle{
				"historyActions": card.HistoryActions, "historyActionIcon": card.HistoryActionIcon,
				"historyAction": card.HistoryAction, "historyActionHover": card.HistoryActionHover, "historyActionPressed": card.HistoryActionPressed,
				"historyActionActive": card.HistoryActionActive, "historyActionActiveHover": card.HistoryActionActiveHover,
				"historyActionActivePressed": card.HistoryActionActivePressed,
				"historyActionsCompact":      card.HistoryActionsCompact, "historyActionCompactIcon": card.HistoryActionCompactIcon,
				"historyActionCompact": card.HistoryActionCompact, "historyActionCompactHover": card.HistoryActionCompactHover,
				"historyActionCompactPressed": card.HistoryActionCompactPressed, "historyActionCompactActive": card.HistoryActionCompactActive,
				"historyActionCompactActiveHover": card.HistoryActionCompactActiveHover, "historyActionCompactActivePressed": card.HistoryActionCompactActivePressed,
				"historyActionsCompactAnchor": card.HistoryActionsCompactAnchor,
			})
		}
	}
	return catalog
}

func decode[T any](data []byte) map[string]map[string]T {
	var result map[string]map[string]T
	if err := json.Unmarshal(data, &result); err != nil {
		panic(fmt.Errorf("invalid theme catalog: %w", err))
	}
	return result
}

type Preset struct {
	name     string
	mode     string
	colors   palette
	imported bool
	widgets  map[string]theme.WidgetStyle
}

// Select returns a built-in theme. The default theme and mode are mica and light.
func Select(name, mode string) Preset {
	if mode != "dark" {
		mode = "light"
	}
	if builtin, ok := native.Skin(name); ok {
		p, err := FromSkin(builtin, mode)
		if err != nil {
			panic(err)
		}
		p.name = name
		return p
	}
	if palettes[name] == nil {
		name = "mica"
	}
	return Preset{name: name, mode: mode, colors: palettes[name][mode]}
}

// FromSkin binds either an installed or an author-supplied skin to a
// window. The compatibility shell ID never selects the palette or tint.
func FromSkin(skin desktop.Skin, mode string) (Preset, error) {
	kit, err := skin.Kit(mode)
	if err != nil {
		return Preset{}, err
	}
	p := Preset{mode: mode, colors: palette{Tokens: kit.WindowTokens(theme.Select(mode))}}
	if skin.Material() != "opaque" {
		p.colors.SurfaceTint = p.colors.Background
		if skin.UsesWindowTint(mode) {
			if tint, ok := kit.PaletteColor("windowTint"); ok {
				p.colors.SurfaceTint = fmt.Sprintf("#%02x%02x%02x", tint[0], tint[1], tint[2])
			}
		}
		switch skin.Material() {
		case "acrylic":
			p.colors.SystemBackdropTintPower = 3
		case "mica":
			p.colors.SystemBackdropTintPower = 2
		}
	}
	return p, nil
}

func (p Preset) widgetCatalog() map[string]theme.WidgetStyle {
	if p.imported || p.name == "" {
		return p.widgets
	}
	return compatibilityCatalog()[p.name][p.mode]
}

// CSSStyles projects a saved stylesheet into the typed renderers.
// Built-in windows can use recipes/native directly.
func (p Preset) CSSStyles(host csscompat.Options) csscompat.Styles {
	if !p.imported {
		if builtin, ok := native.Skin(p.name); ok {
			styles, err := csscompat.FromSkin(builtin, p.mode, theme.Select(p.mode), host)
			if err != nil {
				panic(err) // Embedded skins are checked in both modes at load time.
			}
			return styles
		}
	}
	return csscompat.New(p.colors.Tokens, p.widgetCatalog(), host)
}

// Tokens returns the semantic palette for associated native windows.
func (p Preset) Tokens() theme.Tokens {
	tokens := p.colors.Tokens
	tokens.FontFamilies = slices.Clone(tokens.FontFamilies)
	return tokens
}

// SurfaceTint returns the outer window color for presets with adjustable shell opacity.
func (p Preset) SurfaceTint() string { return p.colors.SurfaceTint }

// WindowBackground resolves the shell tint at the given setting. Solid themes keep their background.
func (p Preset) WindowBackground(percent int) style.Color {
	return p.windowBackground(percent, false)
}

// SystemBackdropBackground paints the app tint above a Windows 11 material.
func (p Preset) SystemBackdropBackground(percent int) style.Color {
	return p.windowBackground(percent, true)
}

func (p Preset) windowBackground(percent int, systemBackdrop bool) style.Color {
	if tint := p.SurfaceTint(); tint != "" {
		alpha := float64(min(100, max(0, percent))) / 100
		if systemBackdrop && p.colors.SystemBackdropTintPower > 0 {
			alpha = math.Pow(alpha, p.colors.SystemBackdropTintPower)
		}
		return style.Hex(tint).Alpha(float32(alpha))
	}
	return style.Hex(p.colors.Background)
}
