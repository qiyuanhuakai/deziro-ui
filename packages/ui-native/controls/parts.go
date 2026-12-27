// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package controls

import (
	"regexp"
	"strings"

	"github.com/egoist/mygo/style"
)

// Matching is only done when loading a theme, never during painting.
var partName = regexp.MustCompile(`^[a-z][a-z0-9-]{0,23}(?:\.[a-z][a-z0-9-]{0,23}){2,4}$`)

// PartStyle describes a third-party part. All lengths are DIPs. Size is
// the preferred extent along the component's own axis (diameter for a dial).
// Components remain responsible for layout constraints and hit targets.
type PartStyle struct {
	Fill, Text, Border style.Color
	Size, Radius       float32
}

// PartState is a snapshot of host interaction, never written by recipes.
// Disabled suppresses hover, press and focus. Draw a visible focus ring
// even when the author has not provided a focus color.
type PartState struct {
	Selected, Hovered, Pressed, Focused, Invalid, Disabled bool
}

// Part resolves a namespaced recipe over component-supplied defaults.
// It is allocation-free and safe to use in a drawing callback on a kit
// previously captured via Current. An absent or unqualified key always
// returns the defaults, even when named after a built-in component.
func (k Kit) Part(name string, fallback PartStyle, state PartState) PartStyle {
	k = k.resolved()
	if k.recipes == nil || !strings.Contains(name, ".") {
		return fallback
	}
	states, ok := k.recipes.components[name]
	if !ok {
		return fallback
	}
	base := states["default"]
	if base.Size != nil {
		fallback.Size = *base.Size
	}
	if base.Radius != nil {
		fallback.Radius = *base.Radius
	}
	p := k.recipes.paint(name, paint{fill: fallback.Fill, text: fallback.Text, border: fallback.Border},
		controlState{selected: state.Selected, hovered: state.Hovered, pressed: state.Pressed, focused: state.Focused, invalid: state.Invalid, disabled: state.Disabled})
	fallback.Fill, fallback.Text, fallback.Border = p.fill, p.text, p.border
	return fallback
}
