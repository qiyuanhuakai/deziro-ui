package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

type CLISettingField = patterns.ToolField
type CLISettingGuide = patterns.ToolGuide
type CLISettingsStatus = patterns.ToolStatus
type CLISettingsOptions = patterns.ToolSettingsOptions

func (k Kit) CLISettings(c *ui.Context, options CLISettingsOptions) {
	k.Form().ToolSettings(c, options)
}
