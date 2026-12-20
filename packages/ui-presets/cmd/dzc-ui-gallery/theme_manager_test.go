package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/recipes"
)

func TestNativeThemeManagerOffersEveryPreset(t *testing.T) {
	for _, id := range []string{"cove", "folio"} {
		for _, mode := range []string{"light", "dark"} {
			t.Run(id+"/"+mode, func(t *testing.T) {
				g := &gallery{fixture: "theme-manager", state: "narrow", theme: id, mode: mode}
				view := ui.NewTester(g.view, 560, 640)
				view.SetDark(mode == "dark")
				if len(g.themeChoices) != 8 || len(g.themeChoices) != len(recipes.IDs()) || g.themeSelection.Peek() != id {
					t.Fatalf("incorrect initial theme manager: %v", g.themeChoices)
				}
				for _, option := range g.themeChoices {
					rect, found := view.Find(option.Label)
					if !found || rect.W <= 0 || rect.H <= 0 || rect.Y < 0 || rect.Y+rect.H > 640 {
						t.Fatalf("invisible preset %s: %v", option.Value, rect)
					}
					if err := view.Click(option.Label); err != nil {
						t.Fatal(err)
					}
					if g.themeSelection.Peek() != option.Value {
						t.Fatalf("clicking %s selected %s", option.Label, g.themeSelection.Peek())
					}
				}
			})
		}
	}
}
