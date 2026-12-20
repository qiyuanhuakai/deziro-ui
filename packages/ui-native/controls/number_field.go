// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package controls

import (
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// NumberFieldOptions sets the accessible label, appearance and host settings
// of a numeric editor. The caller validates and stores its value.
type NumberFieldOptions struct {
	Label          string
	Appearance     theme.NumberFieldAppearance
	InterfaceFont  string
	SurfaceOpacity func() int
}

// CommitNumberField draws a right-aligned numeric editor with independent
// resting and focused appearance. It selects the value on focus and commits
// on Enter or blur.
func CommitNumberField(c *ui.Context, value *ui.Signal[string], options NumberFieldOptions, readOnly func() bool, onCommit func(string)) *ui.TextInputElement {
	normal, focused := options.Appearance.Normal, options.Appearance.Focused
	if font := strings.TrimSpace(options.InterfaceFont); font != "" {
		normal.Font = font
	}
	if normal.FillRange != nil || normal.BorderRange != nil {
		normal = normal.WithMaterialOpacity(options.SurfaceOpacity)
	}
	if focused.FillRange != nil || focused.BorderRange != nil {
		focused = focused.WithMaterialOpacity(options.SurfaceOpacity)
	}
	input := ui.TextInputBase(value)
	field := input.Element.Label(options.Label).Style(style.Height(normal.Height),
		widgetpaint.State(style.Focused, focused, style.TextColor(widgetpaint.Color(focused.Text)), widgetpaint.FieldPadding(focused)))
	if ms := options.Appearance.TransitionMs; ms > 0 {
		field.Style(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: time.Duration(ms) * time.Millisecond}, Colors: true}))
	}
	field.Style(widgetpaint.Bound(normal, nil), widgetpaint.FieldPadding(normal), widgetpaint.Text(normal)).
		FocusRing(true).Style(style.TextAlign(style.End))
	return BindFieldCommit(c, input, value, readOnly, onCommit)
}
