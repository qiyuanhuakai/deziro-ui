// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package main

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestReadingList(t *testing.T) {
	view, err := readingList()
	if err != nil {
		t.Fatal(err)
	}
	screen := ui.NewTester(view, 510, 520)
	click := func(label string) {
		t.Helper()
		if err := screen.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	check := func(label string) {
		t.Helper()
		if !slices.Contains(screen.Texts(), label) {
			t.Fatalf("missing %q in %q", label, screen.Texts())
		}
	}
	if err := screen.Focus("Dark mode"); err != nil {
		t.Fatal(err)
	}
	screen.Key(0, ui.KeyTab)
	screen.Type("Night sky")
	click("Dark mode")
	click("Add book")
	check("3. Night sky")
	click("List actions")
	click("Reverse order")
	check("1. Night sky")
	click("List actions")
	click("Clear list")
	if !screen.Focused("Cancel") {
		t.Fatal("expected focus on Cancel")
	}
	screen.Key(0, ui.KeyEscape)
	check("1. Night sky")
	click("List actions")
	click("Clear list")
	click("Clear books")
	check("No books yet")
}
