package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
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

func (k Kit) UpdateActions(c *ui.Context, draw func()) { k.Form().Commands(c, draw) }
func (k Kit) UpdateAction(c *ui.Context, action UpdateAction, label string, disabled bool) ui.Element {
	return k.Form().Command(c, updateActionIcons[action], label, disabled)
}

// UpdateProgressOptions describes a download or an update being installed.
// A negative fraction represents a download of unknown size.
type UpdateProgressOptions struct {
	Status, Amount, Label, Verified string
	Fraction                        float64
}

func (k Kit) UpdateVersionRow(c *ui.Context, label, version string) {

	if version == "" {
		version = "—"
	} else {
		version = "v" + version
	}
	k.Form().ValuePair(c, label, version)
}
func (k Kit) UpdateProgress(c *ui.Context, options UpdateProgressOptions) {
	k.Form().Progress(c, patterns.ProgressOptions{Status: options.Status, Amount: options.Amount, Label: options.Label, Fraction: options.Fraction, Note: options.Verified, Symbol: updateVerifiedIcon})
}

var updateVerifiedIcon = icon("ShieldCheck")
