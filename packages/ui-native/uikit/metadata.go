package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
)

// PreviewMetadataIcon draws a source, file type, or timestamp icon.
func PreviewMetadataIcon(_ *ui.Context, kind string) { controls.MetadataIcon(kind) }
