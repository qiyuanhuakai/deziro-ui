// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package modescope

import (
	"sync"

	"github.com/egoist/mygo/ui"
)

// Pair constructs each desktop pattern at most once per mount. Adapters
// supplied explicitly by a host keep their own fixed look.
type Pair[T any] struct {
	light, dark func() *T
	mode        *ui.Memo[bool]
}

func NewPair[T any](mode *ui.Memo[bool], light, dark func() *T) Pair[T] {
	return Pair[T]{sync.OnceValue(light), sync.OnceValue(dark), mode}
}

func (p Pair[T]) Current() *T {
	if p.mode.Get() {
		return p.dark()
	}
	return p.light()
}

// Only the facade knows the complete set of patterns. Store heterogeneous
// pairs on the owning theme to avoid a controls -> patterns import cycle.
var Widgets = ui.NewThemeKey[[]any]()

// Follow returns the live paint source only for the exact scoped instance.
// The association is made once, while the control still has its parent.
func Follow[T any](c *ui.Context, widget *T) func() *T {
	if read, ok := Lookup(c, widget); ok {
		return read
	}
	return func() *T { return widget }
}

// Lookup also recognizes an adapter captured before the last mode change.
func Lookup[T any](c *ui.Context, widget *T) (func() *T, bool) {
	pairs, ok := Widgets.Lookup(ui.Untrack(c.Theme))
	if !ok {
		return nil, false
	}
	for _, entry := range pairs {
		p, ok := entry.(Pair[T])
		if !ok {
			continue
		}
		active, other := p.light, p.dark
		if p.mode.Peek() {
			active, other = other, active
		}
		if active() == widget || other() == widget {
			return p.Current, true
		}
	}
	return nil, false
}
