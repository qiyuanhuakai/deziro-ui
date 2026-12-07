package uikit

import (
	"encoding/base64"
	"image"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/egoist/mygo/ui/shader"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// ItemCardRichText is a bounded, read-only rendition of an HTML fragment.
type ItemCardRichText struct {
	text richtext.Text
}

var historyRichFade = shader.MustCompile(`package main
func ColorEffect(pos vec2, color vec4) vec4 {
	height := rectSize().y
	return color * clamp((height - pos.y) / (height * 0.30), 0, 1)
}
`).Effect(shader.Options{})

type HistoryRichText = ItemCardRichText

func ParseHistoryRichText(markup string) *HistoryRichText {
	return ParseItemCardRichText(markup)
}

// ParseItemCardRichText accepts local formatting and a small embedded preview image.
// A nil result lets the card show its ordinary text summary.
func ParseItemCardRichText(markup string) *ItemCardRichText {
	if len(markup) > 2<<20 || strings.TrimSpace(markup) == "" {
		return nil
	}
	tokenizer := html.NewTokenizer(strings.NewReader(markup))
	var fragment strings.Builder
	hasImage := false
	for kind := tokenizer.Next(); kind != html.ErrorToken; kind = tokenizer.Next() {
		if kind == html.StartTagToken || kind == html.SelfClosingTagToken {
			token := tokenizer.Token()
			if token.DataAtom == atom.Img {
				if !hasImage && smallHistoryRichImage(token.Attr) {
					fragment.WriteString(token.String())
					hasImage = true
				}
			} else {
				fragment.WriteString(token.String())
			}
			continue
		}
		fragment.Write(tokenizer.Raw())
	}
	contents := richtext.ParseHTML(fragment.String())
	if strings.TrimSpace(contents.String()) == "" {
		return nil
	}
	return &ItemCardRichText{text: contents.Slice(0, min(1600, contents.Len()))}
}

func smallHistoryRichImage(attributes []html.Attribute) bool {
	for _, attribute := range attributes {
		if attribute.Key != "src" {
			continue
		}
		header, content, ok := strings.Cut(attribute.Val, ",")
		if !ok || !strings.HasPrefix(header, "data:image/") || !strings.HasSuffix(header, ";base64") || len(content) > 256<<10 {
			return false
		}
		config, _, err := image.DecodeConfig(base64.NewDecoder(base64.StdEncoding, strings.NewReader(content)))
		return err == nil && config.Width > 0 && config.Height > 0 && config.Width <= 480 && config.Height <= 480
	}
	return false
}

func (k Kit) itemCardRichText(_ *ui.Context, options ItemCardOptions, width float32) {
	widget := "historyRichContent"
	if options.Compact {
		widget += "Compact"
	}
	style := k.style(widget)
	if options.Compact {
		if outer := k.style("historyContentCompact").MaxHeight; outer > 0 {
			style.MaxHeight = min(style.MaxHeight, max(1, outer-style.MarginTop-style.MarginBottom))
		}
	}
	if options.TextSize > 0 {
		style.Size = options.TextSize
	}
	mono := k.style("historyCode").Font
	paint(ui.Column().Style(s.Width(s.Percent(100)), s.MinWidth(0), s.MaxHeight(style.MaxHeight), s.Overflow(s.Clip)).PassThrough(true), style).
		Style(s.Margin(style.MarginTop, 0, style.MarginBottom)).Effect(historyRichFade).Children(func() {
		number := 0
		for index, paragraph := range options.Rich.text.Paragraphs() {
			if index == 8 {
				break
			}
			if paragraph.Style.List == richtext.Numbers {
				number++
			} else {
				number = 0
			}
			spans := richParagraphPrefix(paragraph.Style, number)
			if paragraph.Style.CodeBlock && len(paragraph.Runs) == 0 {
				// Empty lines inside preformatted text still occupy one line.
				spans = []ui.Span{{Text: "\u00a0", Style: s.Font(mono)}}
			}
			draw := func() {
				if len(spans) == 0 {
					return
				}
				align := s.Start
				switch paragraph.Style.Align {
				case richtext.AlignCenter:
					align = s.Center
				case richtext.AlignEnd:
					align = s.End
				}
				row := styledText(ui.Spans(spans), style).Style(s.Width(s.Percent(100)), s.MinWidth(0),
					s.TextAlign(align), s.NoWrap(paragraph.Style.CodeBlock)).PassThrough(true)
				if paragraph.Style.CodeBlock && style.LineHeight > 0 {
					lines := 1
					for _, span := range spans {
						lines += strings.Count(span.Text, "\n")
					}
					lineHeight := style.Size * style.LineHeight
					row.Style(s.Height(float32(lines)*lineHeight), s.FixedLineHeight(lineHeight))
				}
				if paragraph.Style.Heading > 0 {
					row.Style(s.FontWeight(s.Bold), s.Margin(2, 0))
				}
				spans = nil
			}
			for _, run := range paragraph.Runs {
				a := run.Attributes
				if a.Attachment != nil && a.Attachment.Image != nil {
					draw()
					imageStyle := style
					imageStyle.MaxHeight = 80
					w, h := historyImageSize(a.Attachment.Image, width, imageStyle)
					preview := ui.Image(func() ui.ImageSource { return a.Attachment.Image }).Fit(ui.Contain).
						Style(s.Width(w), s.Height(h), s.AlignSelf(s.Start)).PassThrough(true)
					if a.Attachment.Name != "" {
						preview.Label(a.Attachment.Name)
					}
					continue
				}
				if a.Attachment != nil {
					continue
				}
				attributes := []s.Attr{s.Italic(a.Italic), s.Underline(a.Underline || a.Link != ""), s.Strikethrough(a.Strikethrough)}
				if a.Weight > 0 {
					attributes = append(attributes, s.FontWeight(s.Weight(a.Weight)))
				}
				if a.Link != "" {
					attributes = append(attributes, s.TextColor(s.Palette.Accent))
				}
				if a.Code || paragraph.Style.CodeBlock {
					attributes = append(attributes, s.Font(mono))
				}
				spans = append(spans, ui.Span{Text: run.Text, Style: s.Of(attributes...)})
			}
			draw()
		}
	})
}

func richParagraphPrefix(style richtext.ParagraphStyle, number int) []ui.Span {
	prefix := ""
	switch style.List {
	case richtext.Bullets:
		prefix = "• "
	case richtext.Numbers:
		prefix = strconv.Itoa(number) + ". "
	case richtext.Tasks:
		prefix = "☐ "
		if style.Checked {
			prefix = "☑ "
		}
	}
	if prefix == "" {
		return nil
	}
	return []ui.Span{{Text: strings.Repeat("  ", style.Indent) + prefix}}
}
