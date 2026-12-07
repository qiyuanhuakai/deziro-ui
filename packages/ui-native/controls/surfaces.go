package controls

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/material"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/menutree"
)

// WithOpaqueOverlays selects the fallback for hosts that disable backdrop effects.
func (k Kit) WithOpaqueOverlays() Kit {
	k.opaqueOverlays = true
	return k
}

// Card provides an article surface for content and actions supplied by the host.
func (k Kit) Card(c *ui.Context) ui.Element {
	return k.surface(c, ui.Column().Role(ui.RoleArticle).Style(style.Padding(12), style.Gap(8)), "card", false)
}

// Dialog builds a modal with the supplied accessible title and body.
func (k Kit) Dialog(c *ui.Context, open *ui.Signal[bool], title string, body func()) {
	k.DialogWithOptions(c, open, DialogOptions{Title: title}, body)
}

type DialogOptions struct {
	Title string
	// Busy prevents dismissal via Escape and the backdrop.
	Busy func() bool
}

func (k Kit) DialogWithOptions(c *ui.Context, open *ui.Signal[bool], options DialogOptions, body func()) {
	DialogView(open, options, func(backdrop, panel ui.Element) {
		backdrop.Style(style.Background(style.RGBA(0, 0, 0, 0.24)))
		width := func() float32 { return min(448, max(0, c.Size().Get().Width-24)) }
		k.surface(c, panel.Style(style.Width(width)), "dialog", true)
		ui.Column().Style(style.Padding(16), style.Gap(8)).Children(func() {
			ui.Text(options.Title)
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
	m := ui.ContextMenuBase(target, open)
	m.Popup(func(panel ui.Element) { menutree.Draw(m, panel, menuActions(choices, onPick), k.menuSkin(c)) })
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
				label := ui.Text(choice.Label).PassThrough(true)
				if choice.Children != nil {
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

func (k Kit) surface(c *ui.Context, view ui.Element, component string, popup bool) ui.Element {
	palette := k.Theme(c)
	appearance := paint{fill: palette.Surface, text: palette.Text, border: palette.Border}
	width := float32(1)
	if k.recipes != nil {
		book := k.recipes
		if popup {
			appearance.fill = book.colors["popup"]
		}
		appearance = book.paint(component, appearance, controlState{})
		width = book.borderWidth
		if popup {
			blur := book.blur
			if authored := book.components[component]["default"].BackdropBlur; authored != nil {
				blur = *authored
			}
			if k.opaqueOverlays {
				appearance.fill = book.popupFallback
			} else if blur > 0 && book.blurStrength > 0 && appearance.fill.A < 255 {
				view.Material(material.Frosted{
					Blur: blur, Strength: book.blurStrength, Saturation: book.backdropSaturation, Tint: appearance.fill,
				})
			}
		}
	}
	return view.Style(style.Radius(k.componentRadius(component, palette.Radius)), appearance.attributes(k.recipes, width))
}

func (k Kit) menuItem(c *ui.Context, row ui.Element, choice menutree.Action) {
	row.DimDisabled(false).Style(style.Dynamic(func() style.Attr {
		palette := k.Theme(c)
		base := controlState{selected: choice.Selected}
		draw := func(state controlState) style.Attr {
			appearance, width := paint{text: palette.Text}, float32(1)
			if state.selected || state.hovered {
				appearance.fill = palette.Selection
			}
			if k.recipes != nil {
				appearance = k.recipes.paint("menuItem", appearance, state)
				width = k.recipes.borderWidth
			}
			return appearance.attributes(k.recipes, width)
		}
		focused := base
		focused.hovered = true
		return style.Of(style.Radius(k.componentRadius("menuItem", palette.Radius)),
			interactivePaint(base, draw), style.Focused(draw(focused)))
	}))
}
