// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/examples/iris"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/paint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themefile"
)

func mount(t *testing.T, archive []byte, dark bool, phase float32, reduce bool) *ui.Tester {
	t.Helper()
	p, err := themefile.ReadWithOptions(bytes.NewReader(archive), nil, paint.Options{
		Sample:       func() (float32, bool) { return phase, true },
		ReduceMotion: func() bool { return reduce },
	})
	if err != nil {
		t.Fatal(err)
	}
	view, err := notebook(p, dark)
	if err != nil {
		t.Fatal(err)
	}
	v := ui.NewTester(view, width, height)
	v.Advance(time.Second)
	return v
}

func matches(img *image.RGBA, c color.RGBA) int {
	count := 0
	for y := img.Rect.Min.Y; y < img.Rect.Max.Y; y++ {
		for x := img.Rect.Min.X; x < img.Rect.Max.X; x++ {
			if img.RGBAAt(x, y) == c {
				count++
			}
		}
	}
	return count
}

func TestNotebookUsesPortableControls(t *testing.T) {
	data, e := iris.Pack()
	if e != nil {
		t.Fatal(e)
	}
	for i, palette := range [][5]color.RGBA{
		{{96, 54, 178, 255}, {56, 21, 112, 255}, {250, 249, 255, 255}, {213, 242, 223, 255}, {255, 255, 232, 255}},
		{{194, 170, 255, 255}, {169, 141, 250, 255}, {41, 36, 62, 255}, {34, 60, 56, 255}, {35, 22, 65, 255}},
	} {
		v := mount(t, data, i == 1, .5, false)
		if _, ok := v.Find(note); !ok {
			t.Fatal("no card")
		}
		button, ok := v.Find("Save entry")
		if !ok {
			t.Fatal("no primary action")
		}
		before := v.Image()
		rest := matches(before, palette[0])
		if rest < 900 || matches(before, palette[2]) < 3000 || matches(before, palette[3]) < 200 || matches(before, palette[4]) < 2 {
			t.Fatalf("mode %d: missing primary, field or status paint: %d %d %d %d", i, rest, matches(before, palette[2]), matches(before, palette[3]), matches(before, palette[4]))
		}
		if err := v.Hover(note); err != nil {
			t.Fatal(err)
		}
		v.Advance(time.Second)
		if matches(v.Image(), palette[0]) <= rest+60 {
			t.Fatalf("mode %d: hover stroke missing", i)
		}
		if err := v.Click("Pin to notebook"); err != nil {
			t.Fatal(err)
		}
		v.Advance(time.Second)
		if matches(v.Image(), palette[0]) >= rest-50 {
			t.Errorf("mode %d: check mark did not turn off", i)
		}
		v.Press(button.Center(), 0)
		v.Advance(time.Second)
		if matches(v.Image(), palette[1]) < 900 {
			t.Errorf("mode %d: missing pressed fill", i)
		}
	}
}

func TestPortableLayersAffectPixels(t *testing.T) {
	data, e := iris.Pack()
	if e != nil {
		t.Fatal(e)
	}
	img := func(b []byte, q float32, reduce bool) []byte { return mount(t, b, false, q, reduce).Image().Pix }
	first, mid := img(data, 0, false), img(data, .5, false)
	if bytes.Equal(first, mid) || !bytes.Equal(first, img(data, 1, false)) {
		t.Fatal("keyframe replay mismatch")
	}
	if !bytes.Equal(img(data, 0, true), img(data, .5, true)) {
		t.Fatal("reduced motion still animated")
	}
	for _, kind := range []string{"path", "texture", "icon", "radial", "innerGlow", "shadow"} {
		doc, assets := iris.Source()
		var skin map[string]any
		if err := json.Unmarshal(doc.Native, &skin); err != nil {
			t.Fatal(err)
		}
		var kept []any
		for _, layer := range skin["layers"].([]any) {
			p := layer.(map[string]any)["paint"].(map[string]any)
			if p["type"] != kind {
				kept = append(kept, layer)
			}
		}
		skin["layers"] = kept
		doc.Native, e = json.Marshal(skin)
		if e != nil {
			t.Fatal(e)
		}
		without, err := themefile.Pack(doc, assets, nil)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Equal(mid, img(without, .5, false)) {
			t.Errorf("%s decoration had no effect", kind)
		}
	}
}
