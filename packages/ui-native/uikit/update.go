package uikit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type UpdateAction uint8

const (
	UpdateCheck UpdateAction = iota
	UpdateInstall
	UpdateReleases
)

var updateActionIcons = map[UpdateAction]*ui.SVG{
	UpdateCheck: icon("RefreshCw"), UpdateInstall: settingsExportIcon, UpdateReleases: headerIcons["open"],
}

func (k Kit) UpdateActions(_ *ui.Context, draw func()) {
	style := k.style("updateActions")
	ui.Row().Style(s.Width(s.Percent(100)), s.Wrap(true), s.Align(s.Center), s.GapX(style.ColumnGap), s.GapY(style.RowGap),
		s.Margin(style.MarginTop, 0, style.MarginBottom)).Children(draw)
}

func (k Kit) UpdateAction(c *ui.Context, action UpdateAction, label string, disabled bool) ui.Element {
	button := ui.ButtonBase().Label(label).Disabled(disabled).FocusRing(true).Style(s.Align(s.Center), s.Cursor(actionCursor(disabled)))
	style := k.style("updateAction")
	if disabled {
		style = k.style("updateActionDisabled")
	} else {
		hover := k.style("updateActionHover")
		button.Style(widgetStatePaint(s.Hover, hover, s.TextColor(styleColor(hover.Text))))
	}
	paint(button.Style(s.Height(style.Height), s.Gap(style.ColumnGap)), k.animatePaint(button, style)).Children(func() {
		if symbol := updateActionIcons[action]; symbol != nil {
			ui.Icon(symbol).Style(s.Width(14), s.Height(14), s.TextColor(styleColor(style.Text)), s.Shrink(0)).PassThrough(true)
		}
		text(c, label, style).Style(s.SingleLine(true)).PassThrough(true)
	})
	return button
}

// UpdateProgressOptions describes a download or an update being installed.
// A negative fraction represents a download of unknown size.
type UpdateProgressOptions struct {
	Status, Amount, Label, Verified string
	Fraction                        float64
}

func (k Kit) UpdateVersionRow(c *ui.Context, label, version string) {
	style := k.style("updateVersion")
	if version == "" {
		version = "—"
	} else {
		version = "v" + version
	}
	ui.Row().Style(s.Width(s.Percent(100)), s.Gap(style.ColumnGap), s.Margin(style.MarginTop, 0, style.MarginBottom),
		s.Wrap(true), s.Justify(s.SpaceBetween)).Children(func() {
		text(c, label, style)
		text(c, version, k.style("updateVersionValue")).Selectable()
	})
}

func (k Kit) UpdateProgress(c *ui.Context, options UpdateProgressOptions) {
	style, track := k.style("updateProgressText"), k.style("updateProgressTrack")
	ui.Column().Style(s.Width(s.Percent(100))).Role(ui.RoleStatus).Children(func() {
		ui.Row().Style(s.Width(s.Percent(100)), s.Gap(8), s.Wrap(true), s.Justify(s.SpaceBetween)).Children(func() {
			text(c, options.Status, style)
			text(c, options.Amount, style).Style(s.SingleLine(true))
		})
		ui.ProgressBar(options.Fraction).Style(s.Width(s.Percent(100)), s.Height(track.Height), s.MarginTop(track.MarginTop),
			s.Background(styleColor(track.Fill)), s.Radius(track.Height/2), s.TextColor(styleColor(k.style("updateProgressFill").Fill))).
			Label(options.Label).Value(options.Amount)
		if options.Verified != "" {
			label := k.style("updateProgressVerified")
			ui.Row().Style(s.Width(s.Percent(100)), s.Gap(5), s.Margin(label.MarginTop, 0, label.MarginBottom), s.Align(s.Center)).Children(func() {
				ui.Icon(updateVerifiedIcon).Style(s.Width(14), s.Height(14), s.TextColor(styleColor(label.Text)), s.Shrink(0))
				text(c, options.Verified, label)
			})
		}
	})
}

var updateVerifiedIcon = icon("ShieldCheck")
