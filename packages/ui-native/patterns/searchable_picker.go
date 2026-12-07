package patterns

import (
	"time"

	"github.com/egoist/mygo/ui"
)

type PickerStyle struct {
	Radius     float32
	Selection  ui.Color
	Transition time.Duration
}

type PickerItem struct {
	Label, Detail string
}

type PickerResultsOptions struct {
	RenderRow   func(index int, item PickerItem, active bool) ui.Element
	Style       PickerStyle
	Label       string
	Count       int
	Selected    *int
	Disabled    bool
	Item        func(index int) (PickerItem, bool)
	Key         func(index int) any
	OnHighlight func(index int)
	OnActivate  func(index int)
	Empty       func()
}

// PickerQuery keeps text and composition owned by the caller.
func PickerQuery(c *ui.Context, value *string, label string, style PickerStyle) ui.Element {
	field := ui.TextInputBase(c, value).FillWidth().Height(36).Label(label).Placeholder(label)
	palette := c.Theme()
	border, foreground := palette.Border, palette.Text
	if *value == "" && !field.Composing() {
		foreground = palette.TextMuted
	}
	if field.Focused() {
		border = palette.Accent
	}
	return field.Padding(0, 12).Radius(style.Radius).
		Background(palette.Surface).Border(1, border).TextColor(foreground).FontSize(14)
}

func PickerRow(c *ui.Context, item PickerItem, selected bool, style PickerStyle) ui.Element {
	palette := c.Theme()
	row := ui.Column(c).FillWidth().Height(48).Gap(2).Selected(selected).Cursor(ui.CursorPointer)
	fill := ui.Color{}
	if selected || row.Hovered() {
		fill = style.Selection
	}
	if style.Transition > 0 {
		fill = row.AnimateColor("deziro-fill", fill, ui.Animation{Duration: style.Transition})
	}
	row.Background(fill).Border(0, ui.Color{}).Radius(min(8, style.Radius)).Padding(6, 12, 6, 12).
		Opacity(1).Children(func() {
		ui.Text(c, item.Label).FontSize(13).TextColor(palette.Text).SingleLine()
		ui.Text(c, item.Detail).FontSize(11).TextColor(palette.TextMuted).SingleLine()
	})
	return row
}

// PickerResults draws a virtualized set of labeled actions. The caller owns
// filtering, the selected index and the lifetime of each result. Activation
// is delivered after the rows have finished building.
func PickerResults(c *ui.Context, state *ui.ListState, options PickerResultsOptions) ui.Element {
	state.Selected, state.Key = options.Selected, options.Key
	state.Label = func(index int) string {
		item, _ := options.Item(index)
		return item.Label
	}
	palette := c.Theme()
	listTheme := *palette
	listTheme.Accent, listTheme.AccentText, listTheme.SurfaceHover = ui.Color{}, palette.Text, ui.Color{}
	c.SetTheme(&listTheme)
	clicked := -1
	list := ui.List(c, state, options.Count, func(index int) {
		item, current := options.Item(index)
		if !current {
			return
		}

		selected := options.Selected != nil && *options.Selected == index
		var row ui.Element
		if options.RenderRow != nil {
			row = options.RenderRow(index, item, selected)
		} else {
			row = PickerRow(c, item, selected, options.Style)
		}
		row.Role(ui.RoleButton).Label(item.Label).Description(item.Detail)
		if options.Disabled {
			return
		}
		if options.OnHighlight != nil {
			if _, _, over := row.PointerPosition(); over {
				options.OnHighlight(index)
			}
		}
		if row.Clicked() && row.ClickModifiers() == 0 {
			clicked = index
		}
	}).Grow(1).Label(options.Label).Disabled(options.Disabled)
	if options.Count == 0 && options.Empty != nil {
		list.Children(options.Empty)
	}
	c.SetTheme(palette)

	if !options.Disabled && options.OnActivate != nil {
		if clicked >= 0 {
			options.OnActivate(clicked)
		} else if list.Submitted() && options.Selected != nil {
			options.OnActivate(*options.Selected)
		}
	}
	return list
}
