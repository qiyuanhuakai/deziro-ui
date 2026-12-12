// SPDX-License-Identifier: MIT

package theme

// FormAppearance supplies a responsive group, navigation rail and labeled rows.
// The host owns the section list, breakpoints, values and translated messages.
type FormAppearance struct {
	Switch, SwitchDisabled, Track, TrackOn, Thumb, ThumbOn WidgetStyle
	Left, LeftOn, Right, RightOn                           WidgetStyle
	Frame, ExpandedFrame, Heading, ExpandedHeading         WidgetStyle
	Chevron, Body, Label, Row, Description                 WidgetStyle
	Rail, RailItem, SelectedRailItem                       WidgetStyle
	HelpButton, HelpHover, HelpText                        WidgetStyle
	TransitionMs                                           int
}
