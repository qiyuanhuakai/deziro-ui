// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package native

import (
	"reflect"
	"testing"
)

func TestNumberFieldReturnsOwnedPaint(t *testing.T) {
	original := NumberField("liquid-glass", "light")
	modified := NumberField("liquid-glass", "light")
	modified.Normal.FillRange.Clear[3] ^= 255
	modified.Normal.FillRange.Stops[0].RGBA[0] ^= 255
	modified.Focused.Shadows[0].Color[0] ^= 255

	if reflect.DeepEqual(modified, original) {
		t.Fatal("returned appearance shares mutable paint with an earlier result")
	}
	if !reflect.DeepEqual(NumberField("liquid-glass", "light"), original) {
		t.Fatal("changing returned paint modified the built-in appearance")
	}
}
