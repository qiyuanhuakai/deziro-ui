package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

type HistoryCardOptions struct {
	Source  string
	Time    string
	Summary string
	// Placeholder describes an unavailable, loading or empty text preview.
	Placeholder string
	Selected    bool
	Compact     bool
	Concealed   bool
	First       bool
	Pinned      bool
	Actions     []HeaderAction
	Tags        []HistoryTag
	Match       string
	TextFont    string
	TextSize    float32
	TextRows    int
	TagSize     float32
	Rich        *HistoryRichText
	Body        func()
	OCRBadge    *HistoryOCRBadgeOptions
	OCRResult   *HistoryOCRResultOptions
	// MetaTrailing draws beside the timestamp in the normal card.
	MetaTrailing func()
	// Details draws after the body in both card sizes.
	Details func()
	// Media draws using the width remaining after the card's margins, frame and leading controls.
	Media    func(contentWidth float32)
	Width    float32
	Leading  func()
	Activate func()
	Reorder  *HistoryReorder

	FlushHorizontal bool
	ReadOnly        bool
}

type HistoryReorder = ItemCardReorder

type HistoryTag = ItemCardBadge

type HistoryCardMetaOptions struct {
	Source   string
	Time     string
	Pinned   bool
	Actions  []HeaderAction
	Reorder  *HistoryReorder
	OCR      *HistoryOCRBadgeOptions
	Trailing func()
}

func (k Kit) HistoryCard(c *ui.Context, options HistoryCardOptions) ui.Element {
	return k.ItemCard(c, k.historyItemCardOptions(c, options))
}

func (k Kit) historyItemCardOptions(c *ui.Context, options HistoryCardOptions) ItemCardOptions {
	trailing, details := options.MetaTrailing, options.Details
	if trailing == nil && options.OCRBadge != nil {
		trailing = func() { k.HistoryOCRBadge(c, *options.OCRBadge) }
	}
	if details == nil && options.OCRResult != nil {
		details = func() { k.HistoryOCRResult(c, *options.OCRResult) }
	}
	media, rich := options.Media, options.Rich
	if options.Body != nil {
		media = func(float32) { options.Body() }
	}
	if options.Concealed {
		rich = nil
	}
	return ItemCardOptions{
		Heading: options.Source, Detail: options.Time, Summary: options.Summary, Placeholder: options.Placeholder,
		Selected: options.Selected, Compact: options.Compact, Muted: options.Concealed, First: options.First, Marked: options.Pinned,
		Actions: options.Actions, Badges: options.Tags, Match: options.Match, TextFont: options.TextFont,
		TextSize: options.TextSize, TextRows: options.TextRows, BadgeSize: options.TagSize, Rich: rich,
		MetaTrailing: trailing, Details: details, Media: media, Width: options.Width,
		Leading: options.Leading, Activate: options.Activate, Reorder: options.Reorder,
		FlushHorizontal: options.FlushHorizontal, ReadOnly: options.ReadOnly,
	}
}

// HistoryCardTags draws the colored labels on a clipboard entry. In a compact
// card the labels are overlaid at the lower right and do not enlarge the card.
func (k Kit) HistoryCardTags(c *ui.Context, tags []HistoryTag, size float32, compact bool, cardWidth float32) ui.Element {
	return k.ItemCardBadges(c, tags, size, compact, cardWidth)
}

func (k Kit) ItemCardBadges(c *ui.Context, tags []ItemCardBadge, size float32, compact bool, cardWidth float32) ui.Element {
	return k.Cards().ItemCardBadges(c, tags, size, compact, cardWidth)
}

// HistoryCardMeta renders the source label, available actions and timestamp.
func (k Kit) HistoryCardMeta(c *ui.Context, options HistoryCardMetaOptions) {
	trailing := options.Trailing
	if trailing == nil && options.OCR != nil {
		trailing = func() { k.HistoryOCRBadge(c, *options.OCR) }
	}
	k.ItemCardMeta(c, ItemCardMetaOptions{
		Heading: options.Source, Detail: options.Time, Marked: options.Pinned,
		Actions: options.Actions, Reorder: options.Reorder, Trailing: trailing,
	})
}

type ItemCardMetaOptions struct {
	Heading, Detail string
	Marked          bool
	Actions         []HeaderAction
	Reorder         *ItemCardReorder
	Trailing        func()
}

func (k Kit) ItemCardMeta(c *ui.Context, o ItemCardMetaOptions) {
	k.Cards().ItemCardMeta(c, patterns.ItemCardMetaOptions{Heading: o.Heading, Detail: o.Detail, Marked: o.Marked, Actions: k.cardCommands(c, o.Actions), Reorder: o.Reorder, Trailing: o.Trailing})
}
