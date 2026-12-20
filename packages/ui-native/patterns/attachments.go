// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
)

// PreviewAttachment is a filename and an optional bounded thumbnail.
type PreviewAttachment struct {
	Name   string
	Bitmap *ui.Bitmap
}

// AttachmentKind returns a display hint inferred from a filename, without opening it.
func AttachmentKind(name string) string {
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
							AttachmentName(c, row.Name)
						})
					}
				})
			}
			limit := shown + names
			for _, row := range rows[shown:limit] {
				AttachmentName(c, row.Name)
			}
			if limit < len(rows) {
				ui.Text("…").Style(style.FontSize(13), style.TextColor(style.Palette.TextMuted))
			}
		})
	})
}

// AttachmentName renders a filename and its type icon.
func AttachmentName(_ *ui.Context, name string) {
	ui.Row().Style(style.Width(style.Percent(100)), style.Height(22), style.Gap(5)).Children(func() {
		controls.MetadataIcon(AttachmentKind(name))
		ui.Text(name).Style(style.Grow(1), style.SingleLine(true), style.FontSize(12))
	})
}
