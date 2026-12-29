package controls

import (
	"slices"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/material"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/menutree"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/modal"
)

// WithOpaqueOverlays selects the fallback for hosts that disable backdrop effects on themed surfaces.
func (k Kit) WithOpaqueOverlays() Kit {
	k.opaqueOverlays = true
	return k
}

// OpaqueOverlays reports whether the host requested solid overlay surfaces.
func (k Kit) OpaqueOverlays() bool { return k.opaqueOverlays }

// Card provides an article surface for content and actions supplied by the host.
func (k Kit) Card(c *ui.Context) ui.Element {
	return k.surface(c, ui.Column().Role(ui.RoleArticle).Style(style.Padding(12), style.Gap(8)), "card", false)
}

// PaintCard applies the card surface to a host-sized article or choice.
func (k Kit) PaintCard(c *ui.Context, card ui.Element, selected func() bool, interactive bool) ui.Element {
	k = k.inherit(c)
	k.surface(c, card, "card", false)
	if !interactive && selected == nil {
		return card
	}
	// Explicit card states may replace a gradient with a solid fill. Keep
	// the focus indicator independent of authored selection and hover.
	if k.recipes != nil && (k.live != nil || len(k.recipes.components["card"]) > 1) {
		card.Style(style.Dynamic(func() style.Attr {
			k := k.resolved()
			book := k.recipes
			if c.Preferences().HighContrast || len(book.components["card"]) <= 1 {
				return style.Attr{}
			}
			palette := k.styleTheme(c)
			state := controlState{selected: selected != nil && selected()}
			draw := func(state controlState) style.Attr {
				p := book.paint("card", paint{fill: palette.Surface, text: palette.Text, border: palette.Border}, state)
				return p.attributes(book, k.SurfaceBorderWidth(c))
			}
			if interactive {
				return interactivePaint(state, draw)
			}
			return draw(state)
		}))
	}
	// Preserve the same visible interaction ring for default-only recipes.
	return card.Style(style.Dynamic(func() style.Attr {
		k := k.resolved()
		palette := k.styleTheme(c)
		var surface paint
		if k.recipes != nil && !c.Preferences().HighContrast {
			surface = k.recipes.paint("card", surface, controlState{})
		}
		ring := func(width float32, color style.Color) style.Attr {
			inset := style.BoxShadow{Inset: true, Spread: width, Color: color}
			if surface.shadow != nil {
				return style.Shadow(inset, surface.boxShadow(k.recipes))
			}
			return style.Shadow(inset)
		}
		var rest style.Attr
		if selected != nil && selected() {
			rest = ring(2, palette.Accent)
		} else if interactive {
			hover := ring(1, palette.Focus)
			rest = style.Of(style.Hover(hover), style.FocusVisible(hover))
		}
		if !interactive {
			return rest
		}
		return style.Of(rest, style.Pressed(ring(3, palette.Accent)))
	}))
}

// PaintDialog applies the same material and accessibility fallbacks as Dialog.
func (k Kit) PaintDialog(c *ui.Context, panel ui.Element) ui.Element {
	return k.surface(c, panel, "dialog", true)
}

// DialogTitle inherits the dialog ink and uses the authored heading typography.
func (k Kit) DialogTitle(c *ui.Context, title string) ui.Element {
	k = k.inherit(c)
	return ui.Text(title).Style(k.textStyle("dialog"), style.Font(func() string { return k.Theme(c).Font }),
		style.FontSize(func() float32 { return k.Theme(c).FontSize }))
}

// SurfaceBorderWidth is the inset used by Card and Dialog, including high contrast.
func (k Kit) SurfaceBorderWidth(c *ui.Context) float32 {
	k = k.inherit(c)
	if k.recipes == nil {
		return 1
	}
	width := k.recipes.borderWidth
	if c.Preferences().HighContrast {
		width = max(1, width)
	}
	return width
}

// WindowSurface draws a window recipe while preserving a local theme scope.
// The host still owns the outer window, placement, and content layout.
func (k Kit) WindowSurface(c *ui.Context) ui.Element {
	return k.surface(c, k.Scope(c), "window", true)
}

// Dialog builds a modal with the supplied accessible title and body.
func (k Kit) Dialog(c *ui.Context, open *ui.Signal[bool], title string, body func()) {
	k.DialogWithOptions(c, open, DialogOptions{Title: title}, body)
}

type DialogOptions struct {
	Title string
	// Busy prevents dismissal.
	Busy func() bool
}

func (k Kit) DialogWithOptions(c *ui.Context, open *ui.Signal[bool], options DialogOptions, body func()) {
	k.DialogWithClose(c, open, options, "", body)
}

// DialogWithClose adds a labeled close button to the dialog heading when
// closeLabel is nonempty. Busy guards the close button and modal dismissal.
func (k Kit) DialogWithClose(c *ui.Context, open *ui.Signal[bool], options DialogOptions, closeLabel string, body func()) {
	k.dialog(c, open, options, closeLabel, false, body)
}

func (k Kit) dialog(c *ui.Context, open *ui.Signal[bool], options DialogOptions, closeLabel string, constrainHeight bool, body func()) {
	k = k.inherit(c)
	DialogView(open, options, func(backdrop, panel ui.Element) {
		backdrop.Style(style.Background(style.RGBA(0, 0, 0, 0.24)))
		width := func() float32 { return min(448, max(0, c.Size().Get().Width-24)) }
		k.PaintDialog(c, panel.Style(style.Width(width)))
		contents := ui.Column().Style(style.Padding(16), style.Gap(8))
		if constrainHeight {
			contents.Style(style.MaxHeight(func() float32 { return max(0, c.Size().Get().Height-24) }))
		}
		contents.Children(func() {
			if closeLabel == "" {
				k.DialogTitle(c, options.Title)
			} else {
				ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8)).Children(func() {
					k.DialogTitle(c, options.Title).Style(style.Grow(1))
					close := k.Button(c, ButtonOptions{
						Label: closeLabel, visualLabel: func() string { return "×" },
					})
					modal.CloseHint(close, closeLabel)
					if options.Busy != nil {
						close.Disabled(options.Busy)
					}
					close.OnClick(func() {
						if options.Busy == nil || !options.Busy() {
							open.Set(false)
						}
					})
				})
			}
			body()
		})
	})
}

type MenuChoice struct {
	ID, Label          string
	Selected, Disabled bool
	// Children makes this row a submenu. An empty, non-nil submenu is disabled.
	Children []MenuChoice
}

func (choice MenuChoice) unavailable() bool {
	return choice.Disabled || choice.Children != nil && len(choice.Children) == 0
}

// Menu draws a trigger and themed, keyboard-navigable levels of actions.
func (k Kit) Menu(c *ui.Context, open *ui.Signal[bool], label string, choices []MenuChoice, onPick func(string)) ui.Element {
	k = k.inherit(c)
	unavailable := !slices.ContainsFunc(choices, func(choice MenuChoice) bool { return !choice.unavailable() })
	if unavailable {
		return k.Button(c, ButtonOptions{Label: label, Disabled: true})
	}
	m := ui.MenuBase(open)
	trigger := k.styleButton(c, m.Trigger, ButtonOptions{Label: label}, false)
	m.Popup(func(panel ui.Element) {
		menutree.Draw(m, panel, menuActions(choices, onPick), k.menuSkin(c))
	})
	return trigger
}

// ContextMenu attaches the same themed menu levels to an existing element.
func (k Kit) ContextMenu(c *ui.Context, target ui.Element, open *ui.Signal[bool], choices []MenuChoice, onPick func(string)) {
	k = k.inherit(c)
	m := ui.ContextMenuBase(target, open)
	m.Popup(func(panel ui.Element) { menutree.Draw(m, panel, menuActions(choices, onPick), k.menuSkin(c)) })
}

// ContextAction is an action or a submenu supplied to AttachContextMenu.
// A non-nil ChildrenFor callback supplies the visible branch's current actions.
type ContextAction struct {
	Label       string
	Disabled    bool
	Run         func()
	Children    []ContextAction
	ChildrenFor func() []ContextAction
}

// AttachContextMenu asks for actions when the menu opens. Its root and
// submenus scroll independently when the owning window is short.
func (k Kit) AttachContextMenu(c *ui.Context, target ui.Element, open *ui.Signal[bool], actions func() []ContextAction) {
	k = k.inherit(c)
	menu := ui.ContextMenuBase(target, open)
	menu.Popup(func(root ui.Element) {
		skin := k.menuSkin(c)
		fit := menutree.FitPanels(c, root, 180, 168)
		paintPanel := skin.Panel
		skin.Panel = func(panel ui.Element, submenu, sideBySide bool) {
			paintPanel(panel, submenu, sideBySide)
			fit(panel, submenu, sideBySide)
		}
		paintItem := skin.Item
		skin.Item = func(row ui.Element, action menutree.Action, submenu bool) {
			paintItem(row.Style(style.Width(style.Percent(100)), style.Align(style.Center)), action, submenu)
		}
		menutree.Draw(menu, root, contextActions(actions()), skin)
	}, ui.Placement{EdgeMargin: 6})
}

func contextActions(choices []ContextAction) []menutree.Action {
	if choices == nil {
		return nil
	}
	actions := make([]menutree.Action, len(choices))
	for i, choice := range choices {
		actions[i] = menutree.Action{
			Label: choice.Label, Disabled: choice.Disabled, Run: choice.Run, Children: contextActions(choice.Children),
		}
		if choice.ChildrenFor != nil {
			actions[i].ChildrenFor = func() []menutree.Action { return contextActions(choice.ChildrenFor()) }
		}
	}
	return actions
}

func menuActions(choices []MenuChoice, pick func(string)) []menutree.Action {
	if choices == nil {
		return nil
	}
	actions := make([]menutree.Action, len(choices))
	for i, choice := range choices {
		actions[i] = menutree.Action{
			Label: choice.Label, Selected: choice.Selected, Disabled: choice.Disabled,
			Children: menuActions(choice.Children, pick),
		}
		if pick != nil && choice.Children == nil {
			actions[i].Run = func() { pick(choice.ID) }
		}
	}
	return actions
}

func (k Kit) menuSkin(c *ui.Context) menutree.Skin {
	return menutree.Skin{
		Panel: func(panel ui.Element, _, _ bool) {
			k.surface(c, panel.Style(style.Padding(4)), "menu", true)
		},
		Item: func(row ui.Element, choice menutree.Action, _ bool) {
			row.Style(style.MinHeight(30), style.Padding(4, 10), style.Gap(6))
			k.menuItem(c, row, choice)
			row.Children(func() {
				label := ui.Text(choice.Label).Style(k.textStyle("menuItem")).PassThrough(true)
				if choice.Branch() {
					label.Style(style.Grow(1), style.MinWidth(0))
					ui.Text(func() string {
						if c.Direction() == ui.RightToLeft {
							return "‹"
						}
						return "›"
					}).Style(style.NoShrink(true)).PassThrough(true)
				}
			})
		},
	}
}

// The popup tint, the opaque fallback and the frosted material must come
// from the same mode, including when a dialog is already open.
func (k Kit) backdrop(component string) (tint, fallback style.Color, layer ui.Material) {
	book := k.recipes
	role := "popup"
	fallback = book.popupFallback
	if component == "window" {
		role, fallback = "background", book.colors["background"]
		fallback.A = 255
	}
	defaultPaint := book.components[component]["default"]
	if defaultPaint.OpaqueFill != "" {
		fallback = book.colors[defaultPaint.OpaqueFill]
	}
	if defaultPaint.Fill != "" {
		role = defaultPaint.Fill
	}
	tint = book.colors[role]
	blur := book.blur
	if defaultPaint.BackdropBlur != nil {
		blur = *defaultPaint.BackdropBlur
	}
	saturation := book.backdropSaturation
	if defaultPaint.BackdropSaturation != nil {
		saturation = *defaultPaint.BackdropSaturation
	}
	if !k.opaqueOverlays && blur > 0 && book.blurStrength > 0 && tint.A < 255 && defaultPaint.Gradient == nil {
		if book.desktopID == "liquid-glass" {
			return tint, fallback, glass.Glass{Tint: tint.Alpha(.38), Clarity: .45}
		}
		layer = material.Frosted{
			Blur: blur, Strength: book.blurStrength, Saturation: saturation,
			Tint: tint, OpaqueFallback: fallback, ContrastFallback: contrastPalette(k.appearance).Background,
		}
	}
	return
}

func (k Kit) surface(c *ui.Context, view ui.Element, component string, backdrop bool) ui.Element {
	k = k.inherit(c)
	if k.recipes != nil && (backdrop || component == "card") {
		view.MaterialFunc(func() ui.Material {
			current := k.resolved()
			prefs := c.Preferences()
			if prefs.ReduceTransparency || prefs.HighContrast || current.opaqueOverlays {
				return nil
			}
			if !backdrop {
				if current.recipes.desktopID != "liquid-glass" {
					return nil
				}
				tint := current.recipes.paint(component, paint{fill: current.appearance.Surface}, controlState{}).fill
				return glass.Glass{Tint: tint.Alpha(.38), Clarity: .45}
			}
			_, _, m := current.backdrop(component)
			return m
		})
	}
	return view.Style(style.Dynamic(func() style.Attr {
		k := k.resolved()
		book := k.recipes
		palette := k.styleTheme(c)
		appearance := paint{fill: palette.Surface, text: palette.Text, border: palette.Border}
		if component == "window" {
			appearance.fill = palette.Background
		}
		width := k.SurfaceBorderWidth(c)
		if book != nil {
			preferences := c.Preferences()
			if !preferences.HighContrast {
				var fallback style.Color
				if backdrop {
					appearance.fill, fallback, _ = k.backdrop(component)
				}
				appearance = book.paint(component, appearance, controlState{})
				if backdrop && (preferences.ReduceTransparency || k.opaqueOverlays) {
					appearance.fill, appearance.gradient = fallback, nil
				}
			}
		}
		return style.Of(style.Radius(k.componentRadius(component, palette.Radius)), appearance.attributes(book, width))
	}))
}

func (k Kit) menuItem(c *ui.Context, row ui.Element, choice menutree.Action) {
	k.paintMenuItem(c, row, func() bool { return choice.Selected })
}

func (k Kit) paintMenuItem(c *ui.Context, row ui.Element, selected func() bool) {
	row.DimDisabled(false).Style(style.Dynamic(func() style.Attr {
		k := k.resolved()
		palette := k.styleTheme(c)
		contrast := k.recipes != nil && c.Preferences().HighContrast
		base := controlState{selected: selected()}
		draw := func(state controlState) style.Attr {
			appearance, width := paint{text: palette.Text}, float32(1)
			if state.selected || state.hovered {
				appearance.fill = palette.Selection
				if contrast {
					appearance.text = palette.AccentText
				}
			}
			if k.recipes != nil {
				width = k.recipes.borderWidth
				if !contrast {
					appearance = k.recipes.paint("menuItem", appearance, state)
				} else {
					width = max(1, width)
				}
			}
			return appearance.attributes(k.recipes, width)
		}
		focused := base
		focused.hovered = true
		return style.Of(style.Radius(k.componentRadius("menuItem", palette.Radius)),
			interactivePaint(base, draw), style.Focused(draw(focused)))
	}))
}
