// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package controls

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func TestStyledContextMenuKeepsSubmenuWhilePointerAimsAtIt(t *testing.T) {
	open := ui.NewSignal(false)
	appearanceReads, actionReads := 0, 0
	view := ui.NewTester(func() {
		c := ui.Current()
		target := ui.ButtonBase().Label("Entry").Style(style.Width(85), style.Height(25)).AutoFocus()
		AttachStyledContextMenu(c, target, open, ContextMenuOptions{
			Appearance: func() theme.ContextMenuAppearance {
				appearanceReads++
				item := theme.WidgetStyle{Height: 30, Size: 13, Opacity: 1}
				paint := func(width float32) theme.MenuLevelAppearance {
					return theme.MenuLevelAppearance{
						Panel: theme.WidgetStyle{Width: width, Fill: [4]uint8{235, 235, 235, 255}, Opacity: 1},
						Item:  item, ActiveItem: item,
					}
				}
				return theme.ContextMenuAppearance{Root: paint(180), Submenu: paint(168)}
			},
		}, func() []ContextAction {
			actionReads++
			return []ContextAction{
				{Label: "Open"},
				{Label: "Move to", Children: []ContextAction{{Label: "Desktop"}, {Label: "Documents"}, {Label: "Downloads"}}},
				{Label: "Copy"},
				{Label: "Rename"},
			}
		})
	}, 600, 400)
	if appearanceReads != 0 || actionReads != 0 {
		t.Fatal("a closed menu read its appearance or actions")
	}
	if err := view.RightClick("Entry"); err != nil {
		t.Fatal(err)
	}
	if appearanceReads != 1 || actionReads != 1 {
		t.Fatalf("opening the root made %d appearance reads and %d action reads", appearanceReads, actionReads)
	}
	branch, branchVisible := view.Find("Move to")
	copyRow, copyVisible := view.Find("Copy")
	if !branchVisible || !copyVisible {
		t.Fatal("the root menu has missing actions")
	}
	view.MoveTo(branch.Center())
	if !view.HasText("Desktop") {
		t.Fatal("the submenu did not open on hover")
	}
	view.MoveTo(ui.Point{X: branch.X + branch.W - 10, Y: copyRow.Center().Y})
	view.Advance(100 * time.Millisecond)
	if !view.HasText("Desktop") {
		t.Fatal("crossing a root item toward the submenu dismissed it before the hover delay")
	}
	view.Advance(time.Second)
	if view.HasText("Desktop") || !open.Peek() {
		t.Fatal("resting on the root item did not dismiss just the submenu")
	}
	view.Key(0, ui.KeyEscape)
	if open.Peek() || !view.Focused("Entry") {
		t.Fatal("closing the root did not restore focus to the entry")
	}
}
