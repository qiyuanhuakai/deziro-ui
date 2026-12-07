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
	k.SettingsField(c, SettingsFieldOptions{Detail: true}).Style(s.ColumnSpan(-1)).Children(func() {
		k.SettingsDetailLabel(c, options.Label)
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(8), s.MinWidth(0)).Children(func() {
			disabled := func() bool { return options.Disabled }
			k.settingsAction(c, options.Region, disabled, 0, nil, captureCamera).OnClick(options.OnRegion)
			k.settingsAction(c, options.Full, disabled, 0, nil, captureCamera).OnClick(options.OnFull)
		})
	})
	if options.Error != "" {
		ui.Text(options.Error).Style(s.ColumnSpan(-1), s.TextColor(s.Palette.Danger), s.Wrap(true))
	}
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
	// The horizontal settings label reserves the same 9 em as its Web counterpart.
	k.SettingsLabel(c, label).Style(s.Width(144), s.MaxWidth(s.Percent(100)), s.Grow(1), s.NoShrink(true), s.Wrap(true))
}
