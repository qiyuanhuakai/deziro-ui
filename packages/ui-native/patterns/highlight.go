// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// HighlightSpans highlights overlapping matches without duplicating text.
func HighlightSpans(text, query string, mark theme.WidgetStyle) []ui.Span {
	needle := []rune(strings.ToLower(query))
	if len(needle) == 0 {
		return nil
	}
	source, lower := []rune(text), []rune(strings.ToLower(text))

	var spans []ui.Span
	last := 0
	for start := 0; start+len(needle) <= len(lower); start++ {
		if !slices.Equal(lower[start:start+len(needle)], needle) {
			continue
		}
		if start < last {
			previous := len(spans) - 1
			spans[previous].Text += string(source[last : start+len(needle)])
		} else {
			if start > last {
				spans = append(spans, ui.Span{Text: string(source[last:start])})
			}
			spans = append(spans, ui.Span{Text: string(source[start : start+len(needle)]),
				Style: s.Of(s.Background(widgetpaint.Color(mark.Fill)), s.TextColor(widgetpaint.Color(mark.Text)), s.Radius(mark.Radius))})
		}
		last = start + len(needle)
	}
	if last < len(source) {
		spans = append(spans, ui.Span{Text: string(source[last:])})
	}
	return spans
}
