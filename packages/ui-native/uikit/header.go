package uikit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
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
	k.drawHeader(func(style theme.WidgetStyle) {
		if options.Chrome == nil {
			k.headerToolbar(c, HeaderChrome{Title: options.Title, Draggable: options.Draggable, Back: options.Back, Actions: options.Actions}, style)
		} else {
			ui.Dynamic(func() { k.headerToolbar(c, options.Chrome(), style) })
		}
	}, func() {
		if options.ShowSearch == nil {
			k.ClipboardSearch(c, options)
		} else {
			ui.Show(options.ShowSearch, func() { k.ClipboardSearch(c, options) })
		}
	})
}

// HeaderWithBody keeps the compatibility shell paint while the caller owns
// the controls beneath the window toolbar.
func (k Kit) HeaderWithBody(c *ui.Context, chrome func() HeaderChrome, body func()) {
	k.drawHeader(func(style theme.WidgetStyle) {
		ui.Dynamic(func() { k.headerToolbar(c, chrome(), style) })
	}, body)
}

func (k Kit) drawHeader(toolbar func(theme.WidgetStyle), body func()) {
	style := k.style("header")
	paint(ui.Column().Style(s.Gap(style.RowGap)), style).Children(func() {
		toolbar(style)
		body()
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
	return paint(button, style).Style(widgetStatePaint(s.Hover, hover), widgetStatePaint(s.FocusVisible, hover)).Draw(func(p *ui.Painter, bounds ui.Rect) {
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
	appearance := k.ClipboardSearchAppearance(c)
	frame := ui.Column()
	appearance.Frame(frame)
	frame.Children(func() {
		controls.SearchField(options.Query, searchOptions(options), appearance.Field)
		if len(options.Filters) == 0 || options.Filter == nil {
			return
		}
		filters := make([]controls.FilterOption, len(options.Filters))
		for index, filter := range options.Filters {
			filters[index] = controls.FilterOption{ID: filter.ID, Label: filter.Label}
		}
		controls.FilterGroup(options.Filter, filters, appearance.Filters)
	})
}

type ClipboardSearchAppearance struct {
	Frame   func(ui.Element)
	Field   controls.SearchFieldAppearance
	Filters controls.FilterGroupAppearance
}

// ClipboardSearchAppearance adapts the existing desktop paint to the shared
// search field and filter group.
func (k Kit) ClipboardSearchAppearance(c *ui.Context) ClipboardSearchAppearance {
	frame, filters := k.style("headerSearch"), k.style("headerFilters")
	return ClipboardSearchAppearance{
		Frame: func(element ui.Element) {
			paint(element, frame).Style(s.MarginTop(frame.MarginTop))
		},
		Field: k.searchFieldAppearance("header"),
		Filters: controls.FilterGroupAppearance{
			Group: func(row ui.Element) { paint(row.Style(s.Gap(filters.ColumnGap)), filters) },
			Choice: func(button ui.Element, filter controls.FilterOption, selected func() bool) {
				style, active := k.style("headerFilter"), k.style("headerFilterSelected")
				appearance := func() theme.WidgetStyle {
					if selected() {
						return active
					}
					return style
				}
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
				})
			},
		},
	}
}

// CharacterSearch draws an accessible field for finding emoji and Unicode symbols.
func (k Kit) CharacterSearch(c *ui.Context, query *ui.Signal[string], label string, onEdit func(composing bool)) {
	if query != nil {
		k.searchField(c, HeaderOptions{Query: query, Placeholder: label, OnQueryEdit: onEdit}, "character")
	}
}

func searchOptions(options HeaderOptions) controls.SearchFieldOptions {
	return controls.SearchFieldOptions{
		Label: options.Placeholder, Placeholder: options.Placeholder,
		Focus: options.FocusQuery, OnEdit: options.OnQueryEdit, OnKey: options.OnQueryKey,
		OnFocus: options.QueryFocus, Popup: options.QueryPopup,
	}
}

func (k Kit) searchField(_ *ui.Context, options HeaderOptions, prefix string) *ui.TextInputElement {
	return controls.SearchField(options.Query, searchOptions(options), k.searchFieldAppearance(prefix))
}

func (k Kit) searchFieldAppearance(prefix string) controls.SearchFieldAppearance {
	field := k.style(prefix + "Input")
	placeholder, icon := k.style(prefix+"InputPlaceholder"), k.style(prefix+"InputIcon")
	if prefix == string(TagContentsSearch) {
		icon.Left = max(0, icon.Left-3)
	}
	return controls.SearchFieldAppearance{
		Frame: func(box ui.Element) { box.Style(s.Height(field.Height)) },
		Input: func(element ui.Element) {
			styledText(paintTextField(element, field), field).Style(s.PlaceholderColor(styleColor(placeholder.Text)))
		},
		Icon: func() {
			ui.Icon(headerIcons["search"]).Style(s.Position(s.Absolute), s.Left(icon.Left), s.Top((field.Height-icon.Height)/2),
				s.Width(icon.Width), s.Height(icon.Height), s.TextColor(styleColor(icon.Text))).PassThrough(true)
		},
	}
}
