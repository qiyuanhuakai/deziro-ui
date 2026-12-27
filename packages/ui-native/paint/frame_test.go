// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package paint

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func palette(role string) ([4]uint8, bool) {
	m := map[string][4]uint8{"warm": {244, 80, 12, 255}, "cool": {10, 90, 245, 255}, "ink": {0, 18, 35, 255}, "white": {255, 255, 255, 255}}
	c, ok := m[role]
	return c, ok
}

func TestMotionResumesAtCurrentValue(t *testing.T) {
	var a Motion
	start := time.Unix(1, 0)
	d := 100 * time.Millisecond
	a.sample(start, State{}, d, "linear")
	a.sample(start, State{Hover: true}, d, "linear")
	now := start.Add(d / 2)
	w, more := a.sample(now, State{}, d, "linear")
	if !more || w[hover] != .5 {
		t.Fatal(w, more)
	}
	w, _ = a.sample(now.Add(d/2), State{}, d, "linear")
	if w[hover] != .25 {
		t.Fatal(w)
	}
	w, more = a.sample(now.Add(d), State{Hover: true, Pressed: true, Selected: true, Disabled: true}, 0, "ease-out")
	if more || w[hover] != 0 || w[pressed] != 0 || w[selected] != 1 || w[disabled] != 1 {
		t.Fatal(w)
	}
}

func TestScalarLimitsAndStaticFallback(t *testing.T) {
	for _, value := range []string{`["div",1,0]`, `["clamp",4,3,2]`} {
		e, err := compileExpression([]byte(value))
		if err != nil || e.run(values{}, .45) != .45 {
			t.Fatal(e, err)
		}
	}
	for i := 63; i <= 64; i++ {
		data := strings.Repeat(`["abs",`, i) + "1" + strings.Repeat("]", i)
		result, err := compileExpression([]byte(data))
		if (err == nil) != (i == 63) || err == nil && result.run(values{}, 0) != 1 {
			t.Fatal(i, err)
		}
	}
	e, err := compileExpression([]byte(`["mix",0,1,["div","height","width"]]`))
	if err != nil || e.run(values{width: 40, height: 10}, .3) != .25 {
		t.Fatal(e, err)
	}
}

func TestInvalidSurfaceIsRejectedAtCompileTime(t *testing.T) {
	for _, bad := range []string{
		`{"type":"radial","stops":[{"at":0,"color":"ink"},{"at":1.1,"color":"white"}]}`,
		`{"type":"noise","opacity":1,"opacity":0}`,
		`{"type":"path","commands":[["M",0,0],["L",1,0],["L",1,1],["L",0,1]]}`,
		`{"type":"noise","expression":["shell","test"]}`,
		`{"type":"texture","asset":"test"}`,
		`{"type":"icon","asset":"https://invalid","size":4,"color":"white","x":0,"y":0}`,
		`{"type":"grid","step":3,"width":1,"color":"warm"}`,
		`{"type":"innerGlow","blur":6,"color":"missing"}`,
		`{"type":"noise","animation":{"durationMs":200,"keyframes":[{"at":0,"value":0},{"at":0,"value":1}]}}`,
		`{"type":"noise","animation":{"durationMs":200,"easing":"eval"}}`,
		`{"type":"noise","undeclared":true}`,
	} {
		if _, err := Compile([]Layer{{Target: "card", Paint: []byte(bad)}}, palette, 100, "", Options{}); err == nil {
			t.Fatalf("accepted %s", bad)
		}
	}
	for _, kind := range []string{"linear", "path", "noise"} {
		n := map[string]int{"linear": MaxStops, "path": MaxSegments, "noise": MaxKeyframes}[kind]
		for _, count := range []int{n, n + 1} {
			entries := []any{}
			for i := 0; i < count; i++ {
				v := float64(i) / float64(count-1)
				switch kind {
				case "linear":
					entries = append(entries, map[string]any{"color": "warm", "at": v})
				case "noise":
					entries = append(entries, map[string]any{"value": v, "at": v})
				case "path":
					switch i {
					case 0:
						entries = append(entries, []any{"M", 0, 0})
					case count - 1:
						entries = append(entries, []any{"Z"})
					default:
						entries = append(entries, []any{"L", v, v * v})
					}
				}
			}
			value := map[string]any{"type": kind}
			switch kind {
			case "linear":
				value["stops"] = entries
			case "path":
				value["commands"] = entries
			case "noise":
				value["animation"] = map[string]any{"durationMs": 1000, "keyframes": entries}
			}
			raw, _ := json.Marshal(value)
			if _, err := Compile([]Layer{{Target: "card", Paint: raw}}, palette, 100, "", Options{}); (err == nil) != (count == n) {
				t.Fatal(kind, count, err)
			}
		}
	}
}

func TestPaintActualContourAndMotion(t *testing.T) {
	var layers []Layer
	if err := json.Unmarshal([]byte(`[
        {"target":"card","paint":{"type":"path","commands":[["M",0.2,0],["L",0.8,0],["Q",1,0,1,0.3],["L",1,1],["C",0.4,1,0,1,0,0.7],["Z"]]}},
        {"target":"card","paint":{"type":"shadow","color":"ink","x":2,"y":1,"blur":4,"opacity":0.2}},
        {"target":"card","paint":{"type":"radial","stops":[{"at":0,"color":"warm"},{"at":0.55,"color":"cool"},{"at":1,"color":"ink"}]}},
        {"target":"card","paint":{"type":"noise","opacity":0.07}},
        {"target":"card","paint":{"type":"stripes","color":"white","step":8,"width":2,"opacity":0.2}},
        {"target":"card","paint":{"type":"grid","color":"white","width":1,"step":12,"animation":{"loop":true,"durationMs":900,"keyframes":[{"at":0,"value":0},{"at":1,"value":1}]}}},
        {"target":"card","paint":{"type":"innerGlow","color":"white","blur":6}},
        {"target":"card","state":"hover","paint":{"type":"stroke","color":"warm","widths":[3,1,1,3]}}
    ]`), &layers); err != nil {
		t.Fatal(err)
	}
	render := func(q float32, reduce, hidden, point bool) []byte {
		cfg := Options{Sample: func() (float32, bool) { return q, true }, Active: func() bool { return !hidden }}
		program, err := Compile(layers, palette, 150, "ease-in-out", cfg)
		if err != nil {
			t.Fatal(err)
		}
		face := Face{Fill: style.Hex("#986600")}
		f := Frame{Program: program, Surface: new(Surface), Normal: face, Hover: face, Pressed: face}
		test := ui.NewTester(func() {
			el := ui.Box().Style(style.Width(192), style.Height(82)).OnClick(func() {})
			Bind(ui.Current(), el, func(*Surface) Frame { return f })
		}, 210, 100)
		test.SetReduceMotion(reduce)
		if point {
			test.MoveTo(ui.Point{X: 90, Y: 31})
		}
		test.Advance(550 * time.Millisecond)
		im := test.Image()
		if im.RGBAAt(88, 41) == im.RGBAAt(108, 70) || im.RGBAAt(2, 2) == im.RGBAAt(88, 41) {
			t.Fatal("missing gradient or path")
		}
		return bytes.Clone(im.Pix)
	}
	zero, half, end := render(0, false, false, false), render(.5, false, false, false), render(1, false, false, false)
	if bytes.Equal(zero, half) || bytes.Equal(half, end) || bytes.Equal(end, render(1, false, false, true)) {
		t.Fatal("missing progress or hover")
	}
	for _, input := range [][2]bool{{true, false}, {false, true}} {
		first := render(0, input[0], input[1], false)
		last := render(1, input[0], input[1], false)
		if !bytes.Equal(first, last) {
			count := 0
			for i := range first {
				if first[i] != last[i] {
					count++
				}
			}
			t.Errorf("reduced=%v hidden=%v: %d differing values", input[0], input[1], count)
		}
	}
}

func TestStripesFollowDiagonalAcrossRows(t *testing.T) {
	program, err := Compile([]Layer{{Target: "card", Paint: json.RawMessage(`{"type":"stripes","color":"warm","step":16,"width":2}`)}}, palette, 0, "", Options{})
	if err != nil {
		t.Fatal(err)
	}
	face := Face{Fill: style.RGB(0, 0, 0)}
	f := Frame{Program: program, Surface: new(Surface), Normal: face, Hover: face, Pressed: face}
	view := ui.NewTester(func() {
		el := ui.Box().Style(style.Width(72), style.Height(54))
		Bind(ui.Current(), el, func(*Surface) Frame { return f })
	}, 72, 54)
	defer view.Close()
	img := view.Image()
	// At each pixel center on x+y=48, red is the stripe. Eight DIPs
	// farther right at the same height must be the background.
	for _, y := range []int{5, 11, 18, 25, 31, 37, 42} {
		x := 47 - y
		if img.RGBAAt(x, y).R < 180 || img.RGBAAt(x+8, y).R > 40 {
			t.Fatalf("at (%d,%d), stripe %v gap %v", x, y, img.RGBAAt(x, y), img.RGBAAt(x+8, y))
		}
	}
}
