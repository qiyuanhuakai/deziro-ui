// Package patterns composes the controls for common native layouts.
package patterns

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
)

func LabeledField(kit controls.Kit, value *ui.Signal[string], options controls.FieldOptions) ui.Element {
	context := ui.Current()
	description, message := options.Description, options.Error
	options.Description, options.Error = "", ""
	options.Invalid = options.Invalid || message != ""
	var field ui.Element
	ui.Column().Style(style.Gap(6), style.Width(style.Percent(100))).Children(func() {
		label := ui.Text(options.Label).Style(style.TextColor(func() style.Color { return kit.Theme(context).Text }), style.Wrap(true)).PassThrough(true)
		field = kit.Field(context, value, options).Style(style.Width(style.Percent(100))).LabelledBy(label)
		if description != "" {
			hint := ui.Text(description).Style(style.TextColor(func() style.Color { return kit.Theme(context).TextMuted }), style.Wrap(true)).PassThrough(true)
			field.DescribedBy(hint)
		}
		if message != "" {
			errorText := ui.Text(message).Style(style.TextColor(func() style.Color { return kit.Theme(context).Danger }), style.Wrap(true)).PassThrough(true)
			field.ErrorMessage(errorText)
		}
	})
	return field
}
