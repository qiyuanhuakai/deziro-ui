// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package themecontract_test

import (
	"bytes"
	"encoding/json"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/desktop"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/paint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themecontract"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themes"
	"testing"
)

func TestSharedCases(t *testing.T) {
	raw, err := themes.Read("macos")
	if err != nil {
		t.Fatal(err)
	}
	p, err := controls.ReadCompiledTheme(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		Valid  bool
		Native json.RawMessage
	}
	if err = json.Unmarshal(themecontract.Cases(), &rows); err != nil || len(rows) < 40 {
		t.Fatal("missing shared examples", err)
	}
	for i, row := range rows {
		if _, err = desktop.CompileSkin(p, row.Native, nil); (err == nil) != row.Valid {
			t.Errorf("case %d expected valid=%t, got %v", i, row.Valid, err)
		}
	}
	for k, v := range map[string]int{"layers": paint.MaxLayers, "commands": paint.MaxSegments, "keyframes": paint.MaxKeyframes, "expressionNodes": paint.MaxNodes, "stops": paint.MaxStops} {
		if themecontract.Limit(k) != v {
			t.Errorf("%s does not match painter", k)
		}
	}
}
