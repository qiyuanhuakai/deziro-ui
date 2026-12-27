// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package main

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"os"
	"testing"
	"time"
)

func TestHarborParts(t *testing.T) {
	f, err := os.Open("../../theme.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	build, err := mixer(f)
	if err != nil {
		t.Fatal(err)
	}
	v := ui.NewTester(build, 420, 258)
	defer v.Close()
	box, ok := v.Find("Volume")
	if !ok || box.W != 60 || box.H != 60 {
		t.Fatalf("size not inherited %v", box)
	}
	if err := v.Focus("Volume"); err != nil {
		t.Fatal(err)
	}
	v.Key(0, ui.KeyUp)
	sample := func() string {
		img := v.Image()
		x, y := int(box.X+box.W/2), int(box.Y+box.H/2)
		red, green, blue, _ := img.At(x, y).RGBA()
		return fmt.Sprintf("#%02x%02x%02x", red>>8, green>>8, blue>>8)
	}
	if c := sample(); c != "#ffffff" {
		t.Fatalf("light %s", c)
	}
	if err := v.Click("Dark mode"); err != nil {
		t.Fatal(err)
	}
	v.Advance(time.Second)
	if a, _ := v.AccessNamed("Volume"); a.Now != 66 {
		t.Fatalf("lost volume %v", a.Now)
	}
	if c := sample(); c != "#19333c" {
		t.Fatalf("dark %s", c)
	}
	if err := v.Hover("Volume"); err != nil {
		t.Fatal(err)
	}
	v.Advance(time.Second)
	if c := sample(); c != "#29545b" {
		t.Fatalf("hover %s", c)
	}
}
