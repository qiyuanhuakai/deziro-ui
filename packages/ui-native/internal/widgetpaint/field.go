// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package widgetpaint

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// Field keeps the text inset and focus paint in sync across input types.
func Field(field ui.Element, appearance, focused theme.WidgetStyle, hover *theme.WidgetStyle, transition int) ui.Element {
	field.Style(s.Height(appearance.Height), State(s.Focused, focused, s.TextColor(Color(focused.Text)), FieldPadding(focused)))
	if hover != nil {
		field.Style(State(s.Hover, *hover))
	}
	Animate(field, appearance, transition)
	return Paint(field, appearance).Style(FieldPadding(appearance)).Style(Text(appearance)).FocusRing(true)
}
