// SPDX-License-Identifier: MIT

package theme

// FormAppearance supplies a responsive group, navigation rail and labeled rows.
// The host owns the section list, breakpoints, values and translated messages.
type FormAppearance struct {
	ShortcutEditor, ShortcutHeader, ShortcutRemove, ShortcutRow WidgetStyle
	ShortcutGroup, Keycap, RecordingKeycap, ShortcutError       WidgetStyle

	Readout, ReadoutHeading, ReadoutLabel, Value, ValueHover WidgetStyle
	ActionRow, Action, ActionHover, Remove, RemoveIcon       WidgetStyle
	FooterButton, Caption, FooterLink                        WidgetStyle
	FooterButtonHover, FooterLinkHover                       *WidgetStyle
	Disclosure, DisclosureIcon                               WidgetStyle
	Command, CommandHover, CommandDisabled                   WidgetStyle
	// Optional state paint for existing host-supplied catalogs.
	FooterButtonPressed, FooterLinkPressed *WidgetStyle

	Cards, Card, CardHover, SelectedCard                   WidgetStyle
	Segments, Segment, SegmentHover, SelectedSegment       WidgetStyle
	Switch, SwitchDisabled, Track, TrackOn, Thumb, ThumbOn WidgetStyle
	Left, LeftOn, Right, RightOn                           WidgetStyle
	Frame, ExpandedFrame, Heading, ExpandedHeading         WidgetStyle
	Chevron, Body, Label, Row, Description                 WidgetStyle
	Rail, RailItem, SelectedRailItem                       WidgetStyle
	HelpButton, HelpHover, HelpText                        WidgetStyle
	TransitionMs                                           int
}
