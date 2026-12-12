// SPDX-License-Identifier: MIT

package theme

// FeedbackAppearance describes notifications and progress indicators.
type FeedbackAppearance struct {
	Progress        WidgetStyle
	ProgressMessage WidgetStyle
	ProgressLabel   WidgetStyle
	ProgressTrack   WidgetStyle
	ProgressFill    WidgetStyle
	ProgressError   WidgetStyle
	ProgressClose   WidgetStyle
	ProgressDone    WidgetStyle
	ProgressStatus  WidgetStyle
	Toast           WidgetStyle
	TransitionMs    int
}
