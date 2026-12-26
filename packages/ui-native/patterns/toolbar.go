// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// Toolbar owns only paint. The host supplies navigation, commands, search
// state and the contents below the bar.
type Toolbar struct{ look theme.ToolbarAppearance }

// NewToolbar binds the host font and material opacity to a private copy.
func NewToolbar(appearance theme.ToolbarAppearance, font string, opacity func() int) *Toolbar {
	font = strings.TrimSpace(font)
	if font != "" || opacity != nil {
		for _, part := range []**theme.WidgetStyle{&appearance.Hover, &appearance.Pressed, &appearance.SelectedHover, &appearance.SelectedPressed} {
			if *part != nil {
				skin := widgetpaint.WithHost(**part, font, opacity)
				*part = &skin
			}
		}
		for _, part := range []*theme.WidgetStyle{
			&appearance.Navigation,
			&appearance.NavigationButton,
			&appearance.NavigationSelected,
			&appearance.NavigationTitle,
			&appearance.NavigationIcon,
			&appearance.PickerTrigger,
			&appearance.Batch,
			&appearance.BatchSelect,
			&appearance.BatchCount,
			&appearance.BatchAction,
			&appearance.RailItem,
			&appearance.RailSelected,
			&appearance.Empty,
			&appearance.Menu.Root.Panel, &appearance.Menu.Root.Item, &appearance.Menu.Root.ActiveItem,
			&appearance.Menu.Submenu.Panel, &appearance.Menu.Submenu.Item, &appearance.Menu.Submenu.ActiveItem,
			&appearance.Frame,
			&appearance.Row,
			&appearance.Title,
			&appearance.Button,
			&appearance.Selected,
			&appearance.Panel,
			&appearance.Jump,
			&appearance.JumpHover,
			&appearance.Search,
			&appearance.Filters,
			&appearance.Filter,
			&appearance.SelectedFilter,
			&appearance.Clear,
			&appearance.ClearIcon,
			&appearance.Query.Field,
			&appearance.Query.Placeholder,
			&appearance.Query.Icon,
			&appearance.PanelQuery.Field,
			&appearance.PanelQuery.Placeholder,
			&appearance.PanelQuery.Icon,
			&appearance.ContentQuery.Field,
			&appearance.ContentQuery.Placeholder,
			&appearance.ContentQuery.Icon,
			&appearance.RailQuery.Field,
			&appearance.RailQuery.Placeholder,
			&appearance.RailQuery.Icon,
			&appearance.PopupQuery.Field,
			&appearance.PopupQuery.Placeholder,
			&appearance.PopupQuery.Icon,
		} {
			*part = widgetpaint.WithHost(*part, font, opacity)
		}
	}
	return &Toolbar{look: appearance}
}

type ToolbarAction struct {
	Icon     *ui.SVG
	Label    string
	Active   bool
	Disabled bool
	Run      func()
}

type ToolbarOptions struct {
	// GroupStarts contains zero-based indexes of the first command after a gap.
	// ActionMounted supplies an anchor for a host-owned popover.
	GroupStarts   []int
	Dense         bool
	ActionMounted func(index int, button ui.Element)
	Title         string
	Draggable     bool
	Leading       *ToolbarAction
	Actions       []ToolbarAction
}

// Header observes the toolbar state separately from the optional body.
// Changing a command leaves any focused input and its composition mounted.
func (k *Toolbar) Header(c *ui.Context, read func() ToolbarOptions, body func()) {
	style := k.look.Frame
	frame := widgetpaint.Paint(ui.Column().Style(s.Gap(style.RowGap)), style)
	if k.look.Console {
		frame.Material(consoleGrid{base: widgetpaint.Color(style.Fill), ink: widgetpaint.Color(style.Text)})
	}
	frame.Children(func() {
		ui.Dynamic(func() { k.draw(c, read(), style) })
		if body != nil {
			body()
		}
	})
}

func (k *Toolbar) draw(c *ui.Context, options ToolbarOptions, style theme.WidgetStyle) {
	size := c.Size()
	count := len(options.Actions)
	gap := float32(4)
	if options.Dense {
		gap = 2
	}
	groups := make(map[int]bool)
	for _, i := range options.GroupStarts {
		if i > 0 && i < count {
			groups[i] = true
		}
	}
	if options.Leading != nil {
		count++
	}
	limit := func() float32 {
		if count == 0 {
			return 0
		}
		return max(22, (size.Get().Width-style.Padding[1]-style.Padding[3]-60-gap*float32(count-1)-(gap+4)*float32(len(groups)))/float32(count))
	}
	top := k.look.Row
	widgetpaint.Paint(ui.Row().Style(s.Width(s.Percent(100)), s.Height(top.Height), s.Gap(8), s.Align(s.Center)), top).Children(func() {
		if options.Leading != nil {
			k.drawAction(c, *options.Leading, limit)
		}
		title := k.look.Title
		dragArea := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Percent(100)), s.Align(s.Center))
		if options.Draggable {
			dragArea.DragWindow().Style(s.Cursor(s.CursorGrab))
		}
		dragArea.Children(func() {
			if k.look.Console && options.Leading == nil {
				ui.Box().PassThrough(true).Style(s.Width(22), s.Height(16), s.MarginEnd(7), s.NoShrink(true)).
					Hidden(func() bool { return size.Get().Width < 165+float32(count)*(k.look.Button.Width+4) }).
					Material(consoleMark{ink: widgetpaint.Color(style.Text)})
			}
			widgetpaint.Paint(ui.Box().PassThrough(true), title).Children(func() {
				formText(c, options.Title, title).Style(s.MaxWidth(320), s.SingleLine(true)).PassThrough(true)
			})
		})
		ui.Row().Style(s.Gap(gap), s.Align(s.Center)).Children(func() {
			for i, action := range options.Actions {
				if groups[i] {
					ui.Box().Style(s.Width(4)).PassThrough(true)
				}
				button := k.drawAction(c, action, limit)
				if options.ActionMounted != nil {
					options.ActionMounted(i, button)
				}
			}
		})
	})
}

func (k *Toolbar) drawAction(c *ui.Context, action ToolbarAction, limit func() float32) ui.Element {
	button := k.iconButton(c, action.Icon, action.Label, action.Active, action.Disabled, limit)
	if action.Run != nil {
		button.OnClick(action.Run)
	}
	return button
}

func (k *Toolbar) IconButton(c *ui.Context, icon *ui.SVG, label string, active, disabled bool) ui.Element {
	return k.iconButton(c, icon, label, active, disabled, nil)
}

func toolbarInk(rest, active theme.WidgetStyle) s.Attr {
	var attrs []s.Attr
	if active.Text[3] != 0 {
		attrs = append(attrs, s.TextColor(widgetpaint.Color(active.Text)))
	}
	if rest.Gradient != nil && active.Gradient == nil {
		attrs = append(attrs, ui.GradientFill(nil))
	}
	return s.Of(attrs...)
}

func (k *Toolbar) iconButton(c *ui.Context, icon *ui.SVG, label string, active, disabled bool, limit func() float32) ui.Element {
	style, hover, pressed := k.look.Button, k.look.Hover, k.look.Pressed
	if active {
		style, hover, pressed = k.look.Selected, k.look.SelectedHover, k.look.SelectedPressed
	}
	cursor := s.CursorPointer
	if disabled {
		cursor = s.CursorDefault
	}
	button := ui.ButtonBase().Label(label).Tooltip(label).AccessSelected(active).Disabled(disabled).
		Style(s.Cursor(cursor)).FocusRing(true)
	if hover != nil {
		button.Style(widgetpaint.State(s.Hover, *hover, toolbarInk(style, *hover)))
	}
	if pressed != nil {
		button.Style(widgetpaint.State(s.Pressed, *pressed, toolbarInk(style, *pressed)))
	}
	widgetpaint.Animate(button, style, k.look.TransitionMs)
	if ms := k.look.TransitionMs; ms > 0 {
		button.Style(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: time.Duration(ms) * time.Millisecond}, Pose: true}))
	}
	widgetpaint.Paint(button.Style(s.Width(style.Width), s.Height(style.Height), s.TextColor(widgetpaint.Color(style.Text))), style).Style(s.X(style.TranslateX), s.Y(style.TranslateY))
	if limit != nil {
		button.Style(s.Dynamic(func() s.Attr {
			if maximum := limit(); maximum > 0 && maximum < style.Width {
				return s.Of(s.Width(maximum), s.PaddingX(0))
			}
			return s.Width(style.Width)
		}))
	}
	button.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.Width(16), s.Height(16)).PassThrough(true)
		} else {
			formText(c, label, style)
		}
	})
	return button
}

func (k *Toolbar) ScrollToTopButton(_ *ui.Context, label string) ui.Element {
	style := k.look.Jump
	hover := k.look.JumpHover
	button := ui.ButtonBase().Style(s.Width(style.Width), s.Height(style.Height), s.Cursor(s.CursorPointer)).
		Label(label).Tooltip(label).FocusRing(true)
	style = widgetpaint.Animate(button, style, k.look.TransitionMs)
	return widgetpaint.Paint(button, style).Style(widgetpaint.State(s.Hover, hover), widgetpaint.State(s.FocusVisible, hover)).Draw(func(p *ui.Painter, bounds ui.Rect) {
		x, y := bounds.X+bounds.W/2, bounds.Y+bounds.H/2
		ink := widgetpaint.Color(style.Text)
		if p.Hovered() || button.FocusVisible() {
			ink = widgetpaint.Color(hover.Text)
		}
		var arrow ui.Path
		arrow.MoveTo(x-4.7, y).LineTo(x, y-4.7).LineTo(x+4.7, y)
		arrow.MoveTo(x, y-4.7).LineTo(x, y+4.7)
		p.StrokePath(&arrow, 1.33, ink)
	})
}

// WindowContent paints the material behind the main panel of a desktop window.
func (k *Toolbar) WindowContent(_ *ui.Context, body func()) ui.Element {
	material := k.look.Panel
	background := s.Background(widgetpaint.Color(material.Fill))
	if fill := widgetpaint.MaterialColorReader(material.Fill, material.FillRange, material.MaterialOpacity()); fill != nil {
		background = s.Background(fill)
	}
	panel := ui.Column().Style(s.Width(s.Percent(100)), s.Grow(1), s.MinHeight(0),
		background)
	panel.Children(body)
	return panel
}
