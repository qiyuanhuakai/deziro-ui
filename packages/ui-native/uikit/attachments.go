package uikit

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"html"
	"image"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

type PreviewAttachment = patterns.PreviewAttachment

var attachmentFigure = regexp.MustCompile(`<figure>(?:<img src="(data:image/png;base64,[A-Za-z0-9+/=]+)" alt="[^"]*">)?<figcaption>([^<]*)</figcaption></figure>`)

// ParsePreviewAttachments reads local thumbnails from canonical markup or falls back to filenames.
func ParsePreviewAttachments(markup, names string) []PreviewAttachment {
	if len(markup) <= 2*1024*1024 {
		matches := attachmentFigure.FindAllStringSubmatchIndex(markup, 256)
		rows := make([]PreviewAttachment, 0, len(matches))
		offset := 0
		for _, match := range matches {
			if match[0] != offset {
				break
			}
			row := PreviewAttachment{Name: html.UnescapeString(markup[match[4]:match[5]])}
			if match[2] >= 0 && len(rows) < 4 {
				encoded := strings.TrimPrefix(markup[match[2]:match[3]], "data:image/png;base64,")
				if len(encoded) <= 768*1024 {
					if raw, err := base64.StdEncoding.DecodeString(encoded); err == nil {
						config, _, err := image.DecodeConfig(bytes.NewReader(raw))
						if err == nil && config.Width > 0 && config.Height > 0 && config.Width <= 1024 && config.Height <= 1024 {
							row.Bitmap, _ = ui.DecodeBitmap(raw)
						}
						clear(raw)
					}
				}
			}
			rows = append(rows, row)
			offset = match[1]
		}
		if offset == len(markup) && len(rows) > 0 {
			return rows
		}
	}
	var rows []PreviewAttachment
	for _, name := range strings.Split(names, "\n") {
		if name != "" && len(rows) < 256 {
			rows = append(rows, PreviewAttachment{Name: filepath.Base(strings.ReplaceAll(name, "\\", "/"))})
		}
	}
	return rows
}

const AttachmentMaxNameRows = patterns.AttachmentMaxNameRows

func AttachmentFilenameHeight(count int) int { return patterns.AttachmentFilenameHeight(count) }
func AttachmentGalleryHeight(width, count int) int {
	return patterns.AttachmentGalleryHeight(width, count)
}
func AttachmentPreview(c *ui.Context, rows []PreviewAttachment) { patterns.AttachmentPreview(c, rows) }

// HistoryAttachments shows filenames inside a clipboard card.
func HistoryAttachments(c *ui.Context, rows []PreviewAttachment, compact bool) {
	shown := min(3, len(rows))
	if compact {
		shown = min(1, shown)
	}
	for _, row := range rows[:shown] {
		patterns.AttachmentName(c, row.Name)
	}
	if shown < len(rows) {
		ui.Text(fmt.Sprintf("+%d", len(rows)-shown)).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
	}
}
