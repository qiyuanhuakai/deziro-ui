// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package native

import (
	"reflect"
	"testing"
)

func TestFormOwnsPaintAndUsesDocumentedFallback(t *testing.T) {
	if !reflect.DeepEqual(Form("missing", "other"), Form("mica", "light")) {
		t.Fatal("unknown preset fallback changed")
	}
	original := Form("liquid-glass", "light")
	changed := Form("liquid-glass", "light")
	changed.Frame.FillRange.Clear[0] ^= 255
	changed.Body.Enter.DurationMs++
	changed.ThumbOn.Shadows[0].Color[0] ^= 255
	changed.Row.BorderWidths[1]++
	changed.FooterButtonHover.Text[0] ^= 255
	changed.FooterLinkHover.Text[0] ^= 255
	if reflect.DeepEqual(changed, original) || !reflect.DeepEqual(original, Form("liquid-glass", "light")) {
		t.Fatal("form appearance mutated a shared preset")
	}
}
