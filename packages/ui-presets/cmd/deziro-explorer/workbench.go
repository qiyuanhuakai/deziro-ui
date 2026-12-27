// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package main

import (
	"fmt"
	"go/scanner"
	"go/token"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Highlight only valid lexical tokens. Display tabs as spaces but preserve
// the original body, including tabs, for clipboard and file exports.
func highlight(source string) []ui.Span {
	line := strings.ReplaceAll(source, "\t", "    ")
	var scan scanner.Scanner
	f := token.NewFileSet().AddFile("example.go", -1, len(line))
	scan.Init(f, []byte(line), nil, scanner.ScanComments)
	var spans []ui.Span
	start := 0
	for {
		pos, kind, value := scan.Scan()
		if kind == token.EOF {
			break
		}
		if value == "" || value == "\n" {
			continue
		}
		var color string
		switch {
		case kind == token.STRING || kind == token.CHAR:
			color = "#9ce0c4"
		case kind == token.INT || kind == token.FLOAT:
			color = "#f5b983"
		case kind.IsKeyword():
			color = "#c4abff"
		case kind == token.IDENT && value[0] >= 'A' && value[0] <= 'Z':
			color = "#91c4ff"
		default:
			continue
		}
		at := f.Offset(pos)
		if start < at {
			spans = append(spans, ui.Span{Text: line[start:at]})
		}
		spans = append(spans, ui.Span{Text: value, Style: s.TextColor(s.Hex(color))})
		start = at + len(value)
	}
	if start < len(line) {
		spans = append(spans, ui.Span{Text: line[start:]})
	}
	return spans
}

func (x *explorer) codePanel(height func() float32) {
	c := ui.Current()
	ui.Column().Style(s.Width(s.Fill), s.Height(height), s.NoShrink(true), s.Background(s.Hex("#1d2130")), s.TextColor(s.Hex("#e3e5f0")),
		s.Radius(12), s.Overflow(s.Clip)).Children(func() {
		ui.DynamicOn(func() string { return x.current.Get().code(x.state.Get()) }, func(source string) {
			ui.Row().Style(s.Width(s.Fill), s.Height(44), s.NoShrink(true), s.Align(s.Center), s.PaddingX(15), s.Gap(9),
				s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Hex("#333747"))).Children(func() {
				icon("code", 17).Style(s.TextColor(s.Hex("#b5a7ff")))
				ui.Text("Go").Style(s.FontSize(13), s.FontWeight(s.Semibold))
				ui.Text(" / ").Style(s.FontSize(13), s.TextColor(s.Hex("#737b92")))
				ui.Text("Example").Style(s.FontSize(13), s.TextColor(s.Hex("#aeb6cc")))
				ui.Box().Style(s.Grow(1))
				ui.Show(func() bool { return x.copied.Get() == source }, func() {
					icon("check", 15).Style(s.TextColor(s.Hex("#9ce0c4")))
				})
				chromeAction("copy", "Copy code", func() {
					c.Clipboard().SetText(source)
					x.copied.Set(source)
				}, false).Style(s.TextColor(s.Hex("#e3e5f0")), s.Hover(s.Background(s.Hex("#393e55"))), s.Height(28))
			})
			mono := x.chrome.Controls().MonospaceFont()
			ui.Column().Style(s.Width(s.Fill), s.MinHeight(0), s.Grow(1), s.Overflow(s.ScrollBoth), s.Padding(13, 16), s.Gap(2)).Children(func() {
				for i, line := range strings.Split(strings.TrimSuffix(source, "\n"), "\n") {
					ui.Row().Style(s.Gap(16), s.MinHeight(18), s.NoShrink(true), s.Font(mono), s.FontSize(13)).Children(func() {
						ui.Text(fmt.Sprintf("%2d", i+1)).Style(s.TextColor(s.Hex("#9099b0")), s.Width(20)).AccessHidden(true)
						ui.Spans(highlight(line)).Style(s.SingleLine(true), s.NoShrink(true))
					})
				}
			})
		})
	})
}

func drawGrid(p *ui.Painter, r ui.Rect) {
	dot := s.Hex("#d7dce7")
	for x := r.X + 10; x < r.X+r.W; x += 17 {
		for y := r.Y + 10; y < r.Y+r.H; y += 17 {
			p.Fill(ui.Rect{X: x, Y: y, W: 1.8, H: 1.8}, dot, .9)
		}
	}
}

func stageHeight(p preview) float32 { return float32(max(350, min(438, p.height+78))) }

func (x *explorer) stage(p preview) {
	kit, err := p.kit()
	if err != nil {
		ui.Text(err.Error())
		return
	}
	frozen := p.needsFrame()
	ui.Column().Style(s.Width(s.Fill), s.Background(panel), s.BorderWidth(1), s.BorderColor(line), s.Radius(12), s.Overflow(s.Clip),
		s.Height(stageHeight(p)), s.NoShrink(true)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Align(s.Center), s.Justify(s.Center), s.Padding(14),
			s.Overflow(s.Clip), s.Background(s.Hex("#f0f2f8"))).Draw(drawGrid).Children(func() {
			canvas := ui.Column().Style(s.Width(p.width), s.Height(p.height), s.MaxWidth(s.Percent(100)), s.MaxHeight(s.Percent(100)),
				s.Radius(11), s.Overflow(s.Clip), s.Background(panel), s.BorderWidth(1), s.BorderColor(s.RGBA(34, 42, 82, .09)),
				s.Shadow(s.BoxShadow{Y: 5, Blur: 17, Color: s.RGBA(26, 35, 72, .10)}))
			canvas.Children(func() {
				if !frozen {
					p.draw(kit)
					return
				}
				frame, err := p.frame()
				if err != nil {
					ui.Text(err.Error()).Style(s.Wrap(true))
					return
				}
				ui.Image(ui.NewBitmap(frame)).Fit(ui.Contain).Label(p.demo.title+" preview").Style(s.Width(s.Fill), s.Height(s.Fill))
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Height(40), s.PaddingX(15), s.Gap(8), s.Align(s.Center),
			s.BorderWidth(1, 0, 0, 0), s.BorderColor(line), s.TextColor(quiet), s.FontSize(12)).Children(func() {
			color, label := s.Hex("#13996e"), "Live"
			if frozen {
				color, label = accent, "Snapshot"
			}
			ui.Box().Style(s.Width(7), s.Height(7), s.Radius(4), s.Background(color))
			ui.Text(label).Style(s.TextColor(body), s.FontWeight(s.Medium))
			ui.Box().Style(s.Width(1), s.Height(12), s.Background(line), s.MarginX(3))
			ui.Text(p.name()).Style(s.MinWidth(0), s.SingleLine(true), s.Grow(1)).TooltipTruncated()
			ui.Text(fmt.Sprintf("%d × %d", p.width, p.height))
		})
	})
}

func (x *explorer) workbench() {
	const pad, gap = 23, 18
	area := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Scroll), s.Padding(pad, 24), s.Gap(gap))
	viewport := area.Size()
	area.Children(func() {
		heading := ui.Column().Style(s.Width(s.Fill), s.Gap(5), s.NoShrink(true))
		title := heading.Size()
		heading.Children(func() {
			ui.Text(func() string { return x.current.Get().title }).Style(s.FontWeight(s.Bold), s.FontSize(24), s.LetterSpacing(-.65))
			ui.Text(func() string { return x.current.Get().description }).Style(s.Wrap(true), s.FontSize(13), s.TextColor(quiet))
		})
		type key struct {
			params   preview
			sequence int
		}
		ui.DynamicOn(func() key { return key{x.preview(), x.reset.Get()} }, func(k key) { x.stage(k.params) })
		x.codePanel(func() float32 {
			return max(190, viewport.Get().Height-2*pad-2*gap-title.Get().Height-stageHeight(x.preview()))
		})
	})
}
