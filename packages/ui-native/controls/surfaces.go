package controls

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/material"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/menutree"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/modal"
)

// WithOpaqueOverlays selects the fallback for hosts that disable backdrop effects.
func (k Kit) WithOpaqueOverlays() Kit {
	k.opaqueOverlays = true
	return k
}

// Card provides an article surface for content and actions supplied by the host.
func (k Kit) Card(c *ui.Context) ui.Element {
	return k.surface(c, ui.Column(c).Role(ui.RoleArticle).Padding(12).Gap(8), "card", false)
}

// Dialog builds a modal with the supplied accessible title and body.
func (k Kit) Dialog(c *ui.Context, open *bool, title string, body func()) ui.Element {
	return k.DialogWithOptions(c, open, DialogOptions{Title: title}, body)
}

type DialogOptions struct {
	Title string
	// Busy prevents dismissal via Escape and the backdrop.
	Busy bool
}

func (k Kit) DialogWithOptions(c *ui.Context, open *bool, options DialogOptions, body func()) ui.Element {
	return modal.Open(c, open, options.Title, options.Busy, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, 0.24))
		width, _ := c.Size()
		k.surface(c, panel.Width(min(448, max(0, width-24))), "dialog", true)
		ui.Column(c).Padding(16).Gap(8).Children(func() {
			ui.Text(c, options.Title)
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
func (k Kit) Menu(c *ui.Context, open *bool, label string, choices []MenuChoice, onPick func(string)) ui.Element {
	unavailable := !slices.ContainsFunc(choices, func(choice MenuChoice) bool { return !choice.unavailable() })
	if unavailable && open != nil {
		*open = false
	}
	m := ui.MenuBase(c, open)
	trigger := k.styleButton(c, m.Trigger, ButtonOptions{Label: label}, unavailable)
	m.Popup(func(panel ui.Element) {
		menutree.Draw(c, m, panel.Margin(4, 0, 0, 0), menuActions(choices, onPick), k.menuSkin(c))
	})
	return trigger
}

// ContextMenu attaches the same themed menu levels to an existing element.
func (k Kit) ContextMenu(c *ui.Context, target ui.Element, open *bool, choices []MenuChoice, onPick func(string)) {
	m := ui.ContextMenuBase(c, target, open)
	m.Popup(func(panel ui.Element) { menutree.Draw(c, m, panel, menuActions(choices, onPick), k.menuSkin(c)) })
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
			k.surface(c, panel.Padding(4), "menu", true)
		},
		Item: func(row ui.Element, choice menutree.Action, _ bool) {
			row.MinHeight(30).Padding(4, 10)
			k.menuItem(c, row, choice)
			row.Gap(6).Children(func() {
				label := ui.Text(c, choice.Label).PassThrough()
				if choice.Children != nil {
					label.Grow(1).MinWidth(0)
					arrow := "›"
					if c.Direction() == ui.RightToLeft {
						arrow = "‹"
					}
					ui.Text(c, arrow).Shrink(0).PassThrough()
				}
			})
		},
	}
}

func (k Kit) surface(c *ui.Context, view ui.Element, component string, popup bool) ui.Element {
	palette := k.Theme(c)
	style := paint{fill: palette.Surface, text: palette.Text, border: palette.Border}
	width := float32(1)
	if k.recipes != nil {
		book := k.recipes
		if popup {
			style.fill = book.colors["popup"]
		}
		style = book.paint(component, style, controlState{})
		width = book.borderWidth
		if popup {
			blur := book.blur
			if authored := book.components[component]["default"].BackdropBlur; authored != nil {
				blur = *authored
			}
			if k.opaqueOverlays {
				style.fill = book.popupFallback
			} else if blur > 0 && book.blurStrength > 0 && style.fill.A < 255 {
				view.Material(material.Frosted{
					Blur: blur, Strength: book.blurStrength, Saturation: book.backdropSaturation, Tint: style.fill,
				})
			}
		}
	}
	return style.applyDecoration(view, k.recipes).Radius(k.componentRadius(component, palette.Radius)).Border(width, style.border).TextColor(style.text)
}

func (k Kit) menuItem(c *ui.Context, row ui.Element, choice menutree.Action) {
	palette := k.Theme(c)
	style := paint{text: palette.Text}
	state := controlState{
		selected: choice.Selected, hovered: row.Highlighted(), pressed: row.Pressed(), disabled: choice.Unavailable(),
	}
	if choice.Selected || state.hovered {
		style.fill = palette.Selection
	}
	width := float32(1)
	if k.recipes != nil {
		style = k.recipes.paint("menuItem", style, state)
		width = k.recipes.borderWidth
	}
	style.applyDecoration(row, k.recipes).Radius(k.componentRadius("menuItem", palette.Radius)).Border(width, style.border).TextColor(style.text)
}
