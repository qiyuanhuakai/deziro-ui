// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import "testing"

func TestSearchSelectMatchesAccentsWithoutChangingTheStoredPath(t *testing.T) {
	choices := []SelectOption{
		{Value: "/apps/other/editor", Label: "Other editor"},
		{Value: "/apps/Café/Éditeur", Label: "Café Éditeur"},
	}
	if got := filterSearchChoices(choices, "Cafe editeur"); len(got) != 1 || got[0] != choices[1] {
		t.Fatalf("accented application search = %#v", got)
	}
}
