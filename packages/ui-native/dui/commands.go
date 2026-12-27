// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package dui

import (
	"strings"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"golang.org/x/text/unicode/norm"
)

// Command.Shortcut is a display hint. Applications own registration.
// Disabled commands and those with no Run action cannot be activated.
type Command struct {
	ID, Label, Keywords, Shortcut string
	Disabled                      bool
	Run                           func()
}

func commandText(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return unicode.ToLower(r)
	}, norm.NFD.String(value))
}

// CommandPalette mounts a fresh search for each opening. Match all terms
// against label and keywords. The caller supplies localized strings and
// unique IDs, and owns the source actions and open state.
func (k Kit) CommandPalette(open *ui.Signal[bool], title, placeholder, empty string, commands []Command) {
	c := ui.Current()
	kit := k.Controls()
	k.Dialog(open, title, func() {
		query := ui.NewSignal("")
		parts := ui.ComboboxBase(query)
		_, padding := kit.Dimensions()
		input := parts.Input.Placeholder(placeholder)
		input.Element.Label(placeholder).FocusRing(true).Style(s.Width(s.Fill), s.Padding(8, padding),
			s.Radius(func() float32 { return kit.Theme(c).Radius }), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface),
			s.Focused(s.BorderColor(s.Palette.Focus))).AutoFocus()
		byID := make(map[string]Command, len(commands))
		names := make(map[string]string, len(commands))
		ids := make([]string, 0, len(commands))
		for _, cmd := range commands {
			if _, ok := byID[cmd.ID]; ok {
				continue
			}
			byID[cmd.ID] = cmd
			names[cmd.ID] = commandText(cmd.Label + " " + cmd.Keywords)
			ids = append(ids, cmd.ID)
		}
		disabled := func(id string) bool { return byID[id].Disabled || byID[id].Run == nil }
		results := ui.NewMemoFunc(func() []string {
			words := strings.Fields(commandText(query.Get()))
			if len(words) == 0 {
				return ids
			}
			var matches []string
		next:
			for _, id := range ids {
				for _, word := range words {
					if !strings.Contains(names[id], word) {
						continue next
					}
				}
				matches = append(matches, id)
			}
			return matches
		}, nil)
		invoke := func(id string) {
			if !open.Peek() || disabled(id) {
				return
			}
			open.Set(false)
			byID[id].Run()
		}
		input.OnSubmit(func() {
			for _, id := range results.Peek() {
				if !disabled(id) {
					invoke(id)
					return
				}
			}
		})
		h, _ := kit.Dimensions()
		size := c.Size()
		parts.Inline(func(panel ui.Element) {
			panel.Style(s.Width(s.Fill), s.MaxHeight(func() float32 { return max(h, min(300, size.Get().Height-140)) }))
			parts.Items(results, func(id string, row ui.Element) {
				cmd := byID[id]
				row.Label(cmd.Label).OnClick(func() { invoke(id) }).
					Style(s.Height(h+4), s.Align(s.Center), s.PaddingX(padding), s.Gap(10), s.Radius(func() float32 { return kit.Theme(c).Radius }), s.Cursor(s.CursorPointer),
						s.Checked(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)),
						s.Disabled(s.TextColor(s.Palette.TextMuted), s.Cursor(s.CursorDefault))).Children(func() {
					ui.Text(cmd.Label).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true)).PassThrough(true)
					if cmd.Shortcut != "" {
						ui.Text(cmd.Shortcut).Style(s.NoShrink(true)).PassThrough(true)
					}
				})
			}).RowHeight(h + 4).ItemLabel(func(id string) string { return byID[id].Label }).ItemDisabled(disabled)
			parts.Empty(func() {
				ui.Show(func() bool { return len(results.Get()) == 0 }, func() {
					ui.Text(empty).Role(ui.RoleStatus).Style(s.Padding(padding), s.Wrap(true), s.TextColor(s.Palette.TextMuted))
				})
			})
		})
	})
}
