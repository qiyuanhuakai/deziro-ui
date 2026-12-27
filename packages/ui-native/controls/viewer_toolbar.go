package controls

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/glyphs"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/viewertoolbar"
)

type ViewerToolbarOptions struct {
	Title, DragLabel, OpacityLabel string
	Movable                        bool
	Actions                        []ViewerToolbarAction
	Opacity                        *ui.Signal[float64]
	Zoom                           *ViewerMagnification
	OnOpacityChange                func(float64)
}

type ViewerToolbarAction struct {
	Label            string
	Icon             string
	Active, Disabled bool
	DisabledWhen     func() bool
	Run              func()
}

type ViewerZoomLabels struct {
	In, Out, Actual, Fit, FitLabel string
}

type ViewerMagnification struct {
	Labels ViewerZoomLabels
	Scale  func() float32
	Fit    func() bool
	Change func(scale float32)
}

var viewerActionGlyphs = map[string]*ui.SVG{
	"pin": glyphs.Load("Pin"), "unpin": glyphs.Load("PinOff"), "close": glyphs.Load("X"),
}

// ViewerToolbar draws a compact content viewer toolbar, including optional
// live opacity and image zoom controls. Action icons may be pin, unpin, or close.
// The caller owns window lifetime, user preferences, and image state.
func (k Kit) ViewerToolbar(c *ui.Context, options ViewerToolbarOptions) ui.Element {
	k = k.inherit(c)
	return drawViewerToolbar(c, options, k.viewerToolbarAppearance(c), nil)
}

func drawViewerToolbar(c *ui.Context, options ViewerToolbarOptions, look viewertoolbar.Appearance, icon func(string) *ui.SVG) ui.Element {
	view := viewertoolbar.Options{
		Title: options.Title, DragLabel: options.DragLabel, OpacityLabel: options.OpacityLabel,
		Movable: options.Movable, Opacity: options.Opacity, OnOpacityChange: options.OnOpacityChange,
	}
	for _, action := range options.Actions {
		symbol := viewerActionGlyphs[action.Icon]
		if icon != nil {
			symbol = icon(action.Icon)
		}
		view.Actions = append(view.Actions, viewertoolbar.Action{
			Label: action.Label, Icon: symbol, Active: action.Active,
			Disabled: action.Disabled, DisabledWhen: action.DisabledWhen, Run: action.Run,
		})
	}
	if zoom := options.Zoom; zoom != nil {
		view.Zoom = &viewertoolbar.Magnification{
			Labels: viewertoolbar.ZoomLabels(zoom.Labels), Scale: zoom.Scale, Fit: zoom.Fit,
			Change: zoom.Change, Bound: BoundMagnification,
		}
	}
	return viewertoolbar.Draw(c, view, look)
}

func (k Kit) viewerToolbarAppearance(c *ui.Context) viewertoolbar.Appearance {
	palette := k.Theme(c)
	label := func(element ui.Element) ui.Element {
		return element.Style(style.Font(palette.Font), style.FontSize(palette.FontSize), style.TextColor(palette.Text),
			style.LetterSpacing(k.LetterSpacing()))
	}
	actual := func(element ui.Element) ui.Element {
		return element.Style(style.Font(palette.Font), k.textStyle("button")).PassThrough(true)
	}
	caption := func(value string) string { return value }
	return viewertoolbar.Appearance{
		Panel: func(element ui.Element) ui.Element {
			element.Style(style.Padding(4, 8))
			if k.recipes != nil && k.recipes.components["card"] != nil {
				return k.surface(c, element, "card", false)
			}
			return element
		},
		Title: label, Actual: actual, Caption: caption, ActualCaption: caption,
		Button: func(button ui.Element, actual bool, active func() bool) {
			k.paintViewerButton(c, button, actual, active)
		},
		Track: viewertoolbar.Part{Height: 6, Radius: 3, BorderWidth: 1, Fill: palette.Background, Border: palette.Border},
		Thumb: viewertoolbar.Part{Width: 14, Height: 14, Radius: min(7, palette.Radius), BorderWidth: 1,
			Fill: palette.Surface, Border: palette.Accent},
	}
}

func (k Kit) paintViewerButton(c *ui.Context, button ui.Element, actual bool, active func() bool) {
	width := float32(26)
	if actual {
		width = 40
	}
	button.Style(style.MinWidth(width), style.Height(26), style.PaddingX(4),
		style.Align(style.Center), style.Justify(style.Center), k.ActionButtonPaint(c, active))
}

// ActionButtonPaint applies the scoped button or primary button recipe to an
// existing action. The host owns its geometry, content, role, and callbacks.
func (k Kit) ActionButtonPaint(c *ui.Context, active func() bool) style.Attr {
	k = k.inherit(c)
	return style.Dynamic(func() style.Attr {
		k := k.resolved()
		palette := k.Theme(c)
		primary := active != nil && active()
		component := "button"
		if primary {
			component = "primaryButton"
		}
		contrast := k.recipes != nil && c.Preferences().HighContrast
		return style.Of(style.Radius(k.componentRadius(component, palette.Radius)),
			interactivePaint(controlState{}, func(state controlState) style.Attr {
				return k.buttonPaint(palette, component, primary, false, contrast, state)
			}))
	})
}
