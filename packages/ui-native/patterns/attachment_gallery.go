// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
)

type AttachmentGalleryOptions struct {
	Label    string
	Width    float32
	TextSize float32
	Compact  bool
	Expanded bool
	Video    bool
}

var attachmentSymbols = map[string]*ui.SVG{
	"image": controls.Glyph("Image"), "video": controls.Glyph("Video"), "audio": controls.Glyph("Music"),
	"archive": controls.Glyph("FileArchive"), "code": controls.Glyph("FileCode"), "spreadsheet": controls.Glyph("FileSpreadsheet"),
	"presentation": controls.Glyph("FileChartColumn"), "document": controls.Glyph("FileText"), "file": controls.Glyph("File"),
}

type attachmentGalleryLayout struct {
	count, columns, overflowNames, lastSpan, omitted int
	media                                            bool
}

func layoutAttachmentGallery(files []PreviewAttachment, width float32, compact, expanded bool) attachmentGalleryLayout {
	media := slices.ContainsFunc(files, func(file PreviewAttachment) bool { return file.Bitmap != nil })
	rows, cellWidth := 4, float32(134)
	if expanded {
		rows = 8
	} else if compact {
		rows = 2
	}
	if media {
		cellWidth = 116
		if compact && !expanded {
			cellWidth = 78
		}
	}
	available := min(4, max(1, int((max(1, width)+6)/cellWidth)))
	columns := 1
	if media {
		columns = min(available, max(1, len(files)))
	} else if !expanded {
		columns = min(available, max(1, (len(files)+rows-1)/rows))
	}
	capacity := columns * rows
	if media {
		capacity = columns
	}
	layout := attachmentGalleryLayout{media: media, columns: columns, count: min(capacity, len(files)), lastSpan: 1}
	if !media {
		if len(files) > capacity {
			layout.count--
		} else if layout.count != 0 {
			layout.lastSpan = columns - (layout.count-1)%columns
		}
	} else {
		nameCapacity := columns
		if expanded {
			nameCapacity = 6
		}
		remaining := len(files) - layout.count
		layout.overflowNames = remaining
		if remaining > nameCapacity {
			layout.overflowNames = nameCapacity - 1
		}
	}
	layout.omitted = len(files) - layout.count - layout.overflowNames
	return layout
}

// AttachmentGallery displays compact thumbnails or the expanded file list.
// Width is the space available to the gallery in DIPs, after parent padding.
func (k *Cards) AttachmentGallery(c *ui.Context, files []PreviewAttachment, options AttachmentGalleryOptions) {
	if options.Width <= 0 {
		size := c.Size()
		ui.Dynamic(func() {
			sized := options
			sized.Width = size.Get().Width
			if sized.Width > 0 {
				k.attachmentGallery(c, files, sized)
			}
		})
		return
	}
	k.attachmentGallery(c, files, options)
}

func (k *Cards) attachmentGallery(c *ui.Context, files []PreviewAttachment, options AttachmentGalleryOptions) {
	if !options.Expanded {
		firstVideo := slices.ContainsFunc(files, func(file PreviewAttachment) bool {
			return file.Bitmap != nil && (options.Video || AttachmentKind(file.Name) == "video")
		})
		if firstVideo {
			files = slices.Clone(files)
			for i := range files {
				if options.Video || AttachmentKind(files[i].Name) == "video" {
					files[i].Bitmap = nil
				}
			}
		}
	}
	layout := layoutAttachmentGallery(files, options.Width, options.Compact, options.Expanded)
	labelStyle := k.look.Filename
	if options.Compact && !options.Expanded {
		labelStyle = k.look.CompactFilename
	}
	if options.Expanded {
		labelStyle.Size = 12
	} else if options.TextSize > 0 {
		labelStyle.Size = options.TextSize
	}
	if labelStyle.LineHeight > 0 {
		labelStyle.Height = max(16, labelStyle.Size*labelStyle.LineHeight)
	}
	iconStyle := k.look.FileIcon
	cellWidth := (max(1, options.Width) - float32(layout.columns-1)*6) / float32(layout.columns)
	ui.Column().Style(style.Width(style.Percent(100)), style.Gap(4)).Label(fmt.Sprintf("%s × %d", options.Label, len(files))).Children(func() {
		drawGrid := func(items []PreviewAttachment, thumbnails, showOverflow bool, lastSpan int) {
			count := len(items)
			if showOverflow {
				count++
			}
			grid := ui.Box().Style(style.Width(style.Percent(100)), style.Columns(style.Repeat(layout.columns, style.Fr(1))),
				style.GapX(6), style.Align(style.Start))
			grid.Children(func() {
				for index := 0; index < count; index++ {
					cell := ui.Column().Style(style.MinWidth(0), style.Gap(4))
					if index == len(items)-1 {
						cell.Style(style.ColumnSpan(lastSpan))
					}
					cell.Children(func() {
						if index == len(items) {
							formText(c, "…", labelStyle).Style(style.TextColor(widgetpaint.Color(iconStyle.Text)))
							return
						}
						file := items[index]
						if thumbnails && file.Bitmap != nil {
							if options.Expanded {
								ui.Image(file.Bitmap).Fit(ui.Contain).Style(style.Width(style.Percent(100)), style.Height(160), style.Radius(4))
							} else {
								k.CardImage(c, CardImageOptions{Source: file.Bitmap, Width: cellWidth, Compact: options.Compact, Label: file.Name})
							}
							if !options.Expanded {
								return
							}
						}
						ui.Row().Style(style.Width(style.Percent(100)), style.Height(labelStyle.Height), style.Align(style.Center), style.Gap(5)).Tooltip(file.Name).Children(func() {
							symbol := attachmentSymbols[AttachmentKind(file.Name)]
							ui.Icon(symbol).Style(style.Width(16), style.Height(16), style.Shrink(0), style.TextColor(widgetpaint.Color(iconStyle.Text)))
							formText(c, file.Name, labelStyle).Style(style.Grow(1), style.SingleLine(true))
						})
					})
				}
			})
		}
		drawGrid(files[:layout.count], layout.media, !layout.media && layout.omitted > 0, layout.lastSpan)
		if layout.media && (layout.overflowNames > 0 || layout.omitted > 0) {
			drawGrid(files[layout.count:layout.count+layout.overflowNames], false, layout.omitted > 0, 1)
		}
	})
}
