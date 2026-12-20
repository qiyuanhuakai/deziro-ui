// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type ToolField struct {
	Label, Value string
	Path         bool
}

type ToolGuide struct {
	Label, Path, Fallback string
	Disabled              bool
	Open                  func()
}

type ToolStatus struct {
	Label, Value, Action string
	Available, Disabled  bool
	Run                  func()
}

type ToolSettingsOptions struct {
	Title, Description, HelpLabel                  string
	Fields, Conflict                               []ToolField
	Status                                         ToolStatus
	Notice                                         string
	GuidesTitle, GuidesDescription, GuideOpenLabel string
	Guides                                         []ToolGuide
}

// ToolSettings renders tool discovery, status and actions for packaged guides.
func (k *Form) ToolSettings(c *ui.Context, options ToolSettingsOptions) {
	k.toolSettingsHeading(c, options.Title, options.Description, options.HelpLabel)
	for _, field := range options.Fields {
		k.toolSettingValue(c, field)
	}
	status := options.Status
	k.toolSettingsRow(c).Key("cli-status").Style(s.ColumnSpan(-1)).Children(func() {
		k.DetailLabel(c, status.Label)
		k.StatusActions(status.Value, status.Available, func() {
			if status.Action != "" {
				k.CompactAction(c, status.Action, status.Disabled).OnClick(status.Run)
			}
		})
	})
	for _, field := range options.Conflict {
		k.toolSettingValue(c, field)
	}
	if options.Notice != "" {
		k.Row(c, FormRowOptions{Detail: true, Last: true}).Key("cli-notice").Style(s.ColumnSpan(-1)).Children(func() {
			k.toolSettingText(c, options.Notice).Role(ui.RoleStatus)
		})
	}
	k.toolSettingsHeading(c, options.GuidesTitle, options.GuidesDescription, options.HelpLabel)
	for _, guide := range options.Guides {
		k.toolSettingsRow(c).Key(guide.Fallback).Style(s.ColumnSpan(-1)).Children(func() {
			ui.Column().Style(s.MinWidth(0), s.Grow(1)).Children(func() {
				k.Label(c, guide.Label).Style(s.Wrap(true))
				if guide.Path == "" {
					k.toolSettingText(c, guide.Fallback)
				} else {
					k.toolSettingText(c, guide.Path).Tooltip(guide.Path).Selectable()
				}
			})
			label := options.GuideOpenLabel + ": " + guide.Label
			k.FolderAction(c, label, options.GuideOpenLabel, guide.Path == "" || guide.Disabled).OnClick(guide.Open)
		})
	}
}

func (k *Form) toolSettingsHeading(c *ui.Context, title, description, helpLabel string) {
	k.Row(c, FormRowOptions{}).Key(title).Style(s.MinHeight(34), s.ColumnSpan(-1)).Children(func() {
		k.FieldLabel(c, title, helpLabel+": "+title, description).Style(s.Grow(1))
	})
}

func (k *Form) toolSettingValue(c *ui.Context, field ToolField) {
	row := k.toolSettingsRow(c).Key(field.Label)
	if field.Path {
		row.Style(s.ColumnSpan(-1))
	}
	row.Children(func() {
		k.DetailLabel(c, field.Label)
		if field.Path {
			ui.Column().Style(s.Width(180), s.MaxWidth(s.Percent(100)), s.Grow(1.17), s.NoShrink(true)).Children(func() {
				k.toolSettingText(c, field.Value).Style(s.Width(s.Fill)).Tooltip(field.Value).Selectable()
			})
			return
		}
		k.toolSettingText(c, field.Value)
	})
}

func (k *Form) toolSettingsRow(c *ui.Context) ui.Element {
	return k.Row(c, FormRowOptions{Detail: true}).Style(s.MinHeight(34))
}

func (k *Form) toolSettingText(_ *ui.Context, value string) ui.Element {
	return ui.Text(value).Style(s.FontSize(12), s.LineHeight(1.35), s.TextColor(s.Palette.TextMuted), s.Wrap(true))
}
