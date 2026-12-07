package controls

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type TabOption struct {
	ID           string
	Label        string
	Disabled     bool
	DisabledWhen func() bool
	Content      func()
}

func (tab TabOption) disabled() bool {
	return tab.Disabled || tab.DisabledWhen != nil && tab.DisabledWhen()
}

type TabsOptions struct {
	Label    string
	Value    *ui.Signal[string]
	Tabs     []TabOption
	OnChange func(string)
}

// TabAppearance gives compatibility renderers the existing elements to paint.
type TabAppearance struct {
	List func(ui.Element)
	Tab  func(button ui.Element, option TabOption, active func() bool)
}

// TabSelection holds retained triggers and the caller's selection.
type TabSelection struct {
	options  TabsOptions
	triggers []ui.Element
}

func (selection TabSelection) activeIndex() int {
	if selection.options.Value != nil {
		value := selection.options.Value.Get()
		if index := slices.IndexFunc(selection.options.Tabs, func(tab TabOption) bool { return tab.ID == value }); index >= 0 {
			return index
		}
	}
	return slices.IndexFunc(selection.options.Tabs, func(tab TabOption) bool { return !tab.disabled() })
}

// Active reads the current option and trigger inside a reactive binding.
func (selection TabSelection) Active() (TabOption, ui.Element) {
	if index := selection.activeIndex(); index >= 0 {
		return selection.options.Tabs[index], selection.triggers[index]
	}
	return TabOption{}, ui.Element{}
}

// TabStrip draws one focus group with retained selection state.
// The host owns Value. Arrows, Home and End move focus, and Enter, Space or a
// click request a selection. The callback runs once per activation.
func TabStrip(_ *ui.Context, options TabsOptions, appearance TabAppearance) TabSelection {
	selection := TabSelection{options: options, triggers: make([]ui.Element, len(options.Tabs))}
	list := ui.Row().Role(ui.RoleTabList).Label(options.Label).FocusGroup(ui.Horizontal).Style(style.Gap(6))
	if appearance.List != nil {
		appearance.List(list)
	}
	list.Children(func() {
		for i, tab := range options.Tabs {
			chosen := func() bool { return i == selection.activeIndex() }
			button := ui.ButtonBase().Key(tab.ID).Role(ui.RoleTab).Label(tab.Label).
				Checked(chosen).AccessSelected(chosen).Disabled(tab.Disabled).FocusRing(true)
			if !tab.Disabled {
				button.Style(style.Cursor(style.CursorPointer))
				if options.OnChange != nil {
					button.OnClick(func() {
						if !chosen() {
							options.OnChange(tab.ID)
						}
					})
				}
			}
			if appearance.Tab != nil {
				appearance.Tab(button, tab, chosen)
			} else {
				button.Children(func() { ui.Text(tab.Label) })
			}
			button.Disabled(tab.disabled)
			selection.triggers[i] = button
		}
	})
	return selection
}

// TabStrip draws styled tabs separately from their panel. Stretch gives each
// option an equal share of the available width.
func (k Kit) TabStrip(c *ui.Context, options TabsOptions, stretch bool) TabSelection {
	appearance := TabAppearance{
		Tab: func(button ui.Element, tab TabOption, active func() bool) {
			if stretch {
				button.Style(style.Basis(0), style.Grow(1), style.MinWidth(0))
			}
			k.styleButtonPart(c, button, ButtonOptions{Label: tab.Label}, tab.Disabled, true, active)
		},
	}
	if stretch {
		appearance.List = func(list ui.Element) { list.Style(style.Width(style.Fill)) }
	}
	return TabStrip(c, options, appearance)
}

// Tabs draws the panel belonging to the application-owned selection.
func (k Kit) Tabs(c *ui.Context, options TabsOptions) {
	ui.Column().Style(style.Gap(6)).Children(func() {
		TabPanel(k.TabStrip(c, options, false))
	})
}

// TabPanel connects an active trigger and panel and preserves the focus path
// when the application changes the selected option while a child has focus.
func TabPanel(selection TabSelection) {
	panel := ui.Column().Key("tab-panel").Role(ui.RoleTabPanel).
		Hidden(func() bool { return selection.activeIndex() < 0 }).
		Label(func() string { tab, _ := selection.Active(); return tab.Label })
	for _, trigger := range selection.triggers {
		trigger.Controls(panel)
	}
	last := -1
	ui.Effect(func() {
		index := selection.activeIndex()
		if index >= 0 {
			trigger := selection.triggers[index]
			if last >= 0 && index != last && panel.FocusWithin() {
				trigger.Focus()
			}
		}
		last = index
	})
	panel.Children(func() {
		ui.Dynamic(func() {
			tab, _ := selection.Active()
			if tab.Content != nil {
				ui.Column().Key(tab.ID).Style(style.Width(style.Fill)).Children(tab.Content)
			}
		})
	})
}

// Disclosure uses the caller's open state. The body participates in layout,
// focus and accessibility only while expanded.
func (k Kit) Disclosure(c *ui.Context, label string, open *ui.Signal[bool], content func()) {
	DisclosureWithStyle(c, label, open, content, func(button ui.Element) {
		k.styleButton(c, button, ButtonOptions{Label: label, visualLabel: func() string {
			if open.Get() {
				return "− " + label
			}
			return "+ " + label
		}}, false)
	})
}

// DisclosureWithStyle draws the same disclosure behavior with an existing look.
func DisclosureWithStyle(c *ui.Context, label string, open *ui.Signal[bool], content func(), paintTrigger func(ui.Element)) {
	DisclosureView(c, DisclosureOptions{
		Label: label, Expanded: open.Get, OnToggle: func() { open.Set(!open.Peek()) }, Content: content,
	}, DisclosureAppearance{Trigger: func(button ui.Element, _ func() bool) { paintTrigger(button) }})
}

type DisclosureOptions struct {
	Label    string
	Expanded func() bool
	OnToggle func()
	Content  func()
}

type DisclosureAppearance struct {
	Container func(ui.Element)
	Trigger   func(button ui.Element, expanded func() bool)
}

// DisclosureView renders caller-owned state. OnToggle requests a change; the
// caller may accept it later or leave Expanded unchanged.
func DisclosureView(_ *ui.Context, options DisclosureOptions, appearance DisclosureAppearance) {
	expanded := func() bool { return options.Expanded != nil && options.Expanded() }
	container := ui.Column()
	if appearance.Container != nil {
		appearance.Container(container)
	}
	container.Children(func() {
		displayed := ui.NewSignal(false)
		parts := ui.CollapsibleBase(displayed)
		trigger := parts.Trigger.Key("disclosure-trigger").Label(options.Label).
			FocusRing(true).Disabled(options.OnToggle == nil)
		if appearance.Trigger != nil {
			appearance.Trigger(trigger, expanded)
		} else {
			trigger.Children(func() { ui.Text(options.Label) })
		}
		if options.OnToggle != nil {
			trigger.Style(style.Cursor(style.CursorPointer)).OnChange(func() {
				options.OnToggle()
				displayed.Set(expanded())
			})
		}

		var panel ui.Element
		ui.Watch(expanded, func(now, previous bool) {
			if !now && previous && options.OnToggle != nil && panel.FocusWithin() {
				trigger.Focus()
			}
			displayed.Set(now)
		})
		parts.Panel(func(content ui.Element) {
			// LabelledBy forwards clicks from the label, replacing the trigger's own handler.
			panel = content.Key("disclosure-panel").Role(ui.RoleGroup).Label(options.Label)
			trigger.Controls(panel)
			if options.Content != nil {
				options.Content()
			}
		})
	})
}
