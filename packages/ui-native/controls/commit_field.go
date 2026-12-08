package controls

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// CommitField selects its contents on focus and commits the current value on
// Enter or blur. Callers own validation and persistence.
func (k Kit) CommitField(c *ui.Context, value *ui.Signal[string], options FieldOptions, readOnly func() bool, onCommit func(string)) *ui.TextInputElement {
	input := ui.TextInputBase(value).Placeholder(options.Placeholder)
	k.styleField(c, input.Element, options)
	locked := func() bool { return options.Disabled || options.ReadOnly || (readOnly != nil && readOnly()) }
	return BindFieldCommit(c, input, value, locked, onCommit)
}

// BindFieldCommit applies the same focus and commit behavior to an input
// with caller-supplied appearance.
func BindFieldCommit(c *ui.Context, input *ui.TextInputElement, value *ui.Signal[string], readOnly func() bool, onCommit func(string)) *ui.TextInputElement {
	locked := func() bool { return readOnly != nil && readOnly() }
	input.ReadOnly(locked)
	committed := false
	var last string
	commit := func() {
		current := value.Peek()
		if onCommit != nil && !locked() && (!committed || current != last) {
			last, committed = current, true
			onCommit(current)
		}
	}
	input.OnSubmit(commit)
	input.OnFocus(func(focused bool) {
		if !focused {
			commit()
			return
		}
		committed = false
		c.Post(func() {
			if input.Focused() && !locked() {
				input.SetTextSelection(0, math.MaxInt)
			}
		})
	})
	return input
}
