package uikit

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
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
	block, header := k.style("settingsDataBlock"), k.style("settingsDataHeader")
	paint(ui.Column().Style(s.Width(s.Fill), s.Gap(block.RowGap+header.MarginBottom)), block).Children(func() {
		paint(ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(max(8, header.ColumnGap)), s.Wrap(true)), header).Children(func() {
			text(c, label, k.style("settingsDataLabel")).Style(s.Grow(1), s.Wrap(true))
			if actions != nil {
				actions()
			}
		})
		normal, hover := k.style("settingsDataPath"), k.style("settingsDataPathHover")
		field := ui.Text(path).Style(s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true), widgetStatePaint(s.Hover, hover, widgetText(hover)))
		paint(styledText(field, normal), k.animatePaint(field, normal)).TooltipTruncated()
	})
}

func (k Kit) SettingsDataActions(_ *ui.Context, content func()) {
	style := k.style("settingsDataActions")
	paint(ui.Row().Style(s.Width(s.Fill), s.Gap(style.ColumnGap), s.Wrap(true), s.Align(s.Center)), style).
		Style(s.Margin(style.Margin[0], style.Margin[1:]...)).Children(content)
}

func (k Kit) SettingsDataAction(c *ui.Context, label, action string, disabled bool) ui.Element {
	style := k.style("settingsDataAction")
	hover := k.style("settingsDataActionHover")
	button := ui.ButtonBase().Label(label).Disabled(disabled).FocusRing(true).
		Style(s.Height(style.Height), s.Align(s.Center), s.Gap(style.ColumnGap), s.Cursor(actionCursor(disabled)),
			widgetStatePaint(s.Hover, hover), widgetStatePaint(s.FocusVisible, hover), widgetStatePaint(s.Disabled, style))
	style = k.animatePaint(button, style)
	paint(button, style).Children(func() {
		var symbol *ui.SVG
		switch action {
		case "export":
			symbol = settingsExportIcon
		case "import":
			symbol = settingsImportIcon
		}
		if symbol != nil {
			ui.Icon(symbol).Style(s.Width(14), s.Height(14), s.TextColor(styleColor(style.Text))).PassThrough(true)
		}
		text(c, label, style).Style(s.SingleLine(true)).PassThrough(true)
	})
	return button
}

var settingsExportIcon, settingsImportIcon = icon("Download"), icon("Upload")

func (k Kit) SettingsRemoveButton(c *ui.Context, label string, iconOnly, disabled bool) ui.Element {
	button := ui.ButtonBase().Label(label).Disabled(disabled).Style(s.Cursor(actionCursor(disabled)))
	return k.paintRemoveButton(c, button, label, iconOnly)
}

func (k Kit) paintRemoveButton(c *ui.Context, button ui.Element, label string, iconOnly bool) ui.Element {
	widget := "settingsRemove"
	if iconOnly {
		widget = "settingsRemoveIcon"
	}
	style := k.style(widget)
	button.Tooltip(label).Style(s.Height(style.Height), s.Align(s.Center), s.Gap(5))
	if iconOnly {
		button.Style(s.Width(style.Width), s.Justify(s.Center))
	}
	paint(button, k.interactive(c, button, style, false)).Children(func() {
		ui.Icon(icon("Trash2")).Style(s.Width(14), s.Height(14), s.TextColor(styleColor(style.Text))).PassThrough(true)
		if !iconOnly {
			text(c, label, style).Style(s.SingleLine(true)).PassThrough(true)
		}
	})
	return button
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
	actions := func(gap float32) {
		ui.Row().Style(s.Gap(gap), s.Wrap(true), s.Justify(s.Center)).Children(func() {
			k.settingsFooterCard(c, options.Feedback, icon("MessageSquare"), false, options.OnFeedback)
			k.settingsFooterCard(c, options.Reset, icon("RotateCcw"), options.ResetDisabled, options.OnReset)
		})
	}
	links := func() {
		ui.Row().Style(s.Gap(10), s.Wrap(true), s.Justify(s.Center)).Children(func() {
			k.settingsFooterLink(c, options.Website, nil, options.OnWebsite)
			k.settingsFooterLink(c, "GitHub", icon("Github"), options.OnWebsite)
		})
	}
	version := func() { text(c, options.ProductName, k.style("settingsFooterVersion")) }
	if options.Compact {
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Wrap(true), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
			actions(8)
			ui.Row().Style(s.Gap(10), s.Wrap(true), s.Align(s.Center)).Children(func() {
				version()
				links()
			})
		})
		return
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(16), s.Align(s.Center), s.Margin(16, 0, 32)).Children(func() {
		actions(12)
		ui.Column().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
			version()
			links()
		})
	})
}

func (k Kit) settingsFooterCard(c *ui.Context, label string, symbol *ui.SVG, disabled bool, run func()) {
	const widget = "settingsFooterCard"
	style := k.style(widget)
	button := ui.ButtonBase().Label(label).Disabled(disabled).Style(s.Height(style.Height), s.Cursor(actionCursor(disabled)))
	style = k.buttonInteraction(button, widget, style)
	k.paintTranslated(button, style)
	button.Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Icon(symbol).Style(s.Width(16), s.Height(16), s.TextColor(styleColor(style.Text)))
			text(c, label, style).Style(s.SingleLine(true))
		})
	})
	if run != nil {
		button.OnClick(run)
	}
}

func (k Kit) settingsFooterLink(c *ui.Context, label string, symbol *ui.SVG, run func()) {
	const widget = "settingsFooterLink"
	style := k.style(widget)
	button := ui.ButtonBase().Label(label).Style(s.Height(style.Height), s.Cursor(s.CursorPointer))
	style = k.buttonInteraction(button, widget, style)
	button.Style(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 120 * time.Millisecond}, Opacity: true}))
	paint(button, style)
	button.Children(func() {
		ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
			if symbol != nil {
				ui.Icon(symbol).Style(s.Width(12), s.Height(12), s.TextColor(styleColor(style.Text)))
			}
			text(c, label, style).Style(s.Underline(true), s.SingleLine(true))
		})
	})
	if run != nil {
		button.OnClick(run)
	}
}
