// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/glyphs"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func formTextWidth(label string, style theme.WidgetStyle) float32 {
	if style.Uppercase {
		label = strings.ToUpper(label)
	}
	return ui.ShapeText(label, widgetpaint.Text(style), 0).Width
}

type ChoiceLibraryOptions struct {
	Label, DefaultLabel, CustomLabel  string
	Active                            func() string
	Defaults                          []controls.RadioOption
	Custom                            func() []controls.RadioOption
	AddLabel, ShareLabel, RemoveLabel string
	LimitMessage                      func() string
	Disabled, AddDisabled             func() bool
	OnChange                          func(string)
	OnAdd, OnShare, OnRemove          func()
}

// ChoiceLibrary groups default and user-defined options. Storage and actions belong to the host.
func (k *Form) ChoiceLibrary(c *ui.Context, width func() float32, options ChoiceLibraryOptions) {
	disabled := func() bool { return options.Disabled != nil && options.Disabled() }
	ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Label(options.Label).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Gap(8)).Children(func() {
			labelWidth := formTextWidth(options.Label, k.look.Label)
			k.Label(c, options.Label).Style(s.Basis(labelWidth), s.Grow(1), s.NoShrink(true),
				s.MaxWidth(s.Percent(100)), s.MinWidth(0), s.Wrap(true))
			k.appearanceAction(c, options.AddLabel, func() bool {
				return disabled() || options.AddDisabled != nil && options.AddDisabled()
			}, false).OnClick(options.OnAdd)
		})
		if len(options.Defaults) > 0 {
			k.choiceGrid(width, options.DefaultLabel, options.Active, options.Defaults, disabled, options.OnChange)
		}
		if options.Custom != nil {
			ui.Dynamic(func() {
				if imported := options.Custom(); len(imported) > 0 {
					k.choiceGrid(width, options.CustomLabel, options.Active, imported, disabled, options.OnChange)
				}
			})
			selectedImport := func() controls.RadioOption {
				if options.Active != nil {
					active := options.Active()
					imported := options.Custom()
					if index := slices.IndexFunc(imported, func(option controls.RadioOption) bool { return option.Value == active }); index >= 0 {
						return imported[index]
					}
				}
				return controls.RadioOption{}
			}
			ui.Show(func() bool { return selectedImport().Value != "" }, func() {
				ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Gap(8)).
					Label(func() string { return selectedImport().Label }).Children(func() {
					k.appearanceAction(c, options.ShareLabel, disabled, false).OnClick(options.OnShare)
					k.RemoveButton(c, options.RemoveLabel, false, false).Disabled(disabled).
						Style(s.Height(36), s.Disabled(s.Cursor(s.CursorDefault))).OnClick(options.OnRemove)
				})
			})
		}
		if options.LimitMessage != nil {
			ui.Show(func() bool { return options.LimitMessage() != "" }, func() {
				ui.Text(options.LimitMessage).Style(s.Wrap(true))
			})
		}
	})
}

func (k *Form) choiceGrid(width func() float32, label string, active func() string, options []controls.RadioOption, disabled func() bool, onChange func(string)) {
	const gap, minWidth = 8, 110
	available := width
	if available == nil {
		available = func() float32 { return minWidth }
	}

	ui.Box().Style(s.Width(s.Fill), s.Columns(func() s.TrackList {
		columns := min(len(options), max(1, int(available()+gap)/(minWidth+gap)))
		return s.Repeat(columns, s.Fr(1))
	}), s.Gap(gap)).Role(ui.RoleGroup).Label(label).Children(func() {
		for _, option := range options {
			k.ChoiceCard(active, option, disabled, onChange)
		}
	})
}

type FileChoiceOptions struct {
	Label, ChooseLabel, ClearLabel string
	Filename                       func() string
	Disabled                       func() bool
	OnChoose, OnClear              func()
}

func (k *Form) FileChoice(c *ui.Context, options FileChoiceOptions, opacity func()) {
	disabled := func() bool { return options.Disabled != nil && options.Disabled() }
	hasFile := func() bool { return options.Filename != nil && options.Filename() != "" }
	ui.Column().Style(s.Width(s.Fill), s.Gap(6), s.Padding(6, 0, 0)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Wrap(true), s.Align(s.Center)).Children(func() {
			k.Label(c, options.Label).Style(s.Grow(1), s.MinWidth(0), s.Wrap(true))
			k.appearanceAction(c, options.ChooseLabel, disabled, true).OnClick(options.OnChoose)
			ui.Show(hasFile, func() {
				k.RemoveButton(c, options.ClearLabel, true, false).Disabled(disabled).
					Style(s.Disabled(s.Cursor(s.CursorDefault))).OnClick(options.OnClear)
			})
		})
		ui.Show(hasFile, func() {
			ui.Text(options.Filename).Style(s.Margin(4, 0, 0), s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Wrap(true))
			if opacity != nil {
				ui.Column().Style(s.Width(s.Fill), s.Margin(12, 0, 0)).Children(opacity)
			}
		})
	})
}

func (k *Form) appearanceAction(c *ui.Context, label string, disabled func() bool, compact bool) ui.Element {
	if compact {
		return k.settingsAction(c, label, disabled, 28, &[4]float32{4, 8, 4, 8}, nil)
	}
	return k.settingsAction(c, label, disabled, 36, nil, nil)
}

// CompactAction draws a compact action with the current settings style.
func (k *Form) CompactAction(c *ui.Context, label string, disabled bool) ui.Element {
	return k.settingsAction(c, label, func() bool { return disabled }, 28, &[4]float32{5, 10, 5, 10}, nil)
}

var settingsFolderIcon = glyphs.Load("FolderOpen")

func (k *Form) FolderAction(c *ui.Context, label, tooltip string, disabled bool) ui.Element {
	return k.settingsAction(c, "", func() bool { return disabled }, 28, &[4]float32{5, 10, 5, 10}, settingsFolderIcon).
		Label(label).Tooltip(tooltip)
}

func (k *Form) settingsAction(c *ui.Context, label string, disabled func() bool, height float32, padding *[4]float32, glyph *ui.SVG) ui.Element {
	button := ui.ButtonBase().Label(label).Disabled(disabled).FocusRing(true).
		Style(s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer))
	skin := func(style theme.WidgetStyle) theme.WidgetStyle {
		if height > 0 {
			style.Height = height
		}
		if padding != nil {
			style.Padding = *padding
		}
		return style
	}
	// MyGo respects an explicit disabled opacity and skips its automatic dimming.
	normal, hover, muted := skin(k.look.Command), skin(k.look.CommandHover), skin(k.look.CommandDisabled)
	// A command with no fixed host height must fit the platform's font metrics.
	if height > 0 {
		button.Style(s.Height(height))
	} else {
		button.Style(s.MinHeight(normal.Height))
	}
	button.Style(s.Gap(normal.ColumnGap), widgetpaint.State(s.Hover, hover),
		widgetpaint.State(s.Disabled, muted, s.Cursor(s.CursorDefault)))
	widgetpaint.Paint(button, widgetpaint.Animate(button, normal, k.look.TransitionMs)).Children(func() {
		if glyph != nil {
			ui.Icon(glyph).Style(s.Width(14), s.Height(14), s.TextColor(widgetpaint.Color(normal.Text)), s.NoShrink(true)).PassThrough(true)
		}
		if label != "" {
			formText(c, label, normal).Style(s.SingleLine(true)).PassThrough(true)
		}
	})
	return button
}
