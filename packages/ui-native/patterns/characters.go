// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// Characters renders a caller-owned catalog. The host supplies the values,
// alternate artwork, groups, favorites and selection callbacks.
type Characters struct{ look theme.CharactersAppearance }

func NewCharacters(look theme.CharactersAppearance, font string, opacity func() int) *Characters {
	if font != "" || opacity != nil {
		for _, ptr := range []**theme.WidgetStyle{&look.TileHover, &look.TilePressed} {
			if *ptr != nil {
				style := widgetpaint.WithHost(**ptr, font, opacity)
				*ptr = &style
			}
		}
		for _, part := range []*theme.WidgetStyle{
			&look.Tabs,
			&look.Tab,
			&look.TabActive,
			&look.Content,
			&look.Group,
			&look.GroupTitle,
			&look.Grid,
			&look.Tile,
			&look.AddTile,
			&look.AddTileHover,
			&look.FavoriteTile,
			&look.FavoriteRemove,
			&look.FavoriteFrame,
			&look.FavoriteGrid,
			&look.FavoriteTip,
			&look.FavoriteEmpty,
			&look.FavoriteEmptyTitle,
			&look.FavoriteEmptyHint,
			&look.FavoriteDrop,
			&look.EmptyLabel,
		} {
			*part = widgetpaint.WithHost(*part, font, opacity)
		}
	}
	return &Characters{look: look}
}

type CharacterTab struct {
	ID, Label string
}

type CharacterChoice struct {
	Value   string            `json:"value"`
	Name    string            `json:"name"`
	Preview *CharacterPreview `json:"-"`
}

// CharacterPreview changes the tile artwork while Value remains its text action.
type CharacterPreview struct {
	Bitmap func() *ui.Bitmap
	Font   string
	Code   string
}

// CharacterPanel reserves the same outer padding and section gaps as the Web picker.
func (k *Characters) CharacterPanel(_ *ui.Context, viewportWidth func() float32, draw func(contentWidth func() float32)) {
	inset := func() float32 {
		if viewportWidth() <= 520 {
			return 8
		}
		return 12
	}
	ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(8),
		s.Dynamic(func() s.Attr { return s.Padding(8, inset(), inset()) })).Children(func() {
		draw(func() float32 { return max(1, viewportWidth()-2*inset()) })
	})
}

// CharacterTabs draws the emoji, symbol and favorite tabs with their shared theme.
func (k *Characters) CharacterTabs(c *ui.Context, tabs []CharacterTab, active *ui.Signal[string], disabled func() bool, onSelect func(string)) {
	k.CharacterTabStrip(c, "", tabs, active, disabled, onSelect)
}

// CharacterTabStrip keeps the themed tabs while the host updates its active panel.
func (k *Characters) CharacterTabStrip(c *ui.Context, label string, tabs []CharacterTab, active *ui.Signal[string], disabled func() bool, onSelect func(string)) controls.TabSelection {
	style := k.look.Tabs
	options := make([]controls.TabOption, 0, len(tabs))
	for _, tab := range tabs {
		options = append(options, controls.TabOption{ID: tab.ID, Label: tab.Label, DisabledWhen: disabled})
	}
	return controls.TabStrip(c, controls.TabsOptions{Label: label, Value: active, Tabs: options, OnChange: onSelect}, controls.TabAppearance{
		List: func(list ui.Element) { widgetpaint.Paint(list.Style(s.Width(s.Fill), s.Gap(style.ColumnGap)), style) },
		Tab: func(button ui.Element, tab controls.TabOption, selected func() bool) {
			k.paintTab(button, tab.Label, selected)
		},
	})
}

func (k *Characters) paintTab(button ui.Element, label string, selected func() bool) {
	normal, active := k.look.Tab, k.look.TabActive
	current := func() theme.WidgetStyle {
		if selected() {
			return active
		}
		return normal
	}
	button.Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center),
		s.Dynamic(func() s.Attr { style := current(); return s.Of(s.Height(style.Height), widgetpaint.Attrs(style)) }))
	widgetpaint.Animate(button, normal, k.look.TransitionMs)
	button.Children(func() {
		ui.Text(func() string {
			if current().Uppercase {
				return strings.ToUpper(label)
			}
			return label
		}).PassThrough(true).Style(s.Dynamic(func() s.Attr { return widgetpaint.Text(current()) }))
	})
}

// CharacterContent applies the padding and vertical spacing shared by picker groups.
func (k *Characters) CharacterContent(_ *ui.Context, width float32, draw func(float32)) {
	style := k.look.Content
	ui.Column().Style(s.Width(s.Fill), s.Padding(style.Padding[0], style.Padding[1:]...), s.Gap(style.RowGap)).Children(func() {
		draw(max(1, width-style.Padding[1]-style.Padding[3]))
	})
}

// CharacterGrid fits tiles to the supplied content width and describes each glyph.
func (k *Characters) CharacterGrid(c *ui.Context, label string, entries []CharacterChoice, width float32, disabled func() bool, onSelect func(string)) {
	title, group, grid := k.look.GroupTitle, k.look.Group, k.look.Grid
	gap := grid.ColumnGap
	columns := characterChoiceColumns(width, gap, entries)
	ui.Column().Style(s.Width(s.Fill), s.Gap(group.RowGap)).Children(func() {
		widgetpaint.Paint(formText(c, label, title).Style(s.Width(s.Fill)), title)
		tileRows(c, len(entries), columns, width, gap, func(index int, cellWidth float32) {
			k.Tile(c, entries[index], cellWidth, disabled, onSelect)
		})
	})
}

func characterColumnCount(width, gap float32) int {
	return max(1, int((width+gap)/(34+gap)))
}

func characterChoiceColumns(width, gap float32, entries []CharacterChoice) int {
	if slices.ContainsFunc(entries, func(entry CharacterChoice) bool {
		return entry.Preview != nil && entry.Preview.Code != ""
	}) {
		return max(1, int((width+gap)/(88+gap)))
	}
	return characterColumnCount(width, gap)
}

func (k *Characters) Tile(c *ui.Context, entry CharacterChoice, width float32, disabled func() bool, onSelect func(string)) {
	tile := k.look.Tile
	button := ui.ButtonBase().Label(entry.Value).FocusRing(true).
		Disabled(func() bool { return disabled != nil && disabled() }).
		Style(s.Width(width), s.Height(tile.Height), s.Align(s.Center), s.Justify(s.Center),
			s.Cursor(s.CursorPointer), s.Disabled(s.Cursor(s.CursorDefault)))
	description := entry.Name
	preview := entry.Preview
	if preview != nil && preview.Code != "" {
		description += " · " + preview.Code
	}
	if description != "" {
		button.Description(description).Tooltip(description)
	}
	if hover := k.look.TileHover; hover != nil {
		button.Style(widgetpaint.State(s.Hover, *hover))
	}
	if pressed := k.look.TilePressed; pressed != nil {
		button.Style(widgetpaint.State(s.Pressed, *pressed))
	}
	style := widgetpaint.Animate(button, tile, k.look.TransitionMs)
	if ms := k.look.TransitionMs; ms > 0 {
		button.Style(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: time.Duration(ms) * time.Millisecond}, Pose: true}))
	}
	widgetpaint.Paint(button, style).Style(s.X(style.TranslateX), s.Y(style.TranslateY)).Children(func() {
		if preview != nil {
			if preview.Bitmap != nil {
				if bitmap := preview.Bitmap(); bitmap != nil {
					ui.Image(bitmap).Style(s.Width(24), s.Height(24)).PassThrough(true)
					return
				}
			}
			if preview.Code != "" {
				style.Size = 9
				ui.Column().Style(s.Width(s.Fill), s.Padding(0, 2), s.Gap(1), s.Align(s.Center), s.Justify(s.Center)).
					PassThrough(true).Children(func() {
					textStyle := s.Of(s.Width(s.Fill), s.Wrap(false), s.TextAlign(s.Center))
					formText(c, preview.Code, style).Style(textStyle).PassThrough(true)
					formText(c, entry.Name, style).Style(textStyle).PassThrough(true)
				})
				return
			}
			if preview.Font != "" {
				style.Font = preview.Font
				style.Weight = 400
			}
		}
		formText(c, entry.Value, style).Style(s.Wrap(false)).PassThrough(true)
	})
	if onSelect != nil {
		button.OnClick(func() { onSelect(entry.Value) })
	}
}

// TileGrid keeps empty slots at the end of the last row and sizes every row
// from the viewport instead of measuring track widths from its contents.
func (k *Characters) TileGrid(c *ui.Context, count, columns int, gap float32, draw func(int, float32)) {
	ui.Dynamic(func() {
		tileRows(c, count, columns, c.Size().Get().Width-16, gap, draw)
	})
}

func tileRows(_ *ui.Context, count, columns int, width, gap float32, draw func(int, float32)) {
	columns = max(1, columns)
	width = max(1, (width-float32(columns-1)*gap)/float32(columns))
	ui.Column().Style(s.Width(s.Fill), s.Gap(gap)).Children(func() {
		for start := 0; start < count; start += columns {
			ui.Row().Style(s.Width(s.Fill), s.Gap(gap)).Children(func() {
				for index := start; index < min(count, start+columns); index++ {
					draw(index, width)
				}
			})
		}
	})
}

func (k *Characters) AddTile(c *ui.Context, label string, width float32, disabled func() bool) ui.Element {
	var button ui.Element
	k.favoriteFrame(c, width, func(_ ui.Element, cell float32) {
		style := k.look.AddTile
		hover := k.look.AddTileHover
		button = ui.ButtonBase().Label(label).Tooltip(label).
			Disabled(func() bool { return disabled != nil && disabled() }).
			Style(s.Width(cell), s.Height(cell), s.Align(s.Center), s.Justify(s.Center),
				widgetpaint.State(s.Hover, hover), widgetpaint.State(s.FocusVisible, hover), widgetpaint.State(s.Disabled, style, s.Cursor(s.CursorDefault)),
				s.Cursor(s.CursorPointer))
		widgetpaint.Paint(button, widgetpaint.Animate(button, style, k.look.TransitionMs)).Children(func() {
			ui.Column().Style(s.Gap(style.RowGap), s.Align(s.Center)).Children(func() {
				ui.Icon(controls.Glyph("Plus")).Style(s.Width(18), s.Height(18), s.TextColor(widgetpaint.Color(style.Text))).PassThrough(true)
				formText(c, label, style).Style(s.TextAlign(s.Center), s.Wrap(true)).PassThrough(true)
			})
		})
	})
	return button
}

type FavoriteOptions struct {
	Name, RemoveLabel string
	Width             float32
	Disabled          func() bool
	Preview           func()
	OnChoose          func()
	OnRemove          func()
}

func (k *Characters) FavoriteTile(c *ui.Context, options FavoriteOptions) {
	k.favoriteFrame(c, options.Width, func(tile ui.Element, cell float32) {
		disabled := func() bool { return options.Disabled != nil && options.Disabled() }
		removeVisible, hovered := ui.NewSignal(false), ui.NewSignal(false)
		tile.OnHover(hovered.Set)
		style := k.look.FavoriteTile
		image := ui.ButtonBase().Label(options.Name).Tooltip(options.Name).Disabled(disabled).
			Style(s.Width(cell), s.Height(cell), s.Align(s.Center), s.Justify(s.Center),
				s.Cursor(s.CursorPointer), s.Disabled(s.Cursor(s.CursorDefault)))
		widgetpaint.Paint(image, style).Children(options.Preview)
		image.OnClick(options.OnChoose)
		if options.OnRemove == nil {
			return
		}
		toggleRemove := func() { removeVisible.Set(!removeVisible.Peek()) }
		image.OnPointer(func(event ui.PointerEvent) {
			if event.Button == 1 && event.Kind == ui.PointerRelease {
				toggleRemove()
			}
		}).OnShortcut(ui.Shift, ui.KeyF10, toggleRemove)
		ui.Show(func() bool { return removeVisible.Get() || hovered.Get() || tile.FocusWithin() }, func() {
			remove := k.look.FavoriteRemove
			button := ui.ButtonBase().Label(options.RemoveLabel).Tooltip(options.RemoveLabel).Disabled(disabled).
				Style(s.Position(s.Absolute), s.Right(-6), s.Top(-6), s.Width(20), s.Height(20),
					s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.Disabled(s.Cursor(s.CursorDefault)))
			widgetpaint.Paint(button, widgetpaint.Interactive(c, button, remove, false, k.look.TransitionMs)).Children(func() {
				ui.Icon(controls.Glyph("X")).Style(s.Width(12), s.Height(12), s.TextColor(s.Hex("#ffffff"))).PassThrough(true)
			})
			button.OnClick(func() {
				removeVisible.Set(false)
				options.OnRemove()
			})
		})
	})
}
