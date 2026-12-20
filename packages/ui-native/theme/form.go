// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package theme

// StatusAppearance separates decorative indicators from the readable color pairs.
type StatusAppearance struct {
	PositiveText, PositiveBackground, PositiveIndicator string
	NeutralText, NeutralBackground                      string
}

// FormAppearance supplies a responsive group, navigation rail and labeled rows.
// The host owns the section list, breakpoints, values and translated messages.
type FormAppearance struct {
	Status                                                                                  StatusAppearance
	ListHeading, ListHeadingLabel, InlineAction, InlineCancel                               WidgetStyle
	InformationCard, InformationTitle, InformationDetail, InformationBody                   WidgetStyle
	TextArea, TextAreaFocus, Indent, IndentedArea, IndentedAreaFocus                        WidgetStyle
	SwitchGroup, SwitchItem, SwitchLabel                                                    WidgetStyle
	PairLabel, PairValue, ProgressText, ProgressTrack, ProgressFill, ProgressNote, Commands WidgetStyle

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
