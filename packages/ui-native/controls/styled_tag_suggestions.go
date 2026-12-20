// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package controls

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/searchsuggestions"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// TagSuggestionsStyle resolves the popup's appearance when it opens.
type TagSuggestionsStyle struct {
	Appearance     func() theme.TagSuggestionsAppearance
	InterfaceFont  string
	SurfaceOpacity func() int
}

// StyledTagSuggestions anchors the retained, virtualized suggestion popup
// below a caller-owned search editor. The caller owns its query, row data and
// keyboard events, as with SearchSuggestions.
func StyledTagSuggestions(c *ui.Context, anchor ui.Element, open *ui.Signal[bool], options SearchSuggestionsOptions, style TagSuggestionsStyle) {
	font := strings.TrimSpace(style.InterfaceFont)
	paint := func() theme.TagSuggestionsAppearance {
		appearance := style.Appearance()
		for _, widget := range []*theme.WidgetStyle{
			&appearance.Panel, &appearance.Heading, &appearance.Count,
			&appearance.Row, &appearance.Option, &appearance.ActiveOption, &appearance.Dot,
			&appearance.Status, &appearance.Retry,
		} {
			*widget = widgetpaint.WithHost(*widget, font, style.SurfaceOpacity)
		}
		return appearance
	}
	searchsuggestions.StyledTags(c, anchor, open, searchsuggestions.Options(options), paint)
}
