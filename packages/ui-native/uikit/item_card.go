package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

// ItemCardOptions adapts display content to the desktop card catalog.
type ItemCardOptions struct {
	Heading, Detail                         string
	Summary, Placeholder, Match             string
	Selected, Compact, Muted, First, Marked bool
	Actions                                 []HeaderAction
	Badges                                  []ItemCardBadge
	TextFont                                string
	TextSize                                float32
	TextRows                                int
	BadgeSize                               float32
	Rich                                    *ItemCardRichText
	MetaTrailing                            func()
	Details                                 func()
	Media                                   func(width float32)
	Width                                   float32
	Leading                                 func()
	Activate                                func()
	Reorder                                 *ItemCardReorder
	FlushHorizontal, ReadOnly               bool
}

type ItemCardReorder = patterns.ItemCardReorder
type ItemCardBadge = patterns.ItemCardBadge

func (k Kit) contentCard(c *ui.Context, o ItemCardOptions) patterns.ContentCardOptions {
	return patterns.ContentCardOptions{
		Heading:         o.Heading,
		Detail:          o.Detail,
		Summary:         o.Summary,
		Placeholder:     o.Placeholder,
		Match:           o.Match,
		Selected:        o.Selected,
		Compact:         o.Compact,
		Muted:           o.Muted,
		First:           o.First,
		Marked:          o.Marked,
		Badges:          o.Badges,
		TextFont:        o.TextFont,
		TextSize:        o.TextSize,
		TextRows:        o.TextRows,
		BadgeSize:       o.BadgeSize,
		Rich:            o.Rich,
		MetaTrailing:    o.MetaTrailing,
		Details:         o.Details,
		Media:           o.Media,
		Width:           o.Width,
		Leading:         o.Leading,
		Activate:        o.Activate,
		Reorder:         o.Reorder,
		FlushHorizontal: o.FlushHorizontal,
		ReadOnly:        o.ReadOnly,
		Actions:         k.cardCommands(c, o.Actions),
	}
}

func (k Kit) ItemCard(c *ui.Context, o ItemCardOptions) ui.Element {
	return k.Cards().ItemCard(c, k.contentCard(c, o))
}
