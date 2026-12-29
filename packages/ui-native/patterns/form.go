// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/paint"
	"math"
	"runtime"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/glyphs"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

var (
	collapsedArrow = glyphs.Load("ChevronRight")
	expandedArrow  = glyphs.Load("ChevronDown")
	helpGlyph      = glyphs.Load("CircleHelp")
)

// Form paints sections, an optional navigation rail and field rows. It does
// not own the active page, expanded values, scrolling or content lifecycle.
type Form struct {
	recipe *controls.Kit
	look   theme.FormAppearance
}

// NewForm binds font and live material opacity to this form only.
func NewForm(appearance theme.FormAppearance, font string, opacity func() int) *Form {
	font = strings.TrimSpace(font)
	if font != "" || opacity != nil {
		for _, part := range []**theme.WidgetStyle{&appearance.FooterButtonHover, &appearance.FooterLinkHover, &appearance.FooterButtonPressed, &appearance.FooterLinkPressed} {
			if *part != nil {
				skin := widgetpaint.WithHost(**part, font, opacity)
				*part = &skin
			}
		}
		for _, part := range []*theme.WidgetStyle{
			&appearance.Readout,
			&appearance.ReadoutHeading,
			&appearance.ReadoutLabel,
			&appearance.Value,
			&appearance.ValueHover,
			&appearance.ActionRow,
			&appearance.Action,
			&appearance.ActionHover,
			&appearance.Remove,
			&appearance.RemoveIcon,
			&appearance.FooterButton,

			&appearance.Caption,
			&appearance.FooterLink,

			&appearance.Disclosure,
			&appearance.DisclosureIcon,
			&appearance.Command,
			&appearance.CommandHover,
			&appearance.CommandDisabled,

			&appearance.ShortcutEditor,
			&appearance.ShortcutHeader,
			&appearance.ShortcutRemove,
			&appearance.ShortcutRow,
			&appearance.ShortcutGroup,
			&appearance.Keycap,
			&appearance.RecordingKeycap,
			&appearance.ShortcutError,
			&appearance.ListHeading,
			&appearance.ListHeadingLabel,
			&appearance.InlineAction,
			&appearance.InlineCancel,
			&appearance.InformationCard,
			&appearance.InformationTitle,
			&appearance.InformationDetail,
			&appearance.InformationBody,
			&appearance.TextArea,
			&appearance.TextAreaFocus,
			&appearance.Indent,
			&appearance.IndentedArea,
			&appearance.IndentedAreaFocus,
			&appearance.SwitchGroup,
			&appearance.SwitchItem,
			&appearance.SwitchLabel,
			&appearance.PairLabel,
			&appearance.PairValue,
			&appearance.ProgressText,
			&appearance.ProgressTrack,
			&appearance.ProgressFill,
			&appearance.ProgressNote,
			&appearance.Commands,
			&appearance.Cards,
			&appearance.Card,
			&appearance.CardHover,
			&appearance.SelectedCard,
			&appearance.Segments,
			&appearance.Segment,
			&appearance.SegmentHover,
			&appearance.SelectedSegment,
			&appearance.Switch,
			&appearance.SwitchDisabled,
			&appearance.Track,
			&appearance.TrackOn,
			&appearance.Thumb,
			&appearance.ThumbOn,
			&appearance.Left,
			&appearance.LeftOn,
			&appearance.Right,
			&appearance.RightOn,
			&appearance.Frame,
			&appearance.ExpandedFrame,
			&appearance.Heading,
			&appearance.ExpandedHeading,
			&appearance.Chevron,
			&appearance.Body,
			&appearance.Label,
			&appearance.Row,
			&appearance.Description,
			&appearance.Rail,
			&appearance.RailItem,
			&appearance.SelectedRailItem,
			&appearance.HelpButton,
			&appearance.HelpHover,
			&appearance.HelpText,
		} {
			*part = widgetpaint.WithHost(*part, font, opacity)
		}
	}
	// Pango rounds each glyph advance to whole pixels. Preserve the 0.6 em
	// cells of the built-in monospace stack when laying out tight form rows.
	if runtime.GOOS == "linux" && font == "" {
		for _, part := range []*theme.WidgetStyle{
			&appearance.Keycap, &appearance.RecordingKeycap, &appearance.Command,
			&appearance.InformationBody, &appearance.InformationDetail,
		} {
			if part.LetterSpacing == 0 && strings.Contains(part.Font, "Noto Sans Mono,") {
				advance := float64(part.Size) * 0.6
				part.LetterSpacing = float32(advance - math.Round(advance))
			}
		}
	}
	return &Form{look: appearance}
}

func horizontalBorders(style theme.WidgetStyle) float32 {
	if style.BorderWidths != nil {
		return style.BorderWidths[1] + style.BorderWidths[3]
	}
	return 2 * style.BorderWidth
}

type FormSection struct {
	ID    string
	Label string
}

const FormStackMaxWidth = 420

// FormStack centers the narrow layout and applies its inter-card gap.
func FormStack(_ *ui.Context, content func()) {
	ui.Column().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MaxWidth(FormStackMaxWidth), s.Gap(4)).Children(content)
	})
}

// ContentWidth accounts for the card frame and its content padding.
func (k *Form) ContentWidth(cardWidth float32) float32 {
	frame := k.look.ExpandedFrame
	content := k.look.Body
	return cardWidth - horizontalBorders(frame) - frame.Padding[1] - frame.Padding[3] - content.Padding[1] - content.Padding[3]
}

func (k *Form) RailWidth() float32 {
	return k.look.Rail.Width
}

// Section draws a fixed group when open is nil and a keyboard accessible
// accordion otherwise. Pass columns for a responsive grid with positive tracks.
func (k *Form) Section(c *ui.Context, title string, open *ui.Signal[bool], columns func() int, content func()) {
	expanded := func() bool { return open == nil || open.Get() }
	part := func(closed, opened theme.WidgetStyle) theme.WidgetStyle {
		if expanded() {
			return opened
		}
		return closed
	}
	card := ui.Column().Style(s.Width(s.Fill), s.Dynamic(func() s.Attr {
		surface := part(k.look.Frame, k.look.ExpandedFrame)
		return s.Of(s.Margin(surface.MarginTop, 0, surface.MarginBottom, 0), widgetpaint.Attrs(surface))
	}))
	if k.look.Frame.LiquidGlass || k.look.ExpandedFrame.LiquidGlass {
		card.MaterialFunc(func() ui.Material {
			return widgetpaint.Material(part(k.look.Frame, k.look.ExpandedFrame))
		})
	} else if k.look.Frame.Program != nil {
		paint.Bind(c, card, func(surface *paint.Surface) paint.Frame {
			state := paint.State{Selected: expanded(), Focus: card.FocusVisible()}
			return widgetpaint.Advanced(surface, part(k.look.Frame, k.look.ExpandedFrame), nil, nil, state, false)
		})
	} else if k.look.Frame.Chamfer != nil || k.look.ExpandedFrame.Chamfer != nil {
		card.MaterialFunc(func() ui.Material {
			return widgetpaint.FrameMaterial(part(k.look.Frame, k.look.ExpandedFrame), nil, nil, false)
		})
	}
	duration := time.Duration(k.look.TransitionMs) * time.Millisecond
	if open != nil && duration > 0 {
		card.Style(ui.Animate(&ui.Transition{Position: true, Size: true, Animation: ui.Animation{Duration: duration}}))
	}
	header := func(row ui.Element) {
		row.Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Dynamic(func() s.Attr {
			skin := part(k.look.Heading, k.look.ExpandedHeading)
			return s.Of(s.Height(skin.Height), widgetpaint.Attrs(skin))
		}))
		widgetpaint.Animate(row, theme.WidgetStyle{}, k.look.TransitionMs)
		row.Children(func() {
			ui.Text(func() string {
				if part(k.look.Heading, k.look.ExpandedHeading).Uppercase {
					return strings.ToUpper(title)
				}
				return title
			}).PassThrough(true).Style(s.Grow(1), s.Wrap(true), s.Dynamic(func() s.Attr {
				skin := part(k.look.Heading, k.look.ExpandedHeading)
				return s.Of(widgetpaint.Text(skin), s.Y(skin.TranslateY))
			}))
			if open == nil {
				return
			}
			glyph := k.look.Chevron
			ui.Dynamic(func() {
				arrow := collapsedArrow
				if open.Get() {
					arrow = expandedArrow
				}
				ui.Icon(arrow).Style(s.Width(16), s.Height(16), s.NoShrink(true), s.TextColor(widgetpaint.Color(glyph.Text)),
					s.Opacity(glyph.Opacity)).PassThrough(true)
			})
		})
	}
	body := func(element ui.Element) {
		contentStyle := k.look.Body
		widgetpaint.Paint(element.Style(s.Width(s.Fill), s.GapY(contentStyle.RowGap)), contentStyle)
		if columns != nil {
			element.Style(s.Columns(func() s.TrackList { return s.Repeat(max(1, columns()), s.Fr(1)) }),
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
			panel.Role(ui.RoleGroup).Label(title)
			section.Trigger.Controls(panel)
			body(panel)
		})
	})
}

func (k *Form) Rail(_ *ui.Context, label string, active func() string, sections []FormSection, onSelect func(string)) {
	rail := k.look.Rail
	widgetpaint.Paint(ui.Column().Style(s.Width(rail.Width), s.Gap(4)).Label(label), rail).Children(func() {
		for _, section := range sections {
			selected := func() bool { return active != nil && section.ID == active() }
			normal, selectedStyle := k.look.RailItem, k.look.SelectedRailItem
			current := func() theme.WidgetStyle {
				if selected() {
					return selectedStyle
				}
				return normal
			}
			button := ui.ButtonBase().Key(section.ID).Label(section.Label).Checked(selected).
				Style(s.Width(s.Fill), s.Cursor(s.CursorPointer), s.Dynamic(func() s.Attr {
					skin := current()
					return s.Of(s.MinHeight(skin.Height), widgetpaint.Attrs(skin), s.X(skin.TranslateX), s.Y(skin.TranslateY))
				}))
			widgetpaint.Animate(button, normal, k.look.TransitionMs)
			button.Children(func() {
				ui.Row().Style(s.Width(s.Fill)).Children(func() {
					ui.Text(section.Label).PassThrough(true).
						Style(s.MinWidth(0), s.Wrap(true), s.Dynamic(func() s.Attr { return widgetpaint.Text(current()) }))
				})
			})
			if onSelect != nil {
				button.OnClick(func() { onSelect(section.ID) })
			}
		}
	})
}

func formText(_ *ui.Context, label string, skin theme.WidgetStyle) ui.Element {
	if skin.Uppercase {
		label = strings.ToUpper(label)
	}
	return ui.Text(label).Style(widgetpaint.Text(skin))
}

func (k *Form) Label(c *ui.Context, label string) ui.Element {
	return formText(c, label, k.look.Label)
}

type FormRowOptions struct {
	Stacked bool
	Last    bool
	Detail  bool
}

// Row lays out a setting and its control with the theme's row padding and divider.
func (k *Form) Row(_ *ui.Context, options FormRowOptions) ui.Element {
	style := k.look.Row
	if options.Last {
		style.Padding[2], style.BorderWidth, style.BorderWidths = 0, 0, nil
	}
	var field ui.Element
	if options.Stacked {
		field = ui.Column().Style(s.Gap(6))
	} else {
		field = ui.Row().Style(s.GapX(12), s.GapY(8), s.Wrap(true), s.Align(s.Center), s.Justify(s.SpaceBetween))
	}
	field = widgetpaint.Paint(field.Style(s.AlignSelf(s.Stretch), s.MinWidth(0), s.MinHeight(style.Height)), style)
	if options.Detail {
		field.Style(s.MarginStart(18))
	}
	return field
}

// FieldLabel shows a setting name and an optional expandable description.
func (k *Form) FieldLabel(c *ui.Context, label, helpLabel, description string) ui.Element {
	return k.FieldLabelWithAction(c, label, helpLabel, description, nil)
}

// InlineLabel keeps nine ems for the label before its row wraps the control.
func (k *Form) InlineLabel(c *ui.Context, label, helpLabel, description string) ui.Element {
	basis := 9 * k.look.Row.Size
	return k.FieldLabel(c, label, helpLabel, description).
		Style(s.Basis(basis), s.Grow(1), s.NoShrink(true), s.MaxWidth(s.Percent(100)))
}

// FieldLabelWithAction puts optional content under a help disclosure.
func (k *Form) FieldLabelWithAction(c *ui.Context, label, helpLabel, description string, action func()) ui.Element {
	if description == "" && action == nil {
		return k.Label(c, label).Style(s.MinWidth(0), s.Wrap(true))
	}
	column := ui.Column().Style(s.MinWidth(0), s.Gap(4))
	open := ui.NewSignal(false)
	column.Children(func() {
		ui.Row().Style(s.Wrap(true), s.MinWidth(0), s.GapX(6), s.GapY(4), s.Align(s.Center)).Children(func() {
			k.Label(c, label).Style(s.MinWidth(0), s.Wrap(true))
			k.helpButton(c, helpLabel, open)
		})
		ui.Show(open, func() {
			if description != "" {
				formText(c, description, k.look.Description).Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true))
			}
			if action != nil {
				action()
			}
		})
	})
	return column
}

func (k *Form) Help(c *ui.Context, label string, open *ui.Signal[bool], help string) {
	ui.Column().Style(s.Gap(4)).Children(func() {
		k.helpButton(c, label, open)
		ui.Show(open, func() { formText(c, help, k.look.HelpText).Style(s.LineHeight(1.5)) })
	})
}

func (k *Form) helpButton(_ *ui.Context, label string, open *ui.Signal[bool]) {
	normal, hover := k.look.HelpButton, k.look.HelpHover
	control := ui.ButtonBase().Label(label).Expanded(open).FocusRing(true).
		Style(s.NoShrink(true), s.Cursor(s.CursorPointer), s.Width(normal.Width), s.Height(normal.Height),
			s.AlignSelf(s.Start), s.Align(s.Center), s.Justify(s.Center), widgetpaint.State(s.Hover, hover)).
		OnClick(func() { open.Set(!open.Peek()) })
	widgetpaint.Paint(control, normal).Children(func() {
		ui.Icon(helpGlyph).Style(s.Width(15), s.Height(15), s.TextColor(widgetpaint.Color(normal.Text))).PassThrough(true)
	})
}

// WithRecipe binds the scoped paint to a copy, retaining the host layout.
// A nil kit keeps the widget catalog in charge of all paint.
func (k *Form) WithRecipe(kit *controls.Kit) *Form {
	if k.recipe == kit {
		return k
	}
	bound := *k
	bound.recipe = kit
	return &bound
}
