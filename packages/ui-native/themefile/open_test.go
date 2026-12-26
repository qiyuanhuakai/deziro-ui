// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package themefile_test

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"io/fs"
	"strings"
	"testing"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themefile"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themes"
)

const mark = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="M 0 0 L 24 12 L 0 24 Z"/></svg>`

func sample(t *testing.T) (themefile.Document, []themefile.Input) {
	t.Helper()
	recipe, err := themes.Read("macos")
	if err != nil {
		t.Fatal(err)
	}
	d := themefile.Document{Format: "deziro-native-theme", Version: 3, ID: "blue", Name: "蓝色", Author: "Example", Recipe: recipe, Native: json.RawMessage(`{
 "material":"blur","requires":["assets"],
 "layers":[{"target":"card","paint":{"type":"texture","asset":"tile"}},
 {"target":"card","state":"hover","paint":{"type":"icon","asset":"tip","color":"accent","x":0.4,"y":0.5,"size":12}}]}`)}
	im := image.NewRGBA(image.Rect(0, 0, 2, 2))
	im.Set(0, 0, color.White)
	var tile bytes.Buffer
	if err = png.Encode(&tile, im); err != nil {
		t.Fatal(err)
	}
	return d, []themefile.Input{{ID: "tip", Path: "assets/icons/tip.svg", Data: []byte(mark)}, {ID: "tile", Path: "assets/tile.png", Data: tile.Bytes()}}
}

func TestOfflineRoundTrip(t *testing.T) {
	d, in := sample(t)
	data, err := themefile.Pack(d, in, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := themefile.Read(bytes.NewReader(data), nil)
	if err != nil || got.Skin.Material() != "blur" || got.Theme.Name != d.Name || got.Manifest.Resources[1].Path != "assets/tile.png" || len(got.Manifest.Requires) != 1 {
		t.Fatalf("incorrect document: %v", err)
	}
	again, err := themefile.Pack(got.Theme, in, nil)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatalf("non-reproducible archive: %v", err)
	}
	if _, err = themefile.Pack(d, in[1:], nil); err == nil || !strings.Contains(err.Error(), "tip") {
		t.Fatalf("missing icon: %v", err)
	}
}

type member struct {
	name string
	data []byte
	mode fs.FileMode
}

func compress(t *testing.T, entries []member) []byte {
	t.Helper()
	var data bytes.Buffer
	w := zip.NewWriter(&data)
	for _, m := range entries {
		h := &zip.FileHeader{Name: m.name, Method: zip.Deflate}
		h.SetMode(m.mode)
		f, e := w.CreateHeader(h)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = f.Write(m.data); e != nil {
			t.Fatal(e)
		}
	}
	if e := w.Close(); e != nil {
		t.Fatal(e)
	}
	return data.Bytes()
}

func files(t *testing.T) []member {
	t.Helper()
	d, in := sample(t)
	raw, err := themefile.Pack(d, in, nil)
	if err != nil {
		t.Fatal(err)
	}
	r, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatal(err)
	}
	var items []member
	for _, f := range r.File {
		rd, e := f.Open()
		if e != nil {
			t.Fatal(e)
		}
		b, e := io.ReadAll(rd)
		rd.Close()
		if e != nil {
			t.Fatal(e)
		}
		items = append(items, member{f.Name, b, 0600})
	}
	return items
}

func open(t *testing.T, entries []member) error {
	t.Helper()
	_, e := themefile.Read(bytes.NewReader(compress(t, entries)), nil)
	return e
}

func TestArchiveLimitsAndAmbiguity(t *testing.T) {
	originals := files(t)
	for _, name := range []string{"manifest.json", "assets/tile.png", "assets/a/../tile.png", "assets/../file.svg", "assets/nul.svg", "assets/COM1.png", "assets\\tile.png", "assets/.svg", "assets/tilE.png", "assets/tile.png:stream", "assets/unlisted.svg", "c:/tile.png", "//etc/file", "/absolute", "layout.json", "second.zip", "assets/sub.zip"} {
		if err := open(t, append(originals, member{name, []byte("x"), 0600})); err == nil {
			t.Errorf("accepted %q", name)
		}
	}
	for _, mode := range []fs.FileMode{fs.ModeSymlink, fs.ModeDevice, fs.ModeNamedPipe, fs.ModeDir} {
		input := append([]member(nil), originals...)
		input[2].mode = mode
		if err := open(t, input); err == nil {
			t.Errorf("accepted %v", mode)
		}
	}
	for _, example := range []struct {
		i             int
		find, replace string
	}{
		{0, `"format":`, `"format":"extra","format":`},
		{0, `"id":`, `"ID":"alias","id":`},
		{0, "theme.json", "../theme.json"},
		{0, "dezirotheme", "dzctheme"},
		{0, `"assets"`, `"network"`},
		{0, `"tile"`, `"tip"`},
		{0, `"image/png"`, `"image/webp"`},
		{0, `"license":"`, `"license":"fake-`},
		{1, `"blue"`, `"purple"`},
		{1, `"material"`, `"Material"`},
		{1, `"texture"`, `"remote"`},
		{1, `"asset":"tile"`, `"asset":"tip"`},
		{2, "24 12", "24 13"},
	} {
		changed := append([]member(nil), originals...)
		source := changed[example.i].data
		altered := bytes.Replace(source, []byte(example.find), []byte(example.replace), 1)
		if bytes.Equal(source, altered) {
			t.Fatalf("invalid test %v", example)
		}
		changed[example.i].data = altered
		if err := open(t, changed); err == nil {
			t.Errorf("accepted %s", example.replace)
		}
	}
	data := compress(t, originals)
	for _, bad := range [][]byte{nil, []byte("text"), data[:len(data)-2], append(data, make([]byte, themefile.MaxFile)...)} {
		if _, err := themefile.Read(bytes.NewReader(bad), nil); err == nil {
			t.Errorf("accepted %d malformed bytes", len(bad))
		}
	}
}

func TestExactBudgetsAndSplitFields(t *testing.T) {
	parts := files(t)
	pad := themefile.MaxDocuments - len(parts[0].data) - len(parts[1].data)
	parts[1].data = append(parts[1].data, bytes.Repeat([]byte(" "), pad)...)
	if err := open(t, parts); err != nil {
		t.Fatal(err)
	}
	parts[1].data = append(parts[1].data, ' ')
	if err := open(t, parts); err == nil {
		t.Fatal("excess JSON")
	}
	d, in := sample(t)
	for i := len(in); i < themefile.MaxEntries-2; i++ {
		in = append(in, themefile.Input{ID: fmt.Sprintf("a%d", i), Path: fmt.Sprintf("assets/a%d.svg", i), Data: []byte(mark)})
	}
	if _, e := themefile.Pack(d, in, nil); e != nil {
		t.Fatal(e)
	}
	if _, e := themefile.Pack(d, append(in, themefile.Input{ID: "extra", Path: "assets/extra.svg", Data: []byte(mark)}), nil); e == nil {
		t.Fatal("extra entry")
	}
	parts = files(t)
	parts[0].data = bytes.Replace(parts[0].data, []byte("{"), []byte(`{"components":"components.json",`), 1)
	parts = append(parts, member{"components.json", []byte(`{"controls":{"tabs":"line"}}`), 0600})
	if err := open(t, parts); err != nil {
		t.Fatal(err)
	}
	for _, example := range []string{`{"layers":[]}`, `{"controls":{"tabs":"line"},"controls":{}}`, `{"material":"opaque"}`, `{"action":"delete"}`} {
		parts[len(parts)-1].data = []byte(example)
		if err := open(t, parts); err == nil {
			t.Errorf("accepted %q", example)
		}
	}
}

func TestStaticResourcesOnly(t *testing.T) {
	d, in := sample(t)
	for _, repl := range []string{`<a href="x">`, `<script/>`, `<path style=""/>`, `<image href="file:///logo.png"/>`, `<defs/>`, `<!--ignored-->`, `<path d="M 0 0 L 1 1 Z"/>`, `<path d="M 0 0 L NaN 12 L 1 0 Z"/>`} {
		in[0].Data = []byte(strings.Replace(mark, "<path", repl+"<path", 1))
		if _, e := themefile.Pack(d, in, nil); e == nil {
			t.Errorf("accepted %q", repl)
		}
	}
	for _, repl := range []string{"url(https://example.com)", "url(#a)", "var(--x)", "&amp;", "red"} {
		in[0].Data = []byte(strings.Replace(mark, "currentColor", repl, 1))
		if _, e := themefile.Pack(d, in, nil); e == nil {
			t.Errorf("accepted %q", repl)
		}
	}
	in[0].Data = []byte(mark)
	in[1].Data = []byte(mark)
	if _, e := themefile.Pack(d, in, nil); e == nil {
		t.Fatal("PNG with SVG payload")
	}
	var buf bytes.Buffer
	for _, width := range []int{themefile.MaxSide, themefile.MaxSide + 1} {
		buf.Reset()
		if err := png.Encode(&buf, image.NewGray(image.Rect(0, 0, width, 1))); err != nil {
			t.Fatal(err)
		}
		in[1].Data = buf.Bytes()
		if _, err := themefile.Pack(d, in, nil); (err == nil) != (width == themefile.MaxSide) {
			t.Errorf("width %d: %v", width, err)
		}
	}
}
