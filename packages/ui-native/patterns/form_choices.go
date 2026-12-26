// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"math"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/desktoprecipe"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func hasDesktopPaint(k *controls.Kit) bool {
	if k == nil {
		return false
	}
	id, _ := k.DesktopPreset()
	return desktoprecipe.HasDesign(id)
}

// Choices shows wrapping cards or a single segmented row. The caller owns
// selection and can defer a change until it has been confirmed.
func (k *Form) Choices(_ *ui.Context, label string, active func() string, options []controls.RadioOption, segmented bool, disabled func() bool, selectValue func(string)) {
	style, layout := k.look.Cards, choiceWrap
	var segmentWidth float32
	if segmented {
		// A segmented row shares the available space. Size every segment
		// for the longest label in either state before allowing it to shrink.
		segmentWidth = 64
		for _, option := range options {
			segmentWidth = max(segmentWidth, choiceWidth(option.Label, k.look.Segment), choiceWidth(option.Label, k.look.SelectedSegment))
		}
		segmentWidth = float32(math.Ceil(float64(segmentWidth)))
		style, layout = k.look.Segments, choiceSegment
	}
	row := ui.Row().Role(ui.RoleGroup).Label(label).
		Style(s.Align(s.Stretch), s.Gap(style.ColumnGap), s.MinWidth(0), s.MaxWidth(s.Percent(100)))
	if !segmented {
		row.Style(s.Width(s.Fill), s.Wrap(true))
	}
	widgetpaint.Paint(row, style).Children(func() {
		for _, option := range options {
			k.choiceButton(active, option, layout, segmentWidth, disabled, selectValue)
		}
	})
}

// ChoiceCard places a single option in a caller-sized grid cell. The
// enclosing group owns its accessible label and column layout.
func (k *Form) ChoiceCard(active func() string, option controls.RadioOption, disabled func() bool, onSelect func(string)) {
	k.choiceButton(active, option, choiceCell, 0, disabled, onSelect)
}

type choiceLayout uint8

const (
	choiceCell choiceLayout = iota
	choiceWrap
	choiceSegment
)

func choiceWidth(text string, style theme.WidgetStyle) float32 {
	if style.Uppercase {
		text = strings.ToUpper(text)
	}
	return ui.ShapeText(text, widgetpaint.Text(style), 0).Width + style.Padding[1] + style.Padding[3] + horizontalBorders(style)
}

func (k *Form) choiceButton(active func() string, option controls.RadioOption, layout choiceLayout, segmentWidth float32, disabled func() bool, onSelect func(string)) {
	normal, selectedStyle, hover := k.look.Card, k.look.SelectedCard, k.look.CardHover
	if layout == choiceSegment {
		normal, selectedStyle, hover = k.look.Segment, k.look.SelectedSegment, k.look.SegmentHover
	}
	selected := func() bool { return active != nil && option.Value == active() }
	unavailable := func() bool { return option.Disabled || disabled != nil && disabled() }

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
	context := ui.Current()
	useRecipe := k.recipe != nil && layout != choiceSegment
	if useRecipe {
		// Desktop designs distinguish small choice buttons from content cards.
		// Leave the generic, contrast-aware card path available on request.
		useRecipe = !hasDesktopPaint(k.recipe) || context.Preferences().HighContrast
	}
	if layout == choiceSegment {
		button.Style(s.Width(segmentWidth), s.Shrink(1))
	}
	if layout == choiceWrap {
		// Use the unwrapped label to choose a row, then allow text to wrap within a full-width card.
		button.Style(s.Basis(func() float32 {
			style := current()
			if useRecipe {
				style.BorderWidths, style.BorderWidth = nil, k.recipe.SurfaceBorderWidth(context)
			}
			return choiceWidth(option.Label, style)
		}), s.NoShrink(true))
	}
	if useRecipe {
		k.recipe.PaintCard(context, button, selected, true)
		button.Style(s.Dynamic(func() s.Attr {
			skin := current()
			return s.Of(s.MinHeight(skin.Height), s.Padding(skin.Padding[0], skin.Padding[1:]...))
		}))
	} else {
		button.Style(s.Dynamic(func() s.Attr {
			skin := current()
			attrs := s.Of(s.MinHeight(skin.Height), widgetpaint.Attrs(skin), s.TextColor(widgetpaint.Color(skin.Text)))
			if !selected() && !unavailable() {
				attrs = s.Of(attrs, s.Hover(widgetpaint.Attrs(hover), s.TextColor(widgetpaint.Color(hover.Text))))
			}
			// A disabled opacity override would suppress MyGo's built-in dimming.
			return attrs
		}))
	}
	widgetpaint.Animate(button, normal, k.look.TransitionMs)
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
			if !selected() && !unavailable() {
				onSelect(option.Value)
			}
		})
	}
}
