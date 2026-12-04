// Package patterns composes the controls for common native layouts.
package patterns

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
)

func LabeledField(c *ui.Context, kit controls.Kit, value *string, options controls.FieldOptions) ui.Element {
	palette := kit.Theme(c)
	description, message := options.Description, options.Error
	options.Description, options.Error = "", ""
	options.Invalid = options.Invalid || message != ""
	var field ui.Element
	ui.Column(c).Gap(6).FillWidth().Children(func() {
		label := ui.Text(c.Key("label"), options.Label).TextColor(palette.Text).Wrap().PassThrough()
		field = kit.Field(c.Key("input"), value, options).FillWidth().LabelledBy(label)
		if description != "" {
			hint := ui.Text(c.Key("description"), description).TextColor(palette.TextMuted).Wrap().PassThrough()
			field.DescribedBy(hint)
		}
		if message != "" {
			errorText := ui.Text(c.Key("error"), message).TextColor(palette.Danger).Wrap().PassThrough()
			field.ErrorMessage(errorText)
		}
	})
	return field
}
