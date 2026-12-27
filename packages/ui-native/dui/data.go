// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package dui

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Column retains MyGo's header, width, ordering and frozen-column options.
// Give a Text accessor, a Cell slot, or both. A custom cell still uses
// Text for default sorting. Compare can implement a numeric or locale sort.
type Column[T any] struct {
	Header  ui.TableColumn
	Text    func(T) string
	Cell    func(T)
	Compare func(a, b T) int
}

// Rows is shared by tables and trees. Items may read signals. Keys must be
// unique across the data, including currently collapsed nodes. Set at most
// one of Selected and Multiple. Without either, rows are read-only.
type Rows[T any, K comparable] struct {
	Label    string
	Items    func() []T
	Key      func(T) K
	Name     func(T) string
	Selected *ui.Signal[K]
	Multiple *ui.Set[K]
	Activate func(T)
}

// Table describes a projection. Only the visible cells are built. Sorting
// is stable and applies to a copy of each sibling list. Keep Order in the
// application if the order should survive unmounting.
type Table[T any, K comparable] struct {
	Rows    Rows[T, K]
	Columns []Column[T]
	Order   *ui.Signal[ui.SortOrder]
}

func (t Table[T, K]) headers() []ui.TableColumn {
	result := make([]ui.TableColumn, len(t.Columns))
	for i, col := range t.Columns {
		h := col.Header
		if h.ID == "" {
			h.ID = h.Title
		}
		if col.Text == nil && col.Compare == nil {
			h.Sortable = false
		}
		result[i] = h
	}
	return result
}
func (t Table[T, K]) ordered(rows []T) []T {
	if len(rows) < 2 || t.Order == nil {
		return rows
	}
	order := t.Order.Get()
	if order.Column == "" {
		return rows
	}
	for _, col := range t.Columns {
		id := col.Header.ID
		if id == "" {
			id = col.Header.Title
		}
		if id != order.Column || !col.Header.Sortable {
			continue
		}
		cmp := col.Compare
		if cmp == nil {
			if col.Text == nil {
				return rows
			}
			cmp = func(a, b T) int { return strings.Compare(col.Text(a), col.Text(b)) }
		}
		out := slices.Clone(rows)
		slices.SortStableFunc(out, func(a, b T) int {
			if order.Descending {
				return cmp(b, a)
			}
			return cmp(a, b)
		})
		return out
	}
	return rows
}
func (t Table[T, K]) cell(item T, col int) {
	c := t.Columns[col]
	if c.Cell != nil {
		c.Cell(item)
		return
	}
	if c.Text != nil {
		ui.Text(func() string { return c.Text(item) }).Style(s.SingleLine(true), s.MinWidth(0)).TooltipTruncated()
	}
}
func (k Kit) dataStyle() (s.Attr, func() float32) {
	kit := k.Controls()
	c := ui.Current()
	h, _ := kit.Dimensions()
	return s.Dynamic(func() s.Attr {
		p := kit.Theme(c)
		return s.Of(s.MinWidth(0), s.MinHeight(0), s.Radius(p.Radius), s.BorderWidth(kit.SurfaceBorderWidth(c)), s.BorderColor(p.Border),
			s.Background(p.Surface), s.TextColor(p.Text))
	}), func() float32 { return max(h+4, kit.Theme(c).FontSize+16) }
}

// DataTable binds a virtual, resizable table. Customize its returned handle
// for cell selection, column layout persistence and context menus.
func (k Kit) DataTable[T any, K comparable](t Table[T, K]) *ui.TableElement[T, K] {
	r := t.Rows
	frame, height := k.dataStyle()
	if t.Order == nil {
		t.Order = ui.NewSignal(ui.SortOrder{})
	}
	view := ui.Table(func() []T { return t.ordered(r.Items()) }, r.Key, t.headers(), t.cell).
		Label(r.Label).Style(frame).Sort(t.Order).RoundRows()
	ui.Watch(height, func(h, _ float32) { view.RowHeight(h) })
	if r.Name != nil {
		view.RowLabel(r.Name)
	}
	if r.Multiple != nil {
		view.SelectMany(r.Multiple)
	} else if r.Selected != nil {
		view.Select(r.Selected)
	}
	if r.Activate != nil {
		view.OnActivate(r.Activate)
	}
	return view
}

// TreeTable uses the first column as a tree. Return nil for leaves.
// The supplied open set is never reset when sibling order changes.
func (k Kit) TreeTable[T any, K comparable](t Table[T, K], children func(T) []T, open *ui.Set[K]) *ui.OutlineTableElement[T, K] {
	r := t.Rows
	frame, height := k.dataStyle()
	if t.Order == nil {
		t.Order = ui.NewSignal(ui.SortOrder{})
	}
	view := ui.OutlineTable(func() []T { return t.ordered(r.Items()) }, r.Key,
		func(item T) []T { return t.ordered(children(item)) }, t.headers(), t.cell).
		Label(r.Label).Style(frame).Sort(t.Order)
	ui.Watch(height, func(h, _ float32) { view.RowHeight(h).Indent(h / 2) })
	if open != nil {
		view.Expanded(open)
	}
	if r.Name != nil {
		view.RowLabel(r.Name)
	}
	if r.Multiple != nil {
		view.SelectMany(r.Multiple)
	} else if r.Selected != nil {
		view.Select(r.Selected)
	}
	if r.Activate != nil {
		view.OnActivate(r.Activate)
	}
	return view
}

// TreeView uses Name for both type-ahead and the default label. The
// optional row slot can supply icons and details beside the disclosure.
func (k Kit) TreeView[T any, K comparable](r Rows[T, K], children func(T) []T, open *ui.Set[K], row func(T, ui.TreeRow)) *ui.TreeElement[T, K] {
	frame, height := k.dataStyle()
	if r.Name == nil {
		r.Name = func(v T) string { return fmt.Sprint(r.Key(v)) }
	}
	if row == nil {
		row = func(v T, _ ui.TreeRow) {
			ui.Text(func() string { return r.Name(v) }).Style(s.MinWidth(0), s.SingleLine(true)).TooltipTruncated()
		}
	}
	view := ui.Tree(r.Items, r.Key, children, row).Style(frame)
	ui.Watch(height, func(h, _ float32) { view.RowHeight(h).Indent(h / 2) })
	view.Element.Label(r.Label)
	view.RowLabel(r.Name)
	if open != nil {
		view.Expanded(open)
	}
	if r.Multiple != nil {
		view.SelectMany(r.Multiple)
	} else if r.Selected != nil {
		view.Select(r.Selected)
	}
	if r.Activate != nil {
		view.OnActivate(r.Activate)
	}
	return view
}
