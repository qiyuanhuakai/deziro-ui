package uikit

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

type SettingsSection = patterns.FormSection

const SettingsStackMaxWidth = patterns.FormStackMaxWidth

func SettingsSectionStack(c *ui.Context, content func())        { patterns.FormStack(c, content) }
func (k Kit) SettingsSectionContentWidth(width float32) float32 { return k.Form().ContentWidth(width) }
func (k Kit) SettingsRailWidth() float32                        { return k.style("settingsRail").Width }

func (k Kit) SettingsDataPath(c *ui.Context, label string, path func() string, actions func()) {
	k.Form().Readout(c, label, path, actions)
}
func (k Kit) SettingsDataActions(c *ui.Context, content func()) { k.Form().Actions(c, content) }

var settingsExportIcon, settingsImportIcon = icon("Download"), icon("Upload")

func (k Kit) SettingsDataAction(c *ui.Context, label, action string, disabled bool) ui.Element {
	var symbol *ui.SVG
	switch action {
	case "export":
		symbol = settingsExportIcon
	case "import":
		symbol = settingsImportIcon
	}
	return k.Form().Action(c, label, symbol, disabled)
}
func (k Kit) SettingsRemoveButton(c *ui.Context, label string, iconOnly, disabled bool) ui.Element {
	return k.Form().RemoveButton(c, label, iconOnly, disabled)
}
func (k Kit) paintRemoveButton(c *ui.Context, button ui.Element, label string, iconOnly bool) ui.Element {
	return k.Form().PaintRemoveButton(c, button, label, iconOnly)
}

// SettingsSectionCard paints an accordion card, or a fixed section when open is nil.
func (k Kit) SettingsSectionCard(c *ui.Context, title string, open *ui.Signal[bool], content func()) {
	k.Form().Section(c, title, open, nil, content)
}

// SettingsSectionGrid paints an open settings card with responsive field columns.
// Fields can span the card with style.ColumnSpan(-1).
func (k Kit) SettingsSectionGrid(c *ui.Context, title string, viewportWidth func() float32, content func()) {
	columns := func() int {
		width := viewportWidth()
		switch {
		case width >= 1000:
			return 3
		case width >= 700:
			return 2
		}
		return 1
	}
	k.Form().Section(c, title, nil, columns, content)
}

func (k Kit) SettingsChoices(c *ui.Context, label string, active func() string, options []SelectOption, segmented bool, disabled func() bool, selectValue func(string)) {
	items := make([]controls.RadioOption, len(options))
	for i, option := range options {
		items[i] = controls.RadioOption{Value: option.Value, Label: option.Label, Disabled: option.Disabled}
	}
	k.Form().Choices(c, label, active, items, segmented, disabled, selectValue)
}

func settingsTextWidth(_ *ui.Context, label string, style theme.WidgetStyle) float32 {
	if style.Uppercase {
		label = strings.ToUpper(label)
	}
	return ui.ShapeText(label, widgetText(style), 0).Width
}

// SettingsRail renders the wide settings navigation with application-owned selection.
func (k Kit) SettingsRail(c *ui.Context, label string, active func() string, sections []SettingsSection, onSelect func(string)) {
	k.Form().Rail(c, label, active, sections, onSelect)
}

type SettingsFooterOptions struct {
	ProductName   string
	Feedback      string
	Reset         string
	Website       string
	Compact       bool
	ResetDisabled bool
	OnFeedback    func()
	OnReset       func()
	OnWebsite     func()
}

// SettingsFooter displays application information and settings actions.
func (k Kit) SettingsFooter(c *ui.Context, options SettingsFooterOptions) {
	k.Form().Footer(c, options.ProductName, options.Compact, []patterns.FormCommand{
		{Label: options.Feedback, Icon: icon("MessageSquare"), Run: options.OnFeedback},
		{Label: options.Reset, Icon: icon("RotateCcw"), Disabled: options.ResetDisabled, Run: options.OnReset},
	}, []patterns.FormCommand{
		{Label: options.Website, Run: options.OnWebsite},
		{Label: "GitHub", Icon: icon("Github"), Run: options.OnWebsite},
	})
}
