// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

// Package paint compiles bounded, local decoration for Native elements.
// Programs contain only resolved colors, resources, paths and scalar math.
// They have no API for application data, file access, events or layout.
package paint

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"time"
)

const (
	MaxLayers    = 32
	MaxSegments  = 256
	MaxStops     = 16
	MaxKeyframes = 32
	MaxNodes     = 64
)

type op struct {
	name   string
	scalar float64
}
type expression []op

// Prefix arrays compile to straight-line postfix instructions. A node is a
// number, an input or a fixed-arity operation. The evaluator never recurses.
func compileExpression(data json.RawMessage) (expression, error) {
	if len(data) == 0 {
		return nil, nil
	}
	var x any
	if err := json.Unmarshal(data, &x); err != nil {
		return nil, err
	}
	var program expression
	count := 0
	var emit func(any) error
	emit = func(v any) error {
		count++
		if count > MaxNodes {
			return fmt.Errorf("expression exceeds %d nodes", MaxNodes)
		}
		var ins op
		switch item := v.(type) {
		case float64:
			if math.Abs(item) > 1e6 {
				return fmt.Errorf("expression literal outside ±1000000")
			}
			ins.scalar = item
		case string:
			switch item {
			case "width", "height", "t", "hover", "pressed", "selected", "focus", "disabled", "dragging":
				ins.name = item
			default:
				return fmt.Errorf("unknown expression input %q", item)
			}
		case []any:
			if len(item) == 0 {
				return fmt.Errorf("empty expression")
			}
			name, ok := item[0].(string)
			n := 0
			switch name {
			case "add", "sub", "mul", "div", "min", "max":
				n = 2
			case "mix", "clamp":
				n = 3
			case "sin", "cos", "abs":
				n = 1
			}
			if !ok || n == 0 || len(item) != n+1 {
				return fmt.Errorf("unknown operator or wrong arity %q", name)
			}
			for _, a := range item[1:] {
				if err := emit(a); err != nil {
					return err
				}
			}
			ins.name = name
		default:
			return fmt.Errorf("expected a number, input or expression array")
		}
		program = append(program, ins)
		return nil
	}
	if err := emit(x); err != nil {
		return nil, err
	}
	return program, nil
}

type values struct {
	width, height, t float32
	weights          [stateCount]float32
}

func (program expression) run(v values, fallback float32) float32 {
	if len(program) == 0 || len(program) > MaxNodes {
		return fallback
	}
	var stack [MaxNodes]float64
	n := 0
	for _, ins := range program {
		value := ins.scalar
		switch ins.name {
		case "width":
			value = float64(v.width)
		case "height":
			value = float64(v.height)
		case "t":
			value = float64(v.t)
		case "hover", "pressed", "selected", "focus", "disabled", "dragging":
			value = float64(v.weights[stateIndex(ins.name)])
		case "cos", "sin", "abs":
			if n < 1 {
				return fallback
			}
			n--
			switch ins.name {
			case "cos":
				value = math.Cos(stack[n])
			case "sin":
				value = math.Sin(stack[n])
			case "abs":
				value = math.Abs(stack[n])
			}
		case "mix", "clamp":
			if n < 3 {
				return fallback
			}
			n -= 3
			a, b, c := stack[n], stack[n+1], stack[n+2]
			if ins.name == "clamp" {
				if b > c {
					return fallback
				}
				value = min(c, max(b, a))
			} else {
				value = a + (b-a)*c
			}
		case "add", "sub", "mul", "div", "min", "max":
			if n < 2 {
				return fallback
			}
			n -= 2
			a, b := stack[n], stack[n+1]
			switch ins.name {
			case "add":
				value = a + b
			case "sub":
				value = a - b
			case "mul":
				value = a * b
			case "div":
				if b == 0 {
					return fallback
				}
				value = a / b
			case "min":
				value = min(a, b)
			case "max":
				value = max(a, b)
			}
		case "":
		default:
			return fallback
		}
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return fallback
		}
		stack[n] = value
		n++
	}
	if n != 1 {
		return fallback
	}
	return float32(min(1, max(0, stack[0])))
}

type keyframe struct {
	At    *float32 `json:"at"`
	Value *float32 `json:"value"`
}
type animation struct {
	Duration int        `json:"durationMs"`
	Loop     bool       `json:"loop"`
	Easing   string     `json:"easing"`
	Frames   []keyframe `json:"keyframes"`
}

// ValidateEasing lets a host diagnose an invalid setting even on an empty skin.
func ValidateEasing(name string) error {
	if !validEase(name) {
		return fmt.Errorf("unsupported easing %q", name)
	}
	return nil
}
func validEase(s string) bool {
	switch s {
	case "", "linear", "ease-in", "ease-out", "ease-in-out":
		return true
	}
	return false
}
func ease(s string, q float32) float32 {
	switch s {
	case "ease-in":
		return q * q
	case "ease-out":
		return q * (2 - q)
	case "ease-in-out":
		return q * q * (3 - 2*q)
	}
	return q
}
func unit(q float32) bool { return q >= 0 && q <= 1 }
func (a *animation) check() error {
	if a == nil {
		return nil
	}
	if a.Duration < 1 || a.Duration > 60000 || !validEase(a.Easing) {
		return fmt.Errorf("animation needs 1..60000 ms and a supported easing")
	}
	if len(a.Frames) == 0 {
		return nil
	}
	if len(a.Frames) < 2 || len(a.Frames) > MaxKeyframes {
		return fmt.Errorf("animation requires 2..%d keyframes", MaxKeyframes)
	}
	prev := float32(-1)
	for i, k := range a.Frames {
		if k.At == nil || k.Value == nil || !unit(*k.At) || !unit(*k.Value) || *k.At <= prev || i == 0 && *k.At != 0 {
			return fmt.Errorf("animation.keyframes[%d] needs increasing at and value in 0..1", i)
		}
		prev = *k.At
	}
	if prev != 1 {
		return fmt.Errorf("last keyframe must be at 1")
	}
	return nil
}
func (a *animation) at(q float32) float32 {
	if len(a.Frames) == 0 {
		return 1
	}
	i := sort.Search(len(a.Frames), func(i int) bool { return *a.Frames[i].At >= q })
	if i <= 0 {
		return *a.Frames[0].Value
	}
	if i >= len(a.Frames) {
		return *a.Frames[len(a.Frames)-1].Value
	}
	lo, hi := a.Frames[i-1], a.Frames[i]
	t := ease(a.Easing, (q-*lo.At)/(*hi.At-*lo.At))
	return *lo.Value + (*hi.Value-*lo.Value)*t
}

const (
	rest = iota
	hover
	pressed
	selected
	focus
	disabled
	dragging
	stateCount
)

func stateIndex(s string) int {
	switch s {
	case "", "default":
		return rest
	case "hover":
		return hover
	case "pressed":
		return pressed
	case "selected":
		return selected
	case "focus":
		return focus
	case "disabled":
		return disabled
	case "dragging":
		return dragging
	default:
		return -1
	}
}

// State is supplied by the host element. An overlay never owns input.
type State struct{ Hover, Pressed, Selected, Focus, Disabled, Dragging, Hidden bool }

func (s State) mask() [stateCount]bool {
	return [stateCount]bool{true, s.Hover && !s.Disabled, s.Pressed && !s.Disabled, s.Selected, s.Focus, s.Disabled, s.Dragging && !s.Disabled}
}

type track struct {
	start    time.Time
	from, to float32
}

func (t track) value(now time.Time, d time.Duration, easing string) (float32, bool) {
	if d <= 0 || t.from == t.to || now.Sub(t.start) >= d {
		return t.to, false
	}
	q := max(0, float32(now.Sub(t.start))/float32(d))
	return t.from + (t.to-t.from)*ease(easing, q), true
}

// Motion is local to an element. Never share a transition clock between cards.
type Motion struct {
	tracks [stateCount]track
	ready  bool
}

func (m *Motion) sample(now time.Time, s State, d time.Duration, easing string) ([stateCount]float32, bool) {
	var weights [stateCount]float32
	active := false
	for i, set := range s.mask() {
		end := float32(0)
		if set {
			end = 1
		}
		t := &m.tracks[i]
		if !m.ready || d == 0 || s.Disabled && (i == hover || i == pressed || i == dragging) {
			if !m.ready || t.to != end || t.from != end {
				*t = track{now, end, end}
			}
		} else if t.to != end {
			current, _ := t.value(now, d, easing)
			*t = track{now, current, end}
		}
		val, moving := t.value(now, d, easing)
		weights[i] = val
		active = active || moving
	}
	m.ready = true
	return weights, active
}
