package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

type PreviewToolbarOptions struct {
	Title, PinLabel, CloseLabel, OpacityLabel string
	DragLabel                                 string
	Pinned, PinPending                        bool
	Opacity                                   *ui.Signal[float64]
	Image                                     *PreviewImage
	ImageLabels                               ImageZoomLabels
	OnPin, OnClose                            func()
	OnOpacityChange                           func(float64)
}

type ViewerToolbarOptions = controls.ViewerToolbarOptions
type ViewerToolbarAction = controls.ViewerToolbarAction
type ViewerMagnification = controls.ViewerMagnification

// PreviewToolbar preserves the compact and pinned preview composition for
// callers of the compatibility kit.
func (k Kit) PreviewToolbar(c *ui.Context, options PreviewToolbarOptions) ui.Element {
	pinLabel, run := options.PinLabel, options.OnPin
	if options.Pinned {
		pinLabel, run = options.CloseLabel, options.OnClose
	}
	view := ViewerToolbarOptions{
		Title: options.Title, DragLabel: options.DragLabel, Movable: options.Pinned,
		OpacityLabel: options.OpacityLabel, Opacity: options.Opacity, OnOpacityChange: options.OnOpacityChange,
		Actions: []ViewerToolbarAction{{Label: pinLabel, Icon: "pin", Active: options.Pinned,
			Disabled: options.PinPending, Run: run}},
	}
	if !options.Pinned {
		view.Actions = append(view.Actions, ViewerToolbarAction{Label: options.CloseLabel, Icon: "close", Run: options.OnClose})
	}
	if options.Image != nil {
		view.Zoom = options.Image.Magnification(options.ImageLabels)
	}
	return k.ViewerToolbar(c, view)
}

// ViewerToolbar renders caller-supplied actions and controls in the themed
// window toolbar. The optional magnification row stacks in narrow windows.
func (k Kit) ViewerToolbar(c *ui.Context, options ViewerToolbarOptions) ui.Element {
	return k.Viewer().Toolbar(c, options)
}

// PreviewAction draws a toolbar icon in compact or floating previews.
func (k Kit) PreviewAction(c *ui.Context, name, label string, active, disabled bool) ui.Element {
	return k.Viewer().Action(headerIcons[name], label, active, disabled)
}

// Viewer translates an imported toolbar and its custom icons.
func (k Kit) Viewer() *controls.Viewer {
	optional := func(name string) *theme.WidgetStyle {
		if _, ok := k.widgets[name]; !ok {
			return nil
		}
		style := k.style(name)
		return &style
	}
	view := controls.NewViewer(theme.ViewerAppearance{TransitionMs: k.palette().TransitionMs,
		Panel:           k.style("previewToolbar"),
		Title:           k.style("previewToolbarTitle"),
		Button:          k.style("previewToolbarButton"),
		ButtonHover:     optional("previewToolbarButtonHover"),
		Selected:        k.style("previewToolbarActive"),
		SelectedHover:   optional("previewToolbarActiveHover"),
		Actual:          k.style("previewToolbarActual"),
		ActualHover:     optional("previewToolbarActualHover"),
		Track:           k.style("previewOpacityTrack"),
		Thumb:           k.style("previewOpacityThumb"),
		ButtonPressed:   optional("previewToolbarButtonPressed"),
		SelectedPressed: optional("previewToolbarActivePressed"),
		ActualPressed:   optional("previewToolbarActualPressed"),
	}, "")
	view.Icon = func(name string) *ui.SVG {
		if name == "close" {
			return closeIcon
		}
		return headerIcons[name]
	}
	return view
}
