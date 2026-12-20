// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package fieldappearance

import (
	_ "embed"
	"encoding/json"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

//go:embed appearance.json
var compiled []byte

var catalog = decode()

type Fields struct {
	TextField, TextFieldFocus     theme.WidgetStyle
	NumberField, NumberFieldFocus theme.WidgetStyle
	TransitionMs                  int
}

func decode() map[string]map[string]Fields {
	var result map[string]map[string]Fields
	if err := json.Unmarshal(compiled, &result); err != nil {
		panic(err)
	}
	return result
}

// Catalog returns the shared, read-only field appearance catalog.
func Catalog() map[string]map[string]Fields { return catalog }
