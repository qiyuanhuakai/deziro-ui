package uikit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

var captureCamera = icon("Camera")

// CaptureSettingsHeading identifies the capture settings in both pane layouts.
func (k Kit) CaptureSettingsHeading(c *ui.Context, label string) {
	k.SettingsField(c, SettingsFieldOptions{}).Style(s.MinHeight(34), s.ColumnSpan(-1)).Children(func() {
		k.SettingsLabel(c, label).Style(s.Wrap(true))
	})
}

type CaptureSettingsActionsOptions struct {
	Label, Region, Full string
	Error               string
	Disabled            bool
	OnRegion, OnFull    func()
}

func (k Kit) CaptureSettingsActions(c *ui.Context, options CaptureSettingsActionsOptions) {
	k.Form().CommandRow(c, options.Label, options.Error, []patterns.FormCommand{
		{Label: options.Region, Icon: captureCamera, Disabled: options.Disabled, Run: options.OnRegion},
		{Label: options.Full, Icon: captureCamera, Disabled: options.Disabled, Run: options.OnFull},
	})
}

type CaptureEngineStatusOptions struct {
	Label, Status, Retry string
	Available, Disabled  bool
	OnRetry              func()
}

func (k Kit) CaptureEngineStatus(c *ui.Context, options CaptureEngineStatusOptions) {
	k.SettingsField(c, SettingsFieldOptions{}).Style(s.ColumnSpan(-1)).Children(func() {
		k.SettingsDetailLabel(c, options.Label)
		patterns.StatusActions(options.Status, options.Available, func() {
			k.CompactSettingsAction(c, options.Retry, options.Disabled).OnClick(options.OnRetry)
		})
	})
}

func (k Kit) SettingsStatusBadge(_ *ui.Context, label string, available bool) {
	patterns.StatusBadge(label, available)
}

func (k Kit) FixedCaptureRenderer(c *ui.Context, label, value string) {
	k.SettingsField(c, SettingsFieldOptions{Detail: true}).Children(func() {
		k.SettingsDetailLabel(c, label)
		ui.Text(value).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Wrap(true))
	})
}

// SettingsDetailLabel keeps the label width consistent in horizontal detail rows.
func (k Kit) SettingsDetailLabel(c *ui.Context, label string) {
	k.Form().DetailLabel(c, label)
}
