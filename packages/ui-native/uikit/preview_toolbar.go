package uikit

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/viewertoolbar"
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

// ViewerToolbarOptions lets the caller choose the window actions and which
// controls are available. A nil opacity or zoom omits that control.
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

type ViewerMagnification struct {
	Labels ImageZoomLabels
	Scale  func() float32
	Fit    func() bool
	Change func(scale float32)
}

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
		view.Zoom = &ViewerMagnification{
			Labels: options.ImageLabels, Change: options.Image.SetZoom,
			Scale: func() float32 { scale, _ := options.Image.Zoom(); return scale },
			Fit:   func() bool { _, fit := options.Image.Zoom(); return fit },
		}
	}
	return k.ViewerToolbar(c, view)
}

// ViewerToolbar renders caller-supplied actions and controls in the themed
// window toolbar. The optional magnification row stacks in narrow windows.
func (k Kit) ViewerToolbar(c *ui.Context, options ViewerToolbarOptions) ui.Element {
	view := viewertoolbar.Options{
		Title: options.Title, DragLabel: options.DragLabel, OpacityLabel: options.OpacityLabel,
		Movable: options.Movable, Opacity: options.Opacity, OnOpacityChange: options.OnOpacityChange,
	}
	for _, action := range options.Actions {
		symbol := headerIcons[action.Icon]
		if action.Icon == "close" {
			symbol = closeIcon
		}
		view.Actions = append(view.Actions, viewertoolbar.Action{
			Label: action.Label, Icon: symbol, Active: action.Active, Disabled: action.Disabled,
			DisabledWhen: action.DisabledWhen, Run: action.Run,
		})
	}
	if zoom := options.Zoom; zoom != nil {
		view.Zoom = &viewertoolbar.Magnification{
			Labels: viewertoolbar.ZoomLabels(zoom.Labels), Scale: zoom.Scale, Fit: zoom.Fit,
			Change: zoom.Change, Bound: controls.BoundMagnification,
		}
	}
	return viewertoolbar.Draw(c, view, k.viewerToolbarAppearance())
}

// PreviewAction draws a toolbar icon in compact or floating previews.
func (k Kit) PreviewAction(c *ui.Context, name, label string, active, disabled bool) ui.Element {
	return viewertoolbar.Button(label, "", headerIcons[name], func() bool { return active },
		func() bool { return disabled }, k.viewerToolbarAppearance())
}

func (k Kit) viewerToolbarAppearance() viewertoolbar.Appearance {
	label := func(widget string) func(ui.Element) ui.Element {
		return func(element ui.Element) ui.Element { return styledText(element, k.style(widget)) }
	}
	caption := func(widget string) func(string) string {
		return func(value string) string {
			if k.style(widget).Uppercase {
				return strings.ToUpper(value)
			}
			return value
		}
	}
	part := func(widget theme.WidgetStyle) viewertoolbar.Part {
		return viewertoolbar.Part{
			Width: widget.Width, Height: widget.Height, Radius: widget.Radius, BorderWidth: widget.BorderWidth,
			Fill: styleColor(widget.Fill), Border: styleColor(widget.Border),
		}
	}
	return viewertoolbar.Appearance{
		Panel: func(element ui.Element) ui.Element { return paint(element, k.style("previewToolbar")) },
		Title: label("previewToolbarTitle"), Actual: label("previewToolbarActual"),
		Caption: caption("previewToolbarTitle"), ActualCaption: caption("previewToolbarActual"),
		Button: k.paintViewerButton,
		Track:  part(k.style("previewOpacityTrack")), Thumb: part(k.style("previewOpacityThumb")),
	}
}

func (k Kit) paintViewerButton(button ui.Element, actual bool, active func() bool) {
	button.Style(s.Dynamic(func() s.Attr {
		name := "previewToolbarButton"
		if actual {
			name = "previewToolbarActual"
		} else if active() {
			name = "previewToolbarActive"
		}
		appearance := k.style(name)
		attrs := []s.Attr{widgetPaint(appearance), s.MinWidth(appearance.Width), s.Height(appearance.Height),
			s.X(appearance.TranslateX), s.Y(appearance.TranslateY), s.TextColor(styleColor(appearance.Text))}
		if _, ok := k.widgets[name+"Hover"]; ok {
			attrs = append(attrs, s.Hover(widgetPaint(k.style(name+"Hover"))))
		}
		if _, ok := k.widgets[name+"Pressed"]; ok {
			attrs = append(attrs, s.Pressed(widgetPaint(k.style(name+"Pressed"))))
		}
		return s.Of(attrs...)
	}))
	if duration := time.Duration(k.palette().TransitionMs) * time.Millisecond; duration > 0 {
		button.Style(ui.Animate(&ui.Transition{Colors: true, Pose: true, Animation: ui.Animation{Duration: duration}}))
	}
}
