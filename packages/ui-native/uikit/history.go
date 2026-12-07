package uikit

import (
	"strings"

	"github.com/egoist/mygo/style"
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
		ui.Row().Style(style.Width(style.Percent(100)), style.MinWidth(0), style.Align(style.Center), style.Gap(placeholder.ColumnGap),
			style.Padding(content.Padding[0], content.Padding[1:]...), style.MinHeight(minHeight)).Children(func() {
			ui.Icon(historyFileText).Style(style.Width(14), style.Height(14), style.TextColor(styleColor(placeholder.Text)), style.Shrink(0)).PassThrough(true)
			text(c, options.Placeholder, placeholder).Style(style.MinWidth(0), style.Wrap(true)).Role(ui.RoleStatus).PassThrough(true)
		})
		return
	}
	wrap := historyTextCanWrap(summary)
	drawText := func() {
		var label ui.Element
		if spans := k.matchSpans(summary, options.Match); spans != nil {
			label = styledText(ui.Spans(spans), content)
		} else {
			label = text(c, summary, content)
		}
		label.Style(style.Padding(content.Padding[0], content.Padding[1:]...), style.MinHeight(minHeight), style.NoWrap(!wrap))
		if !wrap {
			label.Style(style.Width(style.Percent(100)), style.MinWidth(0))
		}
		maxLines := content.MaxLines
		if options.TextRows > 0 {
			maxLines = options.TextRows
		}
		label.Style(style.MaxLines(maxLines))
		if content.MaxHeight > 0 {
			label.Style(style.MaxHeight(content.MaxHeight), style.Overflow(style.Clip))
		}
	}
	if wrap {
		drawText()
	} else {
		// Clip the painted glyphs of the child, including any overhang.
		ui.Box().Style(style.Width(style.Percent(100)), style.MinWidth(0), style.Overflow(style.ClipX)).Children(drawText)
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
	row := ui.Row().Style(style.Gap(group.ColumnGap), style.MarginTop(group.MarginTop), style.Opacity(group.Opacity)).PassThrough(true)
	if compact {
		row.Style(style.Position(style.Absolute), style.Right(group.Right), style.Bottom(group.Bottom),
			style.MaxWidth(max(0, cardWidth*group.MaxWidthPercent/100)), style.Overflow(style.Clip))
	} else {
		row.Style(style.Width(style.Percent(100)), style.Justify(style.End), style.Wrap(true))
	}
	row.Children(func() {
		for _, tag := range tags {
			appearance := chip
			appearance.Fill = rgba(tag.Color)
			paint(text(c, tag.Name, appearance), appearance).
				Style(style.SingleLine(true), style.MinHeight(appearance.MinHeight), style.Shrink(0)).PassThrough(true)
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
	paint(ui.Row().Style(style.Height(meta.Height), style.MarginBottom(meta.MarginBottom), style.Gap(8), style.Align(style.Center)), meta).Children(func() {
		source := k.style("historySource")
		ui.Row().Style(style.Grow(1), style.Gap(source.ColumnGap), style.Align(style.Center)).Children(func() {
			if drag := options.Reorder; drag != nil {
				k.historyReorderGrip(c, drag, source, meta.Height)
			} else if options.Marked {
				ui.Icon(headerIcons["pin"]).Style(style.Width(10), style.Height(10), style.TextColor(styleColor(source.Text)))
			}
			text(c, options.Heading, source).Style(style.SingleLine(true))
		})
		if len(options.Actions) > 0 {
			k.ItemCardActions(c, options.Actions, false)
		}
		if trailing != nil {
			ui.Row().Style(style.Gap(6), style.Align(style.Center), style.Opacity(.6)).Children(func() {
				trailing()
				text(c, options.Detail, k.style("historyTime"))
			})
		} else {
			text(c, options.Detail, k.style("historyTime")).Style(style.Opacity(.6))
		}
	})
}

func (k Kit) historyReorderGrip(c *ui.Context, drag *ItemCardReorder, source theme.WidgetStyle, height float32) {
	dragging := ui.NewSignal(false)
	grip := ui.ButtonBase().Label(drag.Label).Tooltip(drag.Label).
		Style(style.Width(16), style.Height(height), style.Cursor(func() style.CursorShape {
			if dragging.Get() {
				return style.CursorGrabbing
			}
			return style.CursorGrab
		})).Disabled(drag.Disabled).Drag(drag.Value).OnDragging(func(active bool) {
		dragging.Set(active)
		if active && drag.OnDrag != nil {
			drag.OnDrag()
		}
	})
	if drag.Focus && !drag.Disabled {
		grip.AutoFocus()
	}
	grip.Children(func() {
		ui.Icon(historyGrip).Style(style.Width(14), style.Height(14), style.Rotate(90), style.TextColor(styleColor(source.Text))).PassThrough(true)
	})
	if drag.OnMove != nil {
		grip.OnShortcut(ui.Alt, ui.KeyUp, func() { drag.OnMove(true) }).
			OnShortcut(ui.Alt, ui.KeyDown, func() { drag.OnMove(false) })
	}
}
