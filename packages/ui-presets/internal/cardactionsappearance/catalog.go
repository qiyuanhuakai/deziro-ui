// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package cardactionsappearance

import (
	_ "embed"
	"encoding/json"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

//go:embed appearance.json
var compiled []byte

var catalog = decode()

type CardActions struct {
	HistoryActions, HistoryActionIcon                                         theme.WidgetStyle
	HistoryAction, HistoryActionHover, HistoryActionPressed                   theme.WidgetStyle
	HistoryActionActive, HistoryActionActiveHover, HistoryActionActivePressed theme.WidgetStyle

	HistoryActionsCompact, HistoryActionCompactIcon                                                theme.WidgetStyle
	HistoryActionCompact, HistoryActionCompactHover, HistoryActionCompactPressed                   theme.WidgetStyle
	HistoryActionCompactActive, HistoryActionCompactActiveHover, HistoryActionCompactActivePressed theme.WidgetStyle
	HistoryActionsCompactAnchor                                                                    theme.WidgetStyle
	TransitionMs                                                                                   int
}

func decode() map[string]map[string]CardActions {
	var result map[string]map[string]CardActions
	if err := json.Unmarshal(compiled, &result); err != nil {
		panic(err)
	}
	return result
}

// Catalog returns the shared, read-only card action appearance catalog.
func Catalog() map[string]map[string]CardActions { return catalog }
