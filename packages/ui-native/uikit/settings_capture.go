package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

var captureCamera = icon("Camera")

// CaptureSettingsHeading identifies the capture settings in both pane layouts.
func (k Kit) CaptureSettingsHeading(c *ui.Context, label string) {
	k.SettingsField(c, SettingsFieldOptions{}).MinHeight(34).ColumnSpan(-1).Children(func() {
		k.SettingsLabel(c, label).Wrap()
	})
}

type CaptureSettingsActionsOptions struct {
	Label, Region, Full string
	Error               string
	Disabled            bool
	OnRegion, OnFull    func()
}

func (k Kit) CaptureSettingsActions(c *ui.Context, options CaptureSettingsActionsOptions) {
	k.SettingsField(c, SettingsFieldOptions{Detail: true}).ColumnSpan(-1).Children(func() {
		k.SettingsDetailLabel(c, options.Label)
		ui.Row(c).AlignItems(ui.Center).Wrap().Gap(8).MinWidth(0).Children(func() {
			if k.settingsAction(c, options.Region, options.Disabled, 0, nil, captureCamera).Clicked() && options.OnRegion != nil {
				options.OnRegion()
			}
			if k.settingsAction(c, options.Full, options.Disabled, 0, nil, captureCamera).Clicked() && options.OnFull != nil {
				options.OnFull()
			}
		})
	})
	if options.Error != "" {
		ui.Text(c, options.Error).ColumnSpan(-1).TextColor(c.Theme().Danger).Wrap()
	}
}

type CaptureEngineStatusOptions struct {
	Label, Status, Retry string
	Available, Disabled  bool
	OnRetry              func()
}

func (k Kit) CaptureEngineStatus(c *ui.Context, options CaptureEngineStatusOptions) {
	k.SettingsField(c, SettingsFieldOptions{}).ColumnSpan(-1).Children(func() {
		k.SettingsDetailLabel(c, options.Label)
		patterns.StatusActions(c, options.Status, options.Available, func() {
			if k.CompactSettingsAction(c, options.Retry, options.Disabled).Clicked() && options.OnRetry != nil {
				options.OnRetry()
			}
		})
	})
}

func (k Kit) SettingsStatusBadge(c *ui.Context, label string, available bool) {
	patterns.StatusBadge(c, label, available)
}

func (k Kit) FixedCaptureRenderer(c *ui.Context, label, value string) {
	k.SettingsField(c, SettingsFieldOptions{Detail: true}).Children(func() {
		k.SettingsDetailLabel(c, label)
		ui.Text(c, value).FontSize(12).TextColor(c.Theme().TextMuted).Wrap()
	})
}

// SettingsDetailLabel keeps the label width consistent in horizontal detail rows.
func (k Kit) SettingsDetailLabel(c *ui.Context, label string) {
	// The horizontal settings label reserves the same 9 em as its Web counterpart.
	k.SettingsLabel(c, label).Width(144).MaxWidthPercent(100).Grow(1).Shrink(0).Wrap()
}
