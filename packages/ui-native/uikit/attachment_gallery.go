package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

type AttachmentGalleryOptions = patterns.AttachmentGalleryOptions

func (k Kit) AttachmentGallery(c *ui.Context, files []PreviewAttachment, o AttachmentGalleryOptions) {
	k.Cards().AttachmentGallery(c, files, o)
}
