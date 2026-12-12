// SPDX-License-Identifier: MIT

package native

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/feedbackappearance"
)

// Feedback returns independent styles for notifications and progress indicators.
func Feedback(id, mode string) theme.FeedbackAppearance {
	catalog := feedbackappearance.Catalog()
	id, mode = builtinMode(catalog, id, mode)
	a := catalog[id][mode]
	return theme.FeedbackAppearance{TransitionMs: a.TransitionMs,
		Progress:        cloneWidgetStyle(a.Progress),
		ProgressMessage: cloneWidgetStyle(a.ProgressMessage),
		ProgressLabel:   cloneWidgetStyle(a.ProgressLabel),
		ProgressTrack:   cloneWidgetStyle(a.ProgressTrack),
		ProgressFill:    cloneWidgetStyle(a.ProgressFill),
		ProgressError:   cloneWidgetStyle(a.ProgressError),
		ProgressClose:   cloneWidgetStyle(a.ProgressClose),
		ProgressDone:    cloneWidgetStyle(a.ProgressDone),
		ProgressStatus:  cloneWidgetStyle(a.ProgressStatus),
		Toast:           cloneWidgetStyle(a.Toast),
	}
}
