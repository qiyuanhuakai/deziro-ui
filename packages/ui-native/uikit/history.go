package uikit

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/go-text/typesetting/segmenter"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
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

var historyGrip = icon("GripHorizontal")
var historyFileText = icon("FileText")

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

func (k Kit) itemCardText(c *ui.Context, options ItemCardOptions) {
	widget := "historyContent"
	if options.Compact {
		widget = "historyContentCompact"
	}
	content := k.style(widget)
	if options.TextSize > 0 {
		content.Size = options.TextSize
	}
	if options.TextFont != "" {
		content.Font = options.TextFont
	}
	minHeight := content.Size * content.MinHeightEm
	if options.Muted {
		concealed := k.style("historyConcealed")
		content.Size, content.Text, content.Padding, content.Font = concealed.Size, concealed.Text, concealed.Padding, concealed.Font
	}
	summary := strings.Join(strings.FieldsFunc(options.Summary, func(r rune) bool {
		switch r {
		case ' ', '\t', '\n', '\r', '\f':
			return true
		}
		return false
	}), " ")
	if summary == "" && options.Placeholder != "" && !options.Muted {
		placeholder := k.style("historyPreviewPlaceholder")
		placeholder.Size, placeholder.LineHeight = content.Size, content.LineHeight
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(placeholder.ColumnGap).
			Padding(content.Padding[:]...).MinHeight(minHeight).Children(func() {
			ui.Icon(c, historyFileText).Size(14, 14).TextColor(styleColor(placeholder.Text)).Shrink(0).PassThrough()
			text(c, options.Placeholder, placeholder).MinWidth(0).Wrap().Role(ui.RoleStatus).PassThrough()
		})
		return
	}
	wrap := historyTextCanWrap(summary)
	drawText := func() {
		var label ui.Element
		if spans := k.matchSpans(summary, options.Match); spans != nil {
			label = styledText(ui.RichText(c, spans...), content)
		} else {
			label = text(c, summary, content)
		}
		label.Padding(content.Padding[:]...).MinHeight(minHeight)
		if wrap {
			label.Wrap()
		} else {
			label.NoWrap().FillWidth().MinWidth(0)
		}
		maxLines := content.MaxLines
		if options.TextRows > 0 {
			maxLines = options.TextRows
		}
		label.MaxLines(maxLines)
		if content.MaxHeight > 0 {
			label.MaxHeight(content.MaxHeight).Clip()
		}
	}
	if wrap {
		drawText()
	} else {
		// Clip the painted glyphs of the child, including any overhang.
		ui.Box(c).FillWidth().MinWidth(0).ClipX().Children(drawText)
	}
}

// A single run with no Unicode line break opportunity clips horizontally in WebView.
func historyTextCanWrap(summary string) bool {
	var boundaries segmenter.Segmenter
	if err := boundaries.InitWithString(summary); err != nil {
		return true
	}
	lines := boundaries.LineIterator()
	return lines.Next() && lines.Next()
}

// HistoryCardTags draws the colored labels on a clipboard entry. In a compact
// card the labels are overlaid at the lower right and do not enlarge the card.
func (k Kit) HistoryCardTags(c *ui.Context, tags []HistoryTag, size float32, compact bool, cardWidth float32) ui.Element {
	return k.ItemCardBadges(c, tags, size, compact, cardWidth)
}

func (k Kit) ItemCardBadges(c *ui.Context, tags []ItemCardBadge, size float32, compact bool, cardWidth float32) ui.Element {
	group, chip := k.style("historyTags"), k.style("historyTag")
	if compact {
		group, chip = k.style("historyTagsCompact"), k.style("historyTagCompact")
	}
	if size > 0 {
		// The sampled size uses the default 10px preference. Keep the theme offset.
		chip.Size += size - 10
	}
	row := ui.Row(c).Gap(group.ColumnGap).Margin(group.MarginTop, 0, 0).Opacity(group.Opacity).PassThrough()
	if compact {
		row.Absolute().Right(group.Right).Bottom(group.Bottom).MaxWidth(max(0, cardWidth*group.MaxWidthPercent/100)).Clip()
	} else {
		row.FillWidth().Justify(ui.End).Wrap()
	}
	row.Children(func() {
		for _, tag := range tags {
			style := chip
			style.Fill = rgba(tag.Color)
			paint(text(c, tag.Name, style).SingleLine().MinHeight(style.MinHeight), style).Shrink(0).PassThrough()
		}
	})
	return row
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

func (k Kit) ItemCardMeta(c *ui.Context, options ItemCardMetaOptions) {
	meta := k.style("historyMeta")
	trailing := options.Trailing
	if len(options.Actions) == 0 && trailing == nil {
		if compactMeta, ok := k.widgets["historyMetaWithoutActions"]; ok {
			meta = compactMeta
		}
	}
	paint(ui.Row(c).Height(meta.Height).Margin(0, 0, meta.MarginBottom).Gap(8).AlignItems(ui.Center), meta).Children(func() {
		source := k.style("historySource")
		ui.Row(c).Grow(1).Gap(source.ColumnGap).AlignItems(ui.Center).Children(func() {
			if drag := options.Reorder; drag != nil {
				k.historyReorderGrip(c, drag, source, meta.Height)
			} else if options.Marked {
				ui.Icon(c, headerIcons["pin"]).Size(10, 10).TextColor(styleColor(source.Text))
			}
			text(c, options.Heading, source).SingleLine()
		})
		if len(options.Actions) > 0 {
			k.ItemCardActions(c, options.Actions, false)
		}
		if trailing != nil {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Opacity(0.6).Children(func() {
				trailing()
				text(c, options.Detail, k.style("historyTime"))
			})
		} else {
			text(c, options.Detail, k.style("historyTime")).Opacity(0.6)
		}
	})
}

func (k Kit) historyReorderGrip(c *ui.Context, drag *ItemCardReorder, source theme.WidgetStyle, height float32) {
	grip := ui.ButtonBase(c).Label(drag.Label).Tooltip(drag.Label).Size(16, height).
		Center().Cursor(ui.CursorGrab).Disabled(drag.Disabled).Drag(drag.Value)
	if drag.Focus && !drag.Disabled {
		grip.Focus()
	}
	if grip.Dragging() {
		grip.Cursor(ui.CursorGrabbing)
		if drag.OnDrag != nil {
			drag.OnDrag()
		}
	}
	grip.Children(func() {
		ui.Icon(c, historyGrip).Size(14, 14).Rotate(90).TextColor(styleColor(source.Text)).PassThrough()
	})
	if drag.OnMove != nil {
		if grip.Shortcut(ui.Alt, ui.KeyUp) {
			drag.OnMove(true)
		}
		if grip.Shortcut(ui.Alt, ui.KeyDown) {
			drag.OnMove(false)
		}
	}
}
