// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// CardImageOptions describes the visible state of a thumbnail in a card.
type CardImageOptions struct {
	Source                      ui.ImageSource
	Width                       float32
	Label, Unavailable, Missing string
	Compact                     bool
}

var cardImageOff = controls.Glyph("ImageOff")

func (k *Cards) CardImage(c *ui.Context, options CardImageOptions) {
	if options.Width <= 0 {
		size := c.Size()
		ui.Dynamic(func() {
			sized := options
			sized.Width = size.Get().Width
			k.cardImage(c, sized)
		})
		return
	}
	k.cardImage(c, options)
}

func (k *Cards) cardImage(c *ui.Context, options CardImageOptions) {
	base, pending, missing, unavailable := &k.look.Image, &k.look.ImageLoading, &k.look.ImageMissing, &k.look.ImageUnavailable
	if options.Compact {
		base, pending, missing, unavailable = &k.look.CompactImage, &k.look.CompactImageLoading, &k.look.CompactImageMissing, &k.look.CompactImageUnavailable
	}
	switch {
	case options.Missing != "":
		style := *missing
		k.cardImagePlaceholder(c, style, options.Width, options.Missing, true)
	case options.Source != nil:
		style := *base
		if style.MaxHeight <= 0 {
			style.MaxHeight = 100
			if options.Compact {
				style.MaxHeight = 44
			}
		}
		width, height := cardImageSize(options.Source, options.Width, style)
		widgetpaint.Paint(ui.Image(func() ui.ImageSource { return options.Source }).Fit(ui.Contain).
			Style(s.Width(width), s.Height(height)).Label(options.Label), style)
	case options.Unavailable != "":
		style := *unavailable
		k.cardImagePlaceholder(c, style, options.Width, options.Unavailable, false)
	default:
		style := *pending
		widgetpaint.Paint(ui.Box().Style(s.Width(min(options.Width, style.Width)), s.Height(style.Height)), style).PassThrough(true)
	}
}

func cardImageSize(source ui.ImageSource, available float32, style theme.WidgetStyle) (float32, float32) {
	var width, height float32
	switch src := source.(type) {
	case *ui.Bitmap:
		w, h := src.Size()
		width, height = float32(w), float32(h)
	case *ui.SVG:
		width, height = src.Size()
	}
	borderWidth, borderHeight := horizontalBorders(style), 2*style.BorderWidth
	if widths := style.BorderWidths; widths != nil {
		borderHeight = widths[0] + widths[2]
	}
	innerWidth := max(1, available-borderWidth)
	innerHeight := max(1, style.MaxHeight-borderHeight)
	ratio := min(1, innerWidth/max(1, width), innerHeight/max(1, height))
	minimum := min(available, style.MinWidth)
	if width*ratio+borderWidth < minimum {
		ratio = min((minimum-borderWidth)/max(1, width), innerHeight/max(1, height))
	}
	return min(available, max(minimum, width*ratio+borderWidth)), height*ratio + borderHeight
}

func (k *Cards) cardImagePlaceholder(c *ui.Context, style theme.WidgetStyle, width float32, label string, missing bool) {
	box := ui.Row().Style(s.Width(width), s.MinHeight(style.MinHeight), s.Align(s.Center), s.Justify(s.Center), s.Gap(style.ColumnGap))
	iconSize := float32(20)
	if missing {
		box.Style(s.Direction(s.Vertical), s.Gap(style.RowGap), s.Height(style.Height))
		iconSize = 24
	}
	widgetpaint.Paint(box, style).Children(func() {
		ui.Icon(cardImageOff).Style(s.Width(iconSize), s.Height(iconSize), s.TextColor(widgetpaint.Color(style.Text)))
		formText(c, label, style).Style(s.Wrap(true), s.TextAlign(s.Center))
	})
}
