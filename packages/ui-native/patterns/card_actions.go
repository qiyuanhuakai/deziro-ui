package patterns

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type CardAction struct {
	Label              string
	Selected, Disabled bool
	OnActivate         func()
}

// CardActionsAppearance styles the row and buttons before actions are bound.
// Button can also mount an icon or a visible label.
type CardActionsAppearance struct {
	Row    func(ui.Element)
	Button func(button ui.Element, index int)
	// HandleEnter keeps a focused action from activating an enclosing list row.
	HandleEnter bool
}

// CardActions places the supplied actions in the card's reading order.
func CardActions(actions []CardAction, appearance CardActionsAppearance) ui.Element {
	return drawCardActions(ui.Row(), actions, func() bool { return false }, appearance)
}

type CardActionOverlay struct {
	Top, Right, HiddenOffset float32
	Transition               time.Duration
	// KeepFocus leaves the toolbar visible while one of its actions is focused.
	KeepFocus bool
	// KeyboardFocus may expose a selected card's toolbar when its viewport holds focus.
	KeyboardFocus func() bool
}

// CompactCardActions attaches an overlay that is shown when the card or its
// actions are hovered or the card has keyboard-visible focus.
func CompactCardActions(card ui.Element, actions []CardAction, overlay CardActionOverlay, appearance CardActionsAppearance) {
	row := ui.Row().Style(style.Position(style.Absolute), style.Right(overlay.Right), style.Top(overlay.Top)).PassThrough(true)
	cardHovered, toolbarHovered, focusVisible := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	card.OnHover(cardHovered.Set)
	keyboard := focusVisible.Get
	if overlay.KeepFocus || overlay.KeyboardFocus != nil {
		keyboard = func() bool {
			return card.FocusVisible() || overlay.KeepFocus && row.FocusWithin() ||
				overlay.KeyboardFocus != nil && overlay.KeyboardFocus()
		}
	} else {
		card.OnFocus(func(focused bool) { focusVisible.Set(focused && card.FocusVisible()) })
	}
	row.OnHover(toolbarHovered.Set)
	visible := func() bool { return cardHovered.Get() || toolbarHovered.Get() || keyboard() }
	// Keep the row mounted for its exit animation. Its transparent controls
	// must not intercept neighboring rows or be announced as disabled actions.
	hidden := func() bool { return !visible() }
	row.IgnoreInput(hidden).AccessHidden(hidden)
	drawCardActions(row, actions, hidden, appearance).Style(
		style.Opacity(func() float32 {
			if visible() {
				return 1
			}
			return 0
		}),
		style.Y(func() float32 {
			if visible() {
				return 0
			}
			return overlay.HiddenOffset
		}),
		ui.Animate(&ui.Transition{
			Opacity: true, Pose: true, Animation: ui.Animation{Duration: overlay.Transition},
		}),
	)
}

func drawCardActions(row ui.Element, actions []CardAction, hidden func() bool, appearance CardActionsAppearance) ui.Element {
	if appearance.Row != nil {
		appearance.Row(row)
	}
	return row.Children(func() {
		for index, action := range actions {
			disabled := func() bool { return action.Disabled || hidden() }
			button := ui.ButtonBase().Label(action.Label).Tooltip(action.Label).Disabled(disabled).
				AccessSelected(action.Selected).FocusRing(true).Style(style.Cursor(func() style.CursorShape {
				if disabled() {
					return style.CursorDefault
				}
				return style.CursorPointer
			}))
			if appearance.Button != nil {
				appearance.Button(button, index)
			} else {
				button.Children(func() { ui.Text(action.Label).PassThrough(true) })
			}
			if action.OnActivate != nil {
				button.OnClick(action.OnActivate)
			}
			if appearance.HandleEnter {
				button.OnKey(func(event ui.KeyEvent) bool {
					if event.Key != ui.KeyEnter || event.Mods != 0 {
						return false
					}
					if !event.Repeat && !disabled() && action.OnActivate != nil {
						action.OnActivate()
					}
					return true
				})
			}
		}
	})
}
