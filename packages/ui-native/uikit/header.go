package uikit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

var headerIcons = map[string]*ui.SVG{
	"back": icon("ChevronLeft"), "forward": chevronRight, "pin": icon("Pin"), "unpin": icon("PinOff"),
	"search": icon("Search"), "settings": icon("Settings"), "emoji": icon("Smile"),
	"tag": icon("Tag"), "clear": icon("Trash2"), "hide": closeIcon,
	"reveal": icon("Eye"), "conceal": icon("EyeOff"),
	"add": icon("Plus"), "edit": icon("Pencil"),
	"transform": icon("CaseSensitive"), "qr": icon("QrCode"),
	"scan": icon("Scan"), "open": icon("ExternalLink"),
	"list": icon("List"), "collapse": icon("ListCollapse"), "manage": icon("ListChecks"),
	"done": icon("Check"), "more": icon("Ellipsis"),
}

type HeaderAction struct {
	Icon     string
	Label    string
	Active   bool
	Disabled bool
	Run      func()
}

type HeaderFilter struct {
	ID    string
	Label string
}

type HeaderChrome struct {
	Title     string
	Draggable bool
	Back      *HeaderAction
	Actions   []HeaderAction
}

type HeaderOptions struct {
	Title       string
	Draggable   bool
	Back        *HeaderAction
	Actions     []HeaderAction
	Chrome      func() HeaderChrome
	Query       *ui.Signal[string]
	ShowSearch  func() bool
	Placeholder string
	Filters     []HeaderFilter
	Filter      *ui.Signal[string]
	FocusQuery  *ui.Signal[bool]
	OnQueryEdit func(composing bool)
	OnQueryKey  func(ui.TextKey) bool
	QueryFocus  func(bool)
	QueryPopup  func(ui.Element)
}

func (k Kit) Header(c *ui.Context, options HeaderOptions) {
	style := k.style("header")
	paint(ui.Column().Style(s.Gap(style.RowGap)), style).Children(func() {
		if options.Chrome == nil {
			k.headerToolbar(c, HeaderChrome{Title: options.Title, Draggable: options.Draggable, Back: options.Back, Actions: options.Actions}, style)
		} else {
			ui.Dynamic(func() { k.headerToolbar(c, options.Chrome(), style) })
		}
		if options.ShowSearch == nil {
			k.ClipboardSearch(c, options)
		} else {
			ui.Show(options.ShowSearch, func() { k.ClipboardSearch(c, options) })
		}
	})
}

func (k Kit) headerToolbar(c *ui.Context, options HeaderChrome, style theme.WidgetStyle) {
	size := c.Size()
	count := len(options.Actions)
	if options.Back != nil {
		count++
	}
	limit := func() float32 {
		if count == 0 {
			return 0
		}
		return max(22, (size.Get().Width-style.Padding[1]-style.Padding[3]-60-4*float32(count-1))/float32(count))
	}
	top := k.style("headerTop")
	paint(ui.Row().Style(s.Width(s.Percent(100)), s.Height(top.Height), s.Gap(8), s.Align(s.Center)), top).Children(func() {
			if options.Back != nil {
				k.headerAction(c, *options.Back, limit)
			}
			title := k.style("headerTitle")
			dragArea := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Percent(100)), s.Align(s.Center))
			if options.Draggable {
				dragArea.DragWindow().Style(s.Cursor(s.CursorGrab))
			}
			dragArea.Children(func() {
				paint(ui.Box().PassThrough(true), title).Children(func() {
					text(c, options.Title, title).Style(s.MaxWidth(320), s.SingleLine(true)).PassThrough(true)
				})
			})
			ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
				for _, action := range options.Actions {
					k.headerAction(c, action, limit)
				}
			})
	})
}

func (k Kit) headerAction(c *ui.Context, action HeaderAction, limit func() float32) {
	button := k.iconButton(c, action.Icon, action.Label, action.Active, action.Disabled, limit)
	if action.Run != nil {
		button.OnClick(action.Run)
	}
}

func (k Kit) IconButton(c *ui.Context, name, label string, active, disabled bool) ui.Element {
	return k.iconButton(c, name, label, active, disabled, nil)
}

func (k Kit) iconButton(c *ui.Context, name, label string, active, disabled bool, limit func() float32) ui.Element {
	widget := "headerButton"
	if active {
		widget += "Active"
	}
	style := k.style(widget)
	button := ui.ButtonBase().Label(label).Tooltip(label).AccessSelected(active).Disabled(disabled).
		Style(s.Cursor(actionCursor(disabled))).FocusRing(true)
	style = k.buttonInteraction(button, widget, style)
	k.paintTranslated(button.Style(s.Width(style.Width), s.Height(style.Height), s.TextColor(styleColor(style.Text))), style)
	if limit != nil {
		button.Style(s.Dynamic(func() s.Attr {
			if maximum := limit(); maximum > 0 && maximum < style.Width {
				return s.Of(s.Width(maximum), s.PaddingX(0))
			}
			return s.Width(style.Width)
		}))
	}
	button.Children(func() {
		if image := headerIcons[name]; image != nil {
			ui.Icon(image).Style(s.Width(16), s.Height(16)).PassThrough(true)
		} else {
			text(c, label, style)
		}
	})
	return button
}

func (k Kit) ScrollToTopButton(_ *ui.Context, label string) ui.Element {
	style := k.style("scrollToTop")
	hover := k.style("scrollToTopHover")
	button := ui.ButtonBase().Style(s.Width(style.Width), s.Height(style.Height), s.Cursor(s.CursorPointer)).
		Label(label).Tooltip(label).FocusRing(true)
	style = k.animatePaint(button, style)
	return paint(button, style).Style(s.Hover(widgetPaint(hover)), s.FocusVisible(widgetPaint(hover))).Draw(func(p *ui.Painter, bounds ui.Rect) {
		x, y := bounds.X+bounds.W/2, bounds.Y+bounds.H/2
		ink := styleColor(style.Text)
		if p.Hovered() || button.FocusVisible() {
			ink = styleColor(hover.Text)
		}
		var arrow ui.Path
		arrow.MoveTo(x-4.7, y).LineTo(x, y-4.7).LineTo(x+4.7, y)
		arrow.MoveTo(x, y-4.7).LineTo(x, y+4.7)
		p.StrokePath(&arrow, 1.33, ink)
	})
}

// ClipboardSearch draws the main clipboard search field and its content filters.
func (k Kit) ClipboardSearch(c *ui.Context, options HeaderOptions) {
	if options.Query == nil {
		return
	}
	style := k.style("headerSearch")
	paint(ui.Column(), style).Style(s.MarginTop(style.MarginTop)).Children(func() {
		k.searchField(c, options, "header")
		if len(options.Filters) == 0 || options.Filter == nil {
			return
		}
		filters := k.style("headerFilters")
		paint(ui.Row().Style(s.Overflow(s.ScrollX), s.Width(s.Percent(100)), s.Gap(filters.ColumnGap), s.Align(s.Center)), filters).Children(func() {
			for _, filter := range options.Filters {
				selected := func() bool { return options.Filter.Get() == filter.ID }
				style, active := k.style("headerFilter"), k.style("headerFilterSelected")
				appearance := func() theme.WidgetStyle {
					if selected() {
						return active
					}
					return style
				}
				button := ui.ButtonBase().Label(filter.Label).AccessSelected(selected).Style(s.Cursor(s.CursorPointer))
				k.animatePaint(button, style)
				button.Style(s.Dynamic(func() s.Attr {
					current, palette := appearance(), c.Theme()
					fill := styleColor(current.Fill)
					if fill.A == 0 {
						fill = palette.Surface
					}
					strength := float32(.45)
					if selected() {
						strength = .25
					}
					return s.Of(widgetPaint(current), s.Height(current.Height), s.Hover(s.Background(fill.Mix(palette.Selection, strength))),
						s.Pressed(s.Background(fill.Mix(palette.Selection, .8))))
				})).Children(func() {
					text(c, filter.Label, style).Style(s.TextColor(func() s.Color { return styleColor(appearance().Text) }))
				}).OnClick(func() {
					if selected() {
						options.Filter.Set("")
					} else {
						options.Filter.Set(filter.ID)
					}
				})
			}
		})
	})
}

// CharacterSearch draws an accessible field for finding emoji and Unicode symbols.
func (k Kit) CharacterSearch(c *ui.Context, query *ui.Signal[string], label string, onEdit func(composing bool)) {
	if query != nil {
		k.searchField(c, HeaderOptions{Query: query, Placeholder: label, OnQueryEdit: onEdit}, "character")
	}
}

func (k Kit) searchField(c *ui.Context, options HeaderOptions, prefix string) *ui.TextInputElement {
	var input *ui.TextInputElement
	field := k.style(prefix + "Input")
	ui.Box().Style(s.Height(field.Height)).Children(func() {
		input = ui.TextInputBase(options.Query).Placeholder(options.Placeholder)
		fieldElement := input.Element.Label(options.Placeholder).Style(s.Width(s.Percent(100)), s.Height(s.Percent(100)))
		placeholder := k.style(prefix + "InputPlaceholder")
		styledText(paintTextField(fieldElement, field), field).Style(s.PlaceholderColor(styleColor(placeholder.Text)))
		if options.OnQueryKey != nil {
			input.OnTextKey(options.OnQueryKey)
		}
		if options.QueryFocus != nil {
			input.OnFocus(options.QueryFocus)
		}
		if options.FocusQuery != nil {
			ui.Watch(options.FocusQuery.Get, func(focus, _ bool) {
				if focus {
					input.Focus()
					options.FocusQuery.Set(false)
				}
			})
		}
		if options.OnQueryEdit != nil {
			type edit struct {
				text      string
				composing bool
			}
			ui.Watch(func() edit { return edit{options.Query.Get(), input.Composing()} },
				func(value, _ edit) { options.OnQueryEdit(value.composing) })
		}
		icon := k.style(prefix + "InputIcon")
		if prefix == string(TagContentsSearch) {
			icon.Left = max(0, icon.Left-3)
		}
		ui.Icon(headerIcons["search"]).Style(s.Position(s.Absolute), s.Left(icon.Left), s.Top((field.Height-icon.Height)/2),
			s.Width(icon.Width), s.Height(icon.Height), s.TextColor(styleColor(icon.Text))).PassThrough(true)
		if options.QueryPopup != nil {
			options.QueryPopup(fieldElement)
		}
	})
	return input
}
