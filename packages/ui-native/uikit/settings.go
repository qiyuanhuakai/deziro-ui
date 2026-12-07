package uikit

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

type SettingsSection struct {
	ID    string
	Label string
}

const SettingsStackMaxWidth = 420

// SettingsSectionStack centers the narrow layout and applies its inter-card gap.
func SettingsSectionStack(_ *ui.Context, content func()) {
	ui.Column().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MaxWidth(SettingsStackMaxWidth), s.Gap(4)).Children(content)
	})
}

// SettingsSectionContentWidth accounts for the card frame and its content padding.
func (k Kit) SettingsSectionContentWidth(cardWidth float32) float32 {
	frame := k.style("settingsGroupOpen")
	content := k.style("settingsGroupContent")
	return cardWidth - horizontalBorders(frame) - frame.Padding[1] - frame.Padding[3] - content.Padding[1] - content.Padding[3]
}

func (k Kit) SettingsRailWidth() float32 {
	return k.style("settingsRail").Width
}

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
	k.settingsSectionCard(c, title, open, nil, content)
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
	k.settingsSectionCard(c, title, nil, columns, content)
}

func (k Kit) settingsSectionCard(_ *ui.Context, title string, open *ui.Signal[bool], columns func() int, content func()) {
	expanded := func() bool { return open == nil || open.Get() }
	part := func(widget string) theme.WidgetStyle {
		if expanded() {
			widget += "Open"
		}
		return k.style(widget)
	}
	card := ui.Column().Style(s.Width(s.Fill), s.Dynamic(func() s.Attr {
		surface := part("settingsGroup")
		return s.Of(s.Margin(surface.MarginTop, 0, surface.MarginBottom, 0), widgetPaint(surface))
	}))
	duration := time.Duration(k.palette().TransitionMs) * time.Millisecond
	if open != nil && duration > 0 {
		card.Style(ui.Animate(&ui.Transition{Position: true, Size: true, Animation: ui.Animation{Duration: duration}}))
	}
	header := func(row ui.Element) {
		row.Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Dynamic(func() s.Attr {
			skin := part("settingsGroupHeader")
			return s.Of(s.Height(skin.Height), widgetPaint(skin))
		}))
		k.animatePaint(row, theme.WidgetStyle{})
		row.Children(func() {
			ui.Text(func() string {
				if part("settingsGroupHeader").Uppercase {
					return strings.ToUpper(title)
				}
				return title
			}).PassThrough(true).Style(s.Grow(1), s.Wrap(true), s.Dynamic(func() s.Attr {
				skin := part("settingsGroupHeader")
				return s.Of(widgetText(skin), s.Y(skin.TranslateY))
			}))
			if open == nil {
				return
			}
			glyph := k.style("settingsGroupChevron")
			ui.Dynamic(func() {
				arrow := chevronRight
				if open.Get() {
					arrow = chevronDown
				}
				ui.Icon(arrow).Style(s.Width(16), s.Height(16), s.NoShrink(true), s.TextColor(styleColor(glyph.Text)),
					s.Opacity(glyph.Opacity)).PassThrough(true)
			})
		})
	}
	body := func(element ui.Element) {
		contentStyle := k.style("settingsGroupContent")
		paint(element.Style(s.Width(s.Fill), s.GapY(contentStyle.RowGap)), contentStyle)
		if columns != nil {
			element.Style(s.Columns(func() s.TrackList { return s.Repeat(columns(), s.Fr(1)) }),
				s.Align(s.Start), s.GapX(20))
		}
		if open != nil && duration > 0 {
			transition := &ui.Transition{Size: true, Animation: ui.Animation{Duration: duration}}
			if entrance := contentStyle.Enter; entrance != nil {
				animation := ui.Animation{Duration: time.Duration(entrance.DurationMs) * time.Millisecond}
				if ease := entrance.Ease; ease != nil {
					animation.Ease = ui.CubicBezier(ease[0], ease[1], ease[2], ease[3])
				}
				transition.Animation, transition.Opacity, transition.Pose = animation, true, true
				element.Style(s.Enter(s.Y(entrance.Y), s.ScaleY(entrance.ScaleY), s.Opacity(contentStyle.Opacity*entrance.Opacity)))
			}
			element.Style(ui.Animate(transition))
		}
		content()
	}
	card.Children(func() {
		if open == nil {
			header(ui.Row())
			element := ui.Column()
			element.Children(func() { body(element) })
			return
		}
		section := ui.CollapsibleBase(open)
		header(section.Trigger.Label(title).FocusRing(true).Style(s.Cursor(s.CursorPointer)))
		section.Panel(func(panel ui.Element) {
			panel.Role(ui.RoleGroup).Label(title).LabelledBy(section.Trigger)
			section.Trigger.Controls(panel)
			body(panel)
		})
	})
}

func (k Kit) SettingsChoices(c *ui.Context, label string, active func() string, options []SelectOption, segmented bool, disabled func() bool, selectValue func(string)) {
	container, widget := "settingsChoiceCards", "settingsChoiceCard"
	if segmented {
		container, widget = "settingsSegments", "settingsSegment"
	}
	style := k.style(container)
	row := ui.Row().Role(ui.RoleGroup).Label(label).
		Style(s.Align(s.Stretch), s.Gap(style.ColumnGap), s.MinWidth(0), s.MaxWidth(s.Percent(100)))
	if !segmented {
		row.Style(s.Width(s.Fill), s.Wrap(true))
	}
	paint(row, style).Children(func() {
		for _, option := range options {
			k.settingsChoiceButton(c, widget, active, option, !segmented, disabled, selectValue)
		}
	})
}

func (k Kit) settingsChoiceButton(c *ui.Context, widget string, active func() string, option SelectOption, wrapCard bool, disabled func() bool, onSelect func(string)) {
	selected := func() bool { return active != nil && option.Value == active() }
	unavailable := func() bool { return option.Disabled || disabled != nil && disabled() }
	normal, selectedStyle, hover := k.style(widget), k.style(widget+"Active"), k.style(widget+"Hover")
	current := func() theme.WidgetStyle {
		if selected() {
			return selectedStyle
		}
		return normal
	}
	button := ui.ButtonBase().Key(option.Value).Label(option.Label).Role(ui.RoleToggleButton).Checked(selected).
		Disabled(unavailable).FocusRing(true).
		Style(s.Align(s.Center), s.Justify(s.Center), s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Grow(1),
			s.Cursor(s.CursorPointer), s.Disabled(s.Cursor(s.CursorDefault)))
	width := func(style theme.WidgetStyle) float32 {
		return settingsTextWidth(c, option.Label, style) + style.Padding[1] + style.Padding[3] + horizontalBorders(style)
	}
	if widget == "settingsSegment" {
		button.Style(s.Width(max(64, width(normal), width(selectedStyle))), s.Shrink(1))
	}
	if wrapCard {
		// Use the unwrapped label to choose a row, then allow text to wrap within a full-width card.
		button.Style(s.Basis(func() float32 { return width(current()) }), s.NoShrink(true))
	}
	button.Style(s.Dynamic(func() s.Attr {
		skin := current()
		attrs := s.Of(s.MinHeight(skin.Height), widgetPaint(skin), s.TextColor(styleColor(skin.Text)))
		if !selected() {
			attrs = s.Of(attrs, s.Hover(widgetPaint(hover), s.TextColor(styleColor(hover.Text))))
		}
		return s.Of(attrs, s.Disabled(widgetPaint(skin), s.TextColor(styleColor(skin.Text))))
	}))
	k.animatePaint(button, normal)
	button.Children(func() {
		ui.Text(func() string {
			if current().Uppercase {
				return strings.ToUpper(option.Label)
			}
			return option.Label
		}).PassThrough(true).Style(s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Wrap(true), s.TextAlign(s.Center),
			s.Dynamic(func() s.Attr {
				skin := current()
				return s.Of(s.Font(skin.Font), s.FontSize(skin.Size), s.FontWeight(s.Weight(skin.Weight)), s.LetterSpacing(skin.LetterSpacing))
			}))
	})
	if onSelect != nil {
		button.OnClick(func() {
			if !selected() {
				onSelect(option.Value)
			}
		})
	}
}

func settingsTextWidth(_ *ui.Context, label string, style theme.WidgetStyle) float32 {
	if style.Uppercase {
		label = strings.ToUpper(label)
	}
	return ui.ShapeText(label, widgetText(style), 0).Width
}

// SettingsRail renders the wide settings navigation with application-owned selection.
func (k Kit) SettingsRail(_ *ui.Context, label string, active func() string, sections []SettingsSection, onSelect func(string)) {
	rail := k.style("settingsRail")
	paint(ui.Column().Style(s.Width(rail.Width), s.Gap(4)).Label(label), rail).Children(func() {
		for _, section := range sections {
			selected := func() bool { return active != nil && section.ID == active() }
			normal, selectedStyle := k.style("settingsRailItem"), k.style("settingsRailActive")
			current := func() theme.WidgetStyle {
				if selected() {
					return selectedStyle
				}
				return normal
			}
			button := ui.ButtonBase().Key(section.ID).Label(section.Label).Checked(selected).
				Style(s.Width(s.Fill), s.Cursor(s.CursorPointer), s.Dynamic(func() s.Attr {
					skin := current()
					return s.Of(s.MinHeight(skin.Height), widgetPaint(skin), s.X(skin.TranslateX), s.Y(skin.TranslateY))
				}))
			k.animatePaint(button, normal)
			button.Children(func() {
				ui.Row().Style(s.Width(s.Fill)).Children(func() {
					ui.Text(section.Label).PassThrough(true).
						Style(s.MinWidth(0), s.Wrap(true), s.Dynamic(func() s.Attr { return widgetText(current()) }))
				})
			})
			if onSelect != nil {
				button.OnClick(func() { onSelect(section.ID) })
			}
		}
	})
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
