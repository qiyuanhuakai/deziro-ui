// SPDX-License-Identifier: MIT

package scrolldialogappearance

import (
	_ "embed"
	"encoding/json"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

//go:embed appearance.json
var compiled []byte

var catalog = decode()

func decode() map[string]map[string]theme.ScrollDialogAppearance {
	var result map[string]map[string]theme.ScrollDialogAppearance
	if err := json.Unmarshal(compiled, &result); err != nil {
		panic(err)
	}
	return result
}

// Catalog is shared and read-only. Public callers receive owned widget data.
func Catalog() map[string]map[string]theme.ScrollDialogAppearance { return catalog }
