// Package patterns composes the controls for common native layouts.
package patterns

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
)

func LabeledField(c *ui.Context, kit controls.Kit, value *string, options controls.FieldOptions) ui.Element {
	var field ui.Element
	ui.Column(c).Gap(6).FillWidth().Children(func() {
		ui.Text(c, options.Label).TextColor(kit.Theme(c).Text).PassThrough()
		field = kit.Field(c, value, options).FillWidth()
	})
	return field
}
