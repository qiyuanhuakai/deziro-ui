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
)

// PreviewAttachment is a filename and an optional bounded thumbnail.
type PreviewAttachment struct {
	Name   string
	Bitmap *ui.Bitmap
}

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

func attachmentIconKind(name string) string {
	extension := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
	for kind, extensions := range map[string]string{
		"image": " png jpg jpeg gif webp bmp avif svg ico tiff ", "video": " mp4 mov mkv webm avi wmv m4v ",
		"audio": " mp3 wav flac ogg m4a aac ", "archive": " zip 7z rar gz tar bz2 xz ",
		"spreadsheet": " xls xlsx csv ods ", "presentation": " ppt pptx odp ",
		"document": " pdf doc docx txt md rtf odt ", "code": " rs go js ts tsx py json html css xml sh ",
	} {
		if extension != "" && strings.Contains(extensions, " "+extension+" ") {
			return kind
		}
	}
	return "file"
}

const (
	attachmentChromeHeight    = 90
	attachmentSummaryHeight   = 22
	attachmentRowHeight       = 30
	attachmentThumbnailHeight = 100
	AttachmentMaxNameRows     = 6
)

func attachmentHeaderHeight(count int) int {
	height := attachmentChromeHeight + attachmentSummaryHeight
	if count > 1 {
		height += attachmentSummaryHeight
	}
	return height
}

func AttachmentFilenameHeight(count int) int {
	return attachmentHeaderHeight(count) + min(AttachmentMaxNameRows, count)*attachmentRowHeight
}

// AttachmentGalleryHeight fits the gallery's thumbnail row and visible filenames.
func AttachmentGalleryHeight(width, count int) int {
	tiles := attachmentTileCount(float32(width), count)
	return attachmentHeaderHeight(count) + attachmentThumbnailHeight + attachmentRowHeight +
		min(AttachmentMaxNameRows, count-tiles)*attachmentRowHeight
}

func attachmentTileCount(width float32, count int) int {
	return min(count, max(1, min(4, int((width-20)/110))))
}

func attachmentPreviewCapacity(width, height float32, count int, media bool) (tiles, names int, thumbnail float32) {
	// The shared preview chrome occupies at most 90 DIPs. Reserve a final
	// complete text row for overflow instead of clipping the last filename.
	budget := max(0, height-float32(attachmentHeaderHeight(count)))
	if media && budget >= 110 {
		tiles = attachmentTileCount(width, count)
		thumbnail = min(attachmentThumbnailHeight, budget-attachmentRowHeight)
		budget -= thumbnail + attachmentRowHeight
	}
	names = min(count-tiles, max(0, min(AttachmentMaxNameRows, int(budget/attachmentRowHeight))))
	return
}

// AttachmentPreview draws the attachment gallery for an expanded preview window.
func AttachmentPreview(c *ui.Context, rows []PreviewAttachment) {
	media := false
	for _, row := range rows {
		media = media || row.Bitmap != nil
	}
	size := c.Size()
	ui.Column().Style(style.Width(style.Percent(100)), style.Height(style.Percent(100)), style.Gap(8)).Children(func() {
		if len(rows) > 1 {
			ui.Text(fmt.Sprintf("× %d", len(rows))).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
		}
		ui.Dynamic(func() {
			bounds := size.Get()
			shown, names, thumbnail := attachmentPreviewCapacity(bounds.Width, bounds.Height, len(rows), media)
			if shown > 0 {
				ui.Row().Style(style.Width(style.Percent(100)), style.Gap(6)).Children(func() {
					for _, row := range rows[:shown] {
						ui.Column().Style(style.Width(0), style.Grow(1), style.Gap(4)).Children(func() {
							if row.Bitmap != nil {
								ui.Image(row.Bitmap).Fit(ui.Contain).Style(style.Width(style.Percent(100)), style.Height(thumbnail))
							}
							drawAttachmentName(c, row.Name)
						})
					}
				})
			}
			limit := shown + names
			for _, row := range rows[shown:limit] {
				drawAttachmentName(c, row.Name)
			}
			if limit < len(rows) {
				ui.Text("…").Style(style.FontSize(13), style.TextColor(style.Palette.TextMuted))
			}
		})
	})
}

func drawAttachmentName(c *ui.Context, name string) {
	ui.Row().Style(style.Width(style.Percent(100)), style.Height(22), style.Gap(5)).Children(func() {
		PreviewMetadataIcon(c, attachmentIconKind(name))
		ui.Text(name).Style(style.Grow(1), style.SingleLine(true), style.FontSize(12))
	})
}

// HistoryAttachments shows filenames inside a clipboard card.
func HistoryAttachments(c *ui.Context, rows []PreviewAttachment, compact bool) {
	shown := min(3, len(rows))
	if compact {
		shown = min(1, shown)
	}
	for _, row := range rows[:shown] {
		drawAttachmentName(c, row.Name)
	}
	if shown < len(rows) {
		ui.Text(fmt.Sprintf("+%d", len(rows)-shown)).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
	}
}
