// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package dui_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/dui"
)

func click(t *testing.T, v *ui.Tester, name string) {
	t.Helper()
	if err := v.Click(name); err != nil {
		t.Fatal(err)
	}
	v.Advance(time.Second)
}

func TestTableSortPreservesIdentity(t *testing.T) {
	k := testKit(t, "folio", dui.Light)
	type record struct {
		id   int
		name string
	}
	items := []record{{1, "Bond"}, {2, "Ali"}, {3, "Bob"}, {4, "Ali"}}
	before := slices.Clone(items)
	order := ui.NewSignal(ui.SortOrder{})
	selected := ui.NewSignal(0)
	name := func(r record) string { return r.name }
	id := func(r record) string { return fmt.Sprintf("Entry %d", r.id) }
	v := ui.NewTester(func() {
		k.Scope(func() {
			k.DataTable(dui.Table[record, int]{
				Rows:    dui.Rows[record, int]{Label: "Docs", Items: func() []record { return items }, Key: func(r record) int { return r.id }, Name: id, Selected: selected},
				Columns: []dui.Column[record]{{Header: ui.TableColumn{ID: "name", Title: "Owner", Sortable: true}, Text: name}, {Header: ui.TableColumn{Title: "ID"}, Text: id}},
				Order:   order,
			}).Style(s.Width(s.Fill), s.Height(s.Fill))
		}).Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 490, 300)
	defer v.Close()
	check := func(ids ...int) {
		t.Helper()
		prev := float32(-1)
		for _, n := range ids {
			r, ok := v.Find(fmt.Sprintf("Entry %d", n))
			if !ok || r.Y <= prev || r.H <= 0 {
				t.Fatalf("rows %v, record %d after %v, got %v, found %v", ids, n, prev, r, ok)
			}
			prev = r.Y
		}
		if !slices.Equal(before, items) || selected.Peek() != 3 {
			t.Errorf("lost selection or changed input: %v %d", items, selected.Peek())
		}
	}
	click(t, v, "Bob")
	check(1, 2, 3, 4)
	click(t, v, "Owner")
	if order.Peek().Column != "name" || order.Peek().Descending {
		t.Fatal(order.Peek())
	}
	check(2, 4, 3, 1)
	click(t, v, "Owner")
	check(1, 3, 2, 4)
	v.Resize(290, 300)
	check(1, 3, 2, 4)
}

func TestLargeTableVirtualCells(t *testing.T) {
	k := testKit(t, "cove", dui.Dark)
	items := make([]int, 10000)
	for i := range items {
		items[i] = i
	}
	built := map[int]bool{}
	selected := ui.NewSignal(-1)
	v := ui.NewTester(func() {
		k.Scope(func() {
			k.DataTable(dui.Table[int, int]{Rows: dui.Rows[int, int]{Label: "Entries", Items: func() []int { return items }, Key: func(i int) int { return i }, Selected: selected},
				Columns: []dui.Column[int]{{Header: ui.TableColumn{Title: "Index"}, Cell: func(i int) { built[i] = true; ui.Text(fmt.Sprint(i)) }}},
			}).Style(s.Width(s.Fill), s.Height(s.Fill))
		}).Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 320, 200)
	defer v.Close()
	click(t, v, "0")
	v.Key(0, ui.KeyEnd)
	v.Advance(time.Second)
	if len(built) > 64 || !built[9999] || selected.Peek() != 9999 {
		t.Fatalf("built %d, end visible %v, selection %d", len(built), built[9999], selected.Peek())
	}
}

func TestTrees(t *testing.T) {
	k := testKit(t, "macos", dui.Light)
	for _, table := range []bool{false, true} {
		t.Run(fmt.Sprintf("table-%v", table), func(t *testing.T) {
			open := ui.NewSet[string]()
			selected := ui.NewSignal("")
			id := func(v string) string { return v }
			rows := dui.Rows[string, string]{Label: "Packages", Items: func() []string { return []string{"Root", "Else"} }, Key: id, Selected: selected}
			children := func(v string) []string {
				if v == "Root" {
					return []string{"Sub", "Other"}
				}
				return nil
			}
			v := ui.NewTester(func() {
				k.Scope(func() {
					if table {
						k.TreeTable(dui.Table[string, string]{Rows: rows, Columns: []dui.Column[string]{{Header: ui.TableColumn{Title: "Package"}, Text: id}}}, children, open).Style(s.Width(s.Fill), s.Height(s.Fill))
					} else {
						k.TreeView(rows, children, open, nil).Style(s.Width(s.Fill), s.Height(s.Fill))
					}
				}).Style(s.Width(s.Fill), s.Height(s.Fill))
			}, 330, 310)
			defer v.Close()
			if v.HasText("Sub") {
				t.Fatal("starts expanded")
			}
			click(t, v, "Root")
			v.Key(0, ui.KeyRight)
			v.Key(0, ui.KeyRight)
			if !v.HasText("Sub") || selected.Peek() != "Sub" {
				t.Fatalf("missing child %v, selection %q", v.HasText("Sub"), selected.Peek())
			}
			v.Key(0, ui.KeyLeft)
			v.Key(0, ui.KeyLeft)
			v.Advance(time.Second)
			if v.HasText("Sub") || selected.Peek() != "Root" {
				t.Fatalf("did not collapse: %q", selected.Peek())
			}
		})
	}
}

func TestPropertyGridKeepsEditor(t *testing.T) {
	k := testKit(t, "cove", dui.Light)
	count := 0
	value := ui.NewSignal("")
	var field ui.Element
	v := ui.NewTester(func() {
		k.Scope(func() {
			k.PropertyGrid("Format", []dui.Property{{Group: "Source", Label: "Resource", Description: "Local file", Editor: func(k dui.Kit) ui.Element {
				count++
				field = k.TextField(value, "File name").Style(s.Width(s.Fill))
				return field
			}}, {Label: "Type", Value: func() string { return "JSON" }}})
		}).Style(s.Width(s.Fill))
	}, 620, 350)
	defer v.Close()
	field.Focus()
	v.Frame()
	v.Type("folder")
	label, ok := v.Find("Resource")
	before, _ := v.Find("File name")
	if !ok || before.X <= label.X {
		t.Fatalf("wide layout label %v field %v", label, before)
	}
	v.Resize(280, 380)
	v.Advance(time.Second)
	v.Type("2")
	label, _ = v.Find("Resource")
	after, _ := v.Find("File name")
	if count != 1 || value.Peek() != "folder2" || after.Y <= label.Y || after.X+after.W > 280 {
		t.Fatalf("lost state or wrapping, mounted %d, value %s, label %v field %v", count, value.Peek(), label, after)
	}
}
