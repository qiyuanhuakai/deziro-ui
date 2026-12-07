package uikit

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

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
func (k Kit) CharacterPanel(_ *ui.Context, viewportWidth func() float32, draw func(contentWidth func() float32)) {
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

func (k Kit) EmojiTabs(c *ui.Context, emojiLabel, favoritesLabel string, favorites *ui.Signal[bool], disabled func() bool, selectFavorites func(bool)) {
	selected := ui.NewSignal("emoji")
	ui.Watch(favorites.Get, func(value, _ bool) {
		if value {
			selected.Set("favorites")
		} else {
			selected.Set("emoji")
		}
	})
	k.CharacterTabs(c, []CharacterTab{{"emoji", emojiLabel}, {"favorites", favoritesLabel}}, selected, disabled,
		func(tab string) { selectFavorites(tab == "favorites") })
}

// CharacterTabs draws the emoji, symbol and favorite tabs with their shared theme.
func (k Kit) CharacterTabs(c *ui.Context, tabs []CharacterTab, active *ui.Signal[string], disabled func() bool, onSelect func(string)) {
	k.CharacterTabStrip(c, "", tabs, active, disabled, onSelect)
}

// CharacterTabStrip keeps the themed tabs while the host updates its active panel.
func (k Kit) CharacterTabStrip(c *ui.Context, label string, tabs []CharacterTab, active *ui.Signal[string], disabled func() bool, onSelect func(string)) controls.TabSelection {
	style := k.style("emojiTabs")
	options := make([]controls.TabOption, 0, len(tabs))
	for _, tab := range tabs {
		options = append(options, controls.TabOption{ID: tab.ID, Label: tab.Label, DisabledWhen: disabled})
	}
	return controls.TabStrip(c, controls.TabsOptions{Label: label, Value: active, Tabs: options, OnChange: onSelect}, controls.TabAppearance{
		List: func(list ui.Element) { paint(list.Style(s.Width(s.Fill), s.Gap(style.ColumnGap)), style) },
		Tab: func(button ui.Element, tab controls.TabOption, selected func() bool) {
			k.paintEmojiTab(button, tab.Label, selected)
		},
	})
}

func (k Kit) paintEmojiTab(button ui.Element, label string, selected func() bool) {
	normal, active := k.style("emojiTab"), k.style("emojiTabActive")
	current := func() theme.WidgetStyle {
		if selected() {
			return active
		}
		return normal
	}
	button.Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center),
		s.Dynamic(func() s.Attr { style := current(); return s.Of(s.Height(style.Height), widgetPaint(style)) }))
	k.animatePaint(button, normal)
	button.Children(func() {
		ui.Text(func() string {
			if current().Uppercase {
				return strings.ToUpper(label)
			}
			return label
		}).PassThrough(true).Style(s.Dynamic(func() s.Attr { return widgetText(current()) }))
	})
}

func (k Kit) EmojiGrid(c *ui.Context, label string, entries []string, disabled func() bool, selectEmoji func(string)) {
	choices := make([]CharacterChoice, len(entries))
	for i, value := range entries {
		choices[i].Value = value
	}
	ui.Dynamic(func() {
		k.CharacterGrid(c, label, choices, c.Size().Get().Width-16, disabled, selectEmoji)
	})
}

// CharacterContent applies the padding and vertical spacing shared by picker groups.
func (k Kit) CharacterContent(_ *ui.Context, width float32, draw func(float32)) {
	style := k.style("emojiContent")
	ui.Column().Style(s.Width(s.Fill), s.Padding(style.Padding[0], style.Padding[1:]...), s.Gap(style.RowGap)).Children(func() {
		draw(max(1, width-style.Padding[1]-style.Padding[3]))
	})
}

// CharacterGrid fits tiles to the supplied content width and describes each glyph.
func (k Kit) CharacterGrid(c *ui.Context, label string, entries []CharacterChoice, width float32, disabled func() bool, onSelect func(string)) {
	title, group, grid := k.style("emojiGroupTitle"), k.style("emojiGroup"), k.style("emojiGrid")
	gap := grid.ColumnGap
	columns := characterChoiceColumns(width, gap, entries)
	ui.Column().Style(s.Width(s.Fill), s.Gap(group.RowGap)).Children(func() {
		paint(text(c, label, title).Style(s.Width(s.Fill)), title)
		tileRows(c, len(entries), columns, width, gap, func(index int, cellWidth float32) {
			k.characterTile(c, entries[index], cellWidth, disabled, onSelect)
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

func (k Kit) characterTile(c *ui.Context, entry CharacterChoice, width float32, disabled func() bool, onSelect func(string)) {
	tile := k.style("emojiTile")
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
	style := k.buttonInteraction(button, "emojiTile", tile)
	k.paintTranslated(button, style).Children(func() {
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
					text(c, preview.Code, style).Style(textStyle).PassThrough(true)
					text(c, entry.Name, style).Style(textStyle).PassThrough(true)
				})
				return
			}
			if preview.Font != "" {
				style.Font = preview.Font
				style.Weight = 400
			}
		}
		text(c, entry.Value, style).Style(s.Wrap(false)).PassThrough(true)
	})
	if onSelect != nil {
		button.OnClick(func() { onSelect(entry.Value) })
	}
}

// TileGrid keeps empty slots at the end of the last row and sizes every row
// from the viewport instead of measuring track widths from its contents.
func (k Kit) TileGrid(c *ui.Context, count, columns int, gap float32, draw func(int, float32)) {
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

func (k Kit) TileButton(c *ui.Context, label string, width, height float32, disabled bool) ui.Element {
	style := k.style("headerButton")
	style.Padding, style.Shadows = [4]float32{}, nil
	style.Fill, style.Border = [4]uint8{}, [4]uint8{}
	style.BorderWidth, style.BorderWidths, style.Outline = 0, nil, nil
	tile := ui.ButtonBase().Label(label).FocusRing(true).Disabled(disabled).
		Style(s.Width(width), s.Height(height), s.Cursor(actionCursor(disabled)))
	return paint(tile, k.interactive(c, tile, style, false))
}

func (k Kit) EmojiAddTile(c *ui.Context, label string, width float32, disabled func() bool) ui.Element {
	var button ui.Element
	k.emojiFavoriteFrame(c, width, func(_ ui.Element, cell float32) {
		style := k.style("emojiAddTile")
		hover := k.style("emojiAddTileHover")
		button = ui.ButtonBase().Label(label).Tooltip(label).
			Disabled(func() bool { return disabled != nil && disabled() }).
			Style(s.Width(cell), s.Height(cell), s.Align(s.Center), s.Justify(s.Center),
				widgetStatePaint(s.Hover, hover), widgetStatePaint(s.FocusVisible, hover), widgetStatePaint(s.Disabled, style, s.Cursor(s.CursorDefault)),
				s.Cursor(s.CursorPointer))
		paint(button, k.animatePaint(button, style)).Children(func() {
			ui.Column().Style(s.Gap(style.RowGap), s.Align(s.Center)).Children(func() {
				ui.Icon(icon("Plus")).Style(s.Width(18), s.Height(18), s.TextColor(styleColor(style.Text))).PassThrough(true)
				text(c, label, style).Style(s.TextAlign(s.Center), s.Wrap(true)).PassThrough(true)
			})
		})
	})
	return button
}

type EmojiFavoriteOptions struct {
	Name, RemoveLabel string
	Width             float32
	Disabled          func() bool
	Preview           func()
	OnChoose          func()
	OnRemove          func()
}

func (k Kit) EmojiFavoriteTile(c *ui.Context, options EmojiFavoriteOptions) {
	k.emojiFavoriteFrame(c, options.Width, func(tile ui.Element, cell float32) {
		disabled := func() bool { return options.Disabled != nil && options.Disabled() }
		removeVisible, hovered := ui.NewSignal(false), ui.NewSignal(false)
		tile.OnHover(hovered.Set)
		style := k.style("emojiFavoriteTile")
		image := ui.ButtonBase().Label(options.Name).Tooltip(options.Name).Disabled(disabled).
			Style(s.Width(cell), s.Height(cell), s.Align(s.Center), s.Justify(s.Center),
				s.Cursor(s.CursorPointer), s.Disabled(s.Cursor(s.CursorDefault)))
		paint(image, style).Children(options.Preview)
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
			remove := k.style("emojiFavoriteRemove")
			button := ui.ButtonBase().Label(options.RemoveLabel).Tooltip(options.RemoveLabel).Disabled(disabled).
				Style(s.Position(s.Absolute), s.Right(-6), s.Top(-6), s.Width(20), s.Height(20),
					s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.Disabled(s.Cursor(s.CursorDefault)))
			paint(button, k.interactive(c, button, remove, false)).Children(func() {
				ui.Icon(closeIcon).Style(s.Width(12), s.Height(12), s.TextColor(s.Hex("#ffffff"))).PassThrough(true)
			})
			button.OnClick(func() {
				removeVisible.Set(false)
				options.OnRemove()
			})
		})
	})
}
