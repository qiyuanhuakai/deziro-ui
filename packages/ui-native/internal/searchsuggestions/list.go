package searchsuggestions

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Options describes suggestions for a caller-owned search input. Names are
// stable row keys and Active is the row highlighted by that input.
type Options struct {
	Label    string
	Status   func() string
	Retry    func() string
	Names    func() []string
	Active   *ui.Signal[string]
	Color    func(string) style.Color
	OnSelect func(string)
	OnRetry  func()
	OnList   func(*ui.ListElement[string, string])
	OnPanel  func(ui.Element)
}

// Skin is private to the scoped and compatibility renderers.
type Skin struct {
	RowHeight float32
	Panel     func(ui.Element)
	Heading   func()
	Retry     func()
	Status    func()
	Option    func(string, func() bool)
}

func Draw(c *ui.Context, anchor ui.Element, open *ui.Signal[bool], options Options, skin Skin) {
	draw(c, anchor, open, options, func() Skin { return skin })
}

func draw(c *ui.Context, anchor ui.Element, open *ui.Signal[bool], options Options, paint func() Skin) {
	size, fieldSize := c.Size(), anchor.Size()
	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		skin := paint()
		if options.OnPanel != nil {
			options.OnPanel(panel)
		}
		skin.Panel(panel.Style(style.Width(func() float32 {
			if width := fieldSize.Get().Width; width > 0 {
				return width
			}
			return max(0, size.Get().Width-8)
		})))
		skin.Heading()
		if options.Retry != nil {
			ui.Show(func() bool { return options.Retry() != "" }, skin.Retry)
		}
		empty := func() bool { return len(options.Names()) == 0 }
		if options.Status != nil {
			ui.Show(func() bool { return empty() && options.Status() != "" }, skin.Status)
		}
		list := ui.List(options.Names, func(name string) string { return name }, func(name string, cell ui.ListRow) {
			skin.Option(name, cell.Selected)
		}).Style(style.Width(style.Percent(100)), style.Height(func() float32 {
			return min(skin.RowHeight*float32(min(6, len(options.Names()))), max(72, size.Get().Height-190))
		})).Label(options.Label).RowHeight(skin.RowHeight).RowLabel(func(name string) string { return name })
		list.Hidden(empty)
		if options.Active != nil {
			list.Select(options.Active).SelectionColor(style.Transparent).SelectionTextColor(style.Palette.Text)
		}
		if options.OnList != nil {
			options.OnList(list)
		}
	})
}
