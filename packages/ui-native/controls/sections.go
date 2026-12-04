package controls

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

type TabOption struct {
	ID       string
	Label    string
	Disabled bool
	Content  func()
}

type TabsOptions struct {
	Label    string
	Value    string
	Tabs     []TabOption
	OnChange func(string)
}

// TabAppearance gives compatibility renderers the existing elements to paint.
type TabAppearance struct {
	List func(ui.Element)
	Tab  func(ui.Element, TabOption, bool)
}

// TabStrip draws one focus group and returns the active option and its trigger.
// The host owns Value. Arrows, Home and End move focus, and Enter, Space or a
// click request a selection. The callback runs once per activation.
func TabStrip(c *ui.Context, options TabsOptions, appearance TabAppearance) (TabOption, ui.Element) {
	selected := slices.IndexFunc(options.Tabs, func(tab TabOption) bool { return tab.ID == options.Value })
	if selected < 0 {
		selected = slices.IndexFunc(options.Tabs, func(tab TabOption) bool { return !tab.Disabled })
	}

	list := ui.Row(c).Role(ui.RoleTabList).Label(options.Label).FocusGroup(ui.Horizontal).Gap(6)
	if appearance.List != nil {
		appearance.List(list)
	}
	var active ui.Element
	var requested string
	list.Children(func() {
		for i, tab := range options.Tabs {
			chosen := i == selected
			button := ui.ButtonBase(c.Key(tab.ID)).Role(ui.RoleTab).Label(tab.Label).
				Checked(chosen).AccessSelected(chosen).Disabled(tab.Disabled).FocusRing(true)
			if !tab.Disabled {
				button.Cursor(ui.CursorPointer)
			}
			appearance.Tab(button, tab, chosen)
			if chosen {
				active = button
			} else if !tab.Disabled && button.Clicked() {
				requested = tab.ID
			}
		}
	})
	if requested != "" && options.OnChange != nil {
		options.OnChange(requested)
	}
	if selected < 0 {
		return TabOption{}, active
	}
	return options.Tabs[selected], active
}

// Tabs draws the panel belonging to the application-owned selection.
func (k Kit) Tabs(c *ui.Context, options TabsOptions) {
	ui.Column(c).Gap(6).Children(func() {
		tab, trigger := TabStrip(c, options, TabAppearance{Tab: func(button ui.Element, tab TabOption, active bool) {
			k.styleButton(c, button, ButtonOptions{Label: tab.Label, Primary: active}, tab.Disabled)
		}})
		TabPanel(c, tab, trigger)
	})
}

// TabPanel connects an active trigger and panel and preserves the focus path
// when the application changes the selected option while a child has focus.
func TabPanel(c *ui.Context, tab TabOption, trigger ui.Element) {
	panel := ui.Column(c.Key("tab-panel"))
	previous := ui.Local(panel, "tab-panel-option", func() string { return tab.ID })
	if *previous != tab.ID {
		if tab.ID != "" && panel.FocusWithin() {
			trigger.Focus()
		}
		*previous = tab.ID
	}
	if tab.ID == "" {
		panel.Hidden(true)
		return
	}
	panel.Role(ui.RoleTabPanel).Label(tab.Label).LabelledBy(trigger)
	trigger.Controls(panel)
	if tab.Content != nil {
		panel.Children(func() {
			ui.Column(c.Key(tab.ID)).FillWidth().Children(tab.Content)
		})
	}
}

// Disclosure uses the caller's open state. The body participates in layout,
// focus and accessibility only while expanded.
func (k Kit) Disclosure(c *ui.Context, label string, open *bool, content func()) {
	DisclosureWithStyle(c, label, open, content, func(button ui.Element) {
		indicator := "+ "
		if *open {
			indicator = "− "
		}
		k.styleButton(c, button, ButtonOptions{Label: indicator + label}, false).Label(label)
	})
}

// DisclosureWithStyle draws the same disclosure behavior with an existing look.
func DisclosureWithStyle(c *ui.Context, label string, open *bool, content func(), paintTrigger func(ui.Element)) {
	ui.Column(c).Children(func() {
		trigger := ui.ButtonBase(c.Key("disclosure-trigger")).Role(ui.RoleDisclosure).Label(label).
			FocusRing(true).Cursor(ui.CursorPointer)
		if trigger.Clicked() {
			*open = !*open
		}
		trigger.Expanded(*open)
		paintTrigger(trigger)

		panel := ui.Column(c.Key("disclosure-panel")).Hidden(!*open)
		if !*open {
			if panel.FocusWithin() {
				trigger.Focus()
			}
			return
		}
		panel.Role(ui.RoleGroup).Label(label).LabelledBy(trigger)
		trigger.Controls(panel)
		if content != nil {
			panel.Children(content)
		}
	})
}
