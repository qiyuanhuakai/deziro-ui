// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package paint

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/strictjson"
)

// Resource is a verified offline image. Its lifetime belongs to the skin.
type Resource struct {
	Bitmap *ui.Bitmap
	Icon   *ui.SVG
}

type Resolve func(string) (Resource, error)
type Palette func(string) ([4]uint8, bool)
type Layer struct {
	Target string          `json:"target"`
	State  string          `json:"state,omitempty"`
	Paint  json.RawMessage `json:"paint"`
}

// Options never takes callbacks from the file. The host can freeze time for
// snapshots and stop invalidation while the window is hidden.
type Options struct {
	Resolve      Resolve
	Active       func() bool
	Sample       func() (float32, bool)
	ReduceMotion func() bool
}

type point struct {
	At    *float32 `json:"at"`
	Color string   `json:"color"`
}

type params struct {
	Type       string          `json:"type"`
	Color      string          `json:"color"`
	Opacity    *float32        `json:"opacity"`
	Animation  *animation      `json:"animation"`
	Expression json.RawMessage `json:"expression"`
	Commands   [][]any         `json:"commands"`
	Widths     []float32       `json:"widths"`
	Radii      []float32       `json:"radii"`
	Size       float32         `json:"size"`
	Stops      []point         `json:"stops"`
	Center     []float32       `json:"center"`
	Radius     float32         `json:"radius"`
	Angle      float32         `json:"angle"`
	X          float32         `json:"x"`
	Y          float32         `json:"y"`
	Blur       float32         `json:"blur"`
	Spread     float32         `json:"spread"`
	Inset      bool            `json:"inset"`
	Step       float32         `json:"step"`
	Width      float32         `json:"width"`
	Asset      string          `json:"asset"`
}
type command struct {
	op     byte
	coords [6]float32
}

type item struct {
	kind         string
	phase, state int
	color        style.Color
	opacity      float32
	anim         *animation
	expr         expression
	commands     []command
	stops        []ui.GradientStop
	data         [4]float32
	resource     Resource
}

const (
	geometry = iota
	outer
	base
	texture
	inner
	lines
	ring
)

// Program is an immutable, reusable description. Local motion and scroll
// visibility belong to each mounted element, never to this object.
type Program struct {
	items    []item
	duration time.Duration
	easing   string
	options  Options
}

func resolveColor(p Palette, role string) (style.Color, error) {
	if p != nil && role != "" && len(role) <= 64 {
		if c, ok := p(role); ok {
			return style.RGBA(c[0], c[1], c[2], float32(c[3])/255), nil
		}
	}
	return style.Color{}, fmt.Errorf("unknown color role %q", role)
}

func compilePath(rows [][]any) ([]command, error) {
	if len(rows) < 4 || len(rows) > MaxSegments {
		return nil, fmt.Errorf("commands needs 4..%d commands", MaxSegments)
	}
	out := make([]command, len(rows))
	for i, row := range rows {
		if len(row) == 0 {
			return nil, fmt.Errorf("commands[%d] is empty", i)
		}
		op, ok := row[0].(string)
		n, valid := map[string]int{"M": 2, "L": 2, "Q": 4, "C": 6, "Z": 0}[op]
		if !ok || !valid || len(row) != n+1 || (op == "M") != (i == 0) || (op == "Z") != (i == len(rows)-1) {
			return nil, fmt.Errorf("commands[%d] needs one closed M L/Q/C Z contour", i)
		}
		out[i].op = op[0]
		for j, v := range row[1:] {
			x, ok := v.(float64)
			if !ok || x < 0 || x > 1 {
				return nil, fmt.Errorf("commands[%d][%d] must be normalized", i, j+1)
			}
			out[i].coords[j] = float32(x)
		}
	}
	return out, nil
}

func Compile(layers []Layer, palette Palette, transition int, easing string, options Options) (*Program, error) {
	if len(layers) > MaxLayers || transition < 0 || transition > 500 || !validEase(easing) {
		return nil, fmt.Errorf("expected at most 32 layers and 0..500 ms with valid easing")
	}
	p := &Program{duration: time.Duration(transition) * time.Millisecond, easing: easing, options: options}
	shadows, contours, total := 0, 0, 0
	for idx, input := range layers {
		total += len(input.Paint)
		if total > 256*1024 {
			return nil, fmt.Errorf("paint exceeds 256 KiB")
		}
		if (input.Target != "card" && input.Target != "section") || input.Target != layers[0].Target {
			return nil, fmt.Errorf("layer %d: a program describes one card or section", idx)
		}
		it, err := compileItem(input, palette, options.Resolve)
		if err != nil {
			return nil, fmt.Errorf("layer %d paint: %w", idx, err)
		}
		if it.phase == geometry {
			contours++
		}
		if it.phase == outer || it.phase == inner {
			shadows++
		}
		if contours > 1 || shadows > 4 {
			return nil, fmt.Errorf("use one contour and up to four shadows per surface")
		}
		p.items = append(p.items, it)
	}
	slices.SortStableFunc(p.items, func(a, b item) int { return a.phase - b.phase })
	return p, nil
}

func compileItem(input Layer, palette Palette, resolve Resolve) (item, error) {
	var p params
	var it item
	if err := strictjson.Decode(input.Paint, &p); err != nil {
		return it, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(input.Paint, &fields); err != nil {
		return it, err
	}
	it.kind, it.state, it.opacity = p.Type, stateIndex(input.State), 1
	if it.state < 0 {
		return it, fmt.Errorf("invalid state %q", input.State)
	}
	var err error
	check := func(allowed string, required ...string) error {
		allowed = " type " + allowed + " "
		if it.phase != geometry {
			allowed += "opacity animation expression "
		}
		for field := range fields {
			if strings.Contains(field, " ") || !strings.Contains(allowed, " "+field+" ") {
				return fmt.Errorf("%s does not support %q", it.kind, field)
			}
		}
		for _, field := range required {
			if _, ok := fields[field]; !ok {
				return fmt.Errorf("%s needs %s", it.kind, field)
			}
		}
		return nil
	}
	if p.Opacity != nil {
		if !unit(*p.Opacity) {
			return it, fmt.Errorf("opacity outside 0..1")
		}
		it.opacity = *p.Opacity
	}
	if err = p.Animation.check(); err != nil {
		return it, err
	}
	if p.Animation != nil && len(p.Animation.Frames) == 0 && len(p.Expression) == 0 {
		return it, fmt.Errorf("animation needs keyframes or expression")
	}
	it.anim = p.Animation
	it.expr, err = compileExpression(p.Expression)
	if err != nil {
		return it, err
	}
	lengths := func(values []float32, limit float32) error {
		if len(values) != 4 {
			return fmt.Errorf("%s needs four lengths", it.kind)
		}
		for i, v := range values {
			if v < 0 || v > limit {
				return fmt.Errorf("length exceeds 0..%g", limit)
			}
			it.data[i] = v
		}
		return nil
	}
	switch p.Type {
	case "path", "chamfer", "corners":
		if it.state != rest {
			return it, fmt.Errorf("a shared custom contour needs the default state")
		}
		switch p.Type {
		case "path":
			if err = check("commands"); err == nil {
				it.commands, err = compilePath(p.Commands)
			}
		case "corners":
			if err = check("radii"); err == nil {
				err = lengths(p.Radii, 64)
			}
		case "chamfer":
			if err = check("size color"); err == nil {
				if p.Size < 1 || p.Size > 16 {
					return it, fmt.Errorf("chamfer size outside 1..16")
				}
				it.data[0] = p.Size
				it.color, err = resolveColor(palette, p.Color)
			}
		}
		return it, err
	case "linear", "radial":
		it.phase = base
		if p.Type == "linear" {
			err = check("stops angle")
			if p.Angle < -360 || p.Angle > 360 {
				return it, fmt.Errorf("angle outside -360..360")
			}
			it.data[0] = p.Angle
		} else {
			err = check("stops center radius")
			if p.Center == nil {
				p.Center = []float32{.5, .5}
			}
			if len(p.Center) != 2 || !unit(p.Center[0]) || !unit(p.Center[1]) || p.Radius < 0 || p.Radius > 4 {
				return it, fmt.Errorf("radial needs center in 0..1 and radius in 0..4")
			}
			it.data = [4]float32{p.Center[0], p.Center[1], p.Radius, 0}
		}
		if err != nil {
			return it, err
		}
		if len(p.Stops) < 2 || len(p.Stops) > MaxStops {
			return it, fmt.Errorf("need 2..%d gradient stops", MaxStops)
		}
		last := float32(-1)
		for j, stop := range p.Stops {
			c, e := resolveColor(palette, stop.Color)
			if e != nil {
				return it, fmt.Errorf("stops[%d]: %w", j, e)
			}
			if stop.At == nil || !unit(*stop.At) || *stop.At <= last {
				return it, fmt.Errorf("stops[%d] must increase within 0..1", j)
			}
			last = *stop.At
			it.stops = append(it.stops, ui.GradientStop{Color: c, At: last})
		}
		return it, nil
	case "stroke":
		it.phase = lines
		if it.state == focus {
			it.phase = ring
		}
		if err = check("color widths"); err == nil {
			err = lengths(p.Widths, 4)
		}
	case "shadow", "innerGlow":
		it.phase = outer
		if p.Inset || p.Type == "innerGlow" {
			it.phase = inner
		}
		if p.Type == "shadow" {
			err = check("color x y blur spread inset", "x", "y", "blur")
		} else {
			err = check("color blur spread", "blur")
		}
		if p.X < -16 || p.X > 16 || p.Y < -16 || p.Y > 16 || p.Blur < 0 || p.Blur > 32 || p.Spread < -8 || p.Spread > 8 {
			return it, fmt.Errorf("shadow geometry outside limits")
		}
		it.data = [4]float32{p.X, p.Y, p.Blur, p.Spread}
	case "noise":
		it.phase = texture
		if err = check(""); err == nil {
			it.resource.Bitmap = noise()
		}
		return it, err
	case "grid", "stripes":
		it.phase = texture
		err = check("color step width")
		if p.Step < 4 || p.Step > 256 || p.Width <= 0 || p.Width > min(8, p.Step/2) {
			return it, fmt.Errorf("expected step 4..256 and width up to min(8, step/2)")
		}
		it.data[0], it.data[1] = p.Step, p.Width
	case "icon", "texture":
		it.phase = texture
		if resolve == nil || p.Asset == "" {
			return it, fmt.Errorf("missing offline resource %q", p.Asset)
		}
		if p.Type == "texture" {
			err = check("asset")
		} else {
			err = check("asset color x y size", "x", "y", "size")
			if !unit(p.X) || !unit(p.Y) || p.Size < 4 || p.Size > 128 {
				return it, fmt.Errorf("icon needs normalized x/y and size 4..128")
			}
			it.data = [4]float32{p.X, p.Y, p.Size}
		}
		if err != nil {
			return it, err
		}
		it.resource, err = resolve(p.Asset)
		if err != nil {
			return it, fmt.Errorf("asset %q: %w", p.Asset, err)
		}
		if p.Type == "texture" {
			if it.resource.Bitmap == nil {
				return it, fmt.Errorf("texture needs a bitmap")
			}
			return it, nil
		}
		if it.resource.Icon == nil {
			return it, fmt.Errorf("icon needs a static SVG")
		}
	default:
		return it, fmt.Errorf("unsupported type %q", p.Type)
	}
	if err != nil {
		return it, err
	}
	it.color, err = resolveColor(palette, p.Color)
	return it, err
}

// A deterministic grain tile shared by all surfaces, tinted in the painter.
var noise = sync.OnceValue(func() *ui.Bitmap {
	tile := image.NewNRGBA(image.Rect(0, 0, 128, 128))
	var s uint32 = 147889
	for y := range 128 {
		for x := range 128 {
			s = s*1664525 + 1013904223
			c := uint8(s >> 24)
			tile.SetNRGBA(x, y, color.NRGBA{R: c, G: c, B: c, A: 255})
		}
	}
	return ui.NewBitmap(tile)
})

func finite(v float32) bool { return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) }
