// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

// Package themefile opens versioned, offline .dezirotheme files. It does not
// unpack to disk, resolve URLs, or grant the artwork access to its host.
package themefile

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"image"
	_ "image/png"
	"io"
	"path"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/paint"
	_ "golang.org/x/image/webp"
)

const (
	MaxFile      = 8 << 20
	MaxExpanded  = 32 << 20
	MaxDocuments = 256 << 10
	MaxEntries   = 128
	MaxSide      = 4096
	MaxPixels    = 16 << 20
	MaxSVG       = 64 << 10
)

type Asset struct {
	ID     string `json:"id"`
	Path   string `json:"path"`
	Type   string `json:"type"`
	Size   int    `json:"size"`
	SHA256 string `json:"sha256"`
}

var idPattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,63}$`)
var assetPath = regexp.MustCompile(`^assets/([a-z0-9_-]+/)*[a-z0-9_-]+\.(svg|png|webp)$`)
var device = regexp.MustCompile(`^(con|prn|aux|nul|com[0-9]|lpt[0-9])$`)

func safeAsset(name string) bool {
	if name == "preview.webp" {
		return true
	}
	if len(name) > 192 || !assetPath.MatchString(name) {
		return false
	}
	for _, v := range strings.Split(name, "/") {
		if device.MatchString(strings.Split(v, ".")[0]) {
			return false
		}
	}
	return true
}

func (a Asset) valid() bool {
	return idPattern.MatchString(a.ID) && safeAsset(a.Path) && a.Size > 0 && a.Size <= MaxExpanded && len(a.SHA256) == 64 &&
		a.Type != "" && a.Type == map[string]string{".svg": "image/svg+xml", ".png": "image/png", ".webp": "image/webp"}[path.Ext(a.Path)]
}

// The static SVG profile permits a single root and only local paths.
// No definitions, transforms, CSS, URL references, metadata or scripts.
var pigment = regexp.MustCompile(`^(currentColor|#[0-9a-fA-F]{6})$`)

func staticSVG(data []byte) error {
	if len(data) > MaxSVG || bytes.ContainsAny(data, "&!?") {
		return fmt.Errorf("SVG must be a static path document of at most 64 KiB")
	}
	d := xml.NewDecoder(bytes.NewReader(data))
	const ns = "http://www.w3.org/2000/svg"
	depth, shapes, commands := 0, 0, 0
	started := false
	number := func(s string) (float64, error) {
		n, err := strconv.ParseFloat(s, 64)
		if err != nil || !(n >= 0 && n <= MaxSide) {
			return 0, fmt.Errorf("invalid SVG coordinate")
		}
		return n, nil
	}
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		switch el := tok.(type) {
		case xml.StartElement:
			if el.Name.Space != ns || depth > 1 {
				return fmt.Errorf("unsupported SVG structure")
			}
			only := map[string]string{}
			for _, a := range el.Attr {
				if _, ok := only[a.Name.Local]; ok || a.Name.Space != "" || a.Value == "" {
					return fmt.Errorf("unexpected SVG attribute")
				}
				only[a.Name.Local] = a.Value
			}
			if depth == 0 {
				if started || el.Name.Local != "svg" || len(only) != 2 || only["xmlns"] != ns {
					return fmt.Errorf("expected one SVG root with xmlns and viewBox")
				}
				started = true
				box := strings.Fields(only["viewBox"])
				if len(box) != 4 || box[0] != "0" || box[1] != "0" {
					return fmt.Errorf("SVG viewBox must start at 0 0")
				}
				for _, v := range box[2:] {
					if side, e := number(v); e != nil || side < 1 {
						return fmt.Errorf("invalid SVG dimensions")
					}
				}
			} else {
				if el.Name.Local != "path" || len(only) > 2 || only["d"] == "" || len(only) == 2 && !pigment.MatchString(only["fill"]) {
					return fmt.Errorf("only path d and optional static fill are allowed")
				}
				items := strings.Fields(only["d"])
				if len(items) < 10 || items[0] != "M" || items[len(items)-1] != "Z" {
					return fmt.Errorf("SVG paths must be closed, spaced M L/Q/C Z")
				}
				for i := 0; i < len(items); {
					op := items[i]
					arity, ok := map[string]int{"M": 2, "L": 2, "Q": 4, "C": 6, "Z": 0}[op]
					commands++
					if !ok || commands > paint.MaxSegments || i+arity >= len(items) || (op == "M") != (i == 0) || (op == "Z") != (i == len(items)-1) {
						return fmt.Errorf("invalid SVG command or path budget")
					}
					for _, v := range items[i+1 : i+1+arity] {
						if _, err := number(v); err != nil {
							return err
						}
					}
					i += arity + 1
				}
				shapes++
			}
			depth++
		case xml.EndElement:
			depth--
		case xml.CharData:
			if len(bytes.TrimSpace(el)) > 0 {
				return fmt.Errorf("SVG text is not supported")
			}
		default:
			return fmt.Errorf("unsupported SVG node")
		}
	}
	if depth != 0 || shapes == 0 {
		return fmt.Errorf("missing static paths")
	}
	return nil
}

// Resources validates all bytes at the trust boundary. A texture is promoted
// to a shared MyGo bitmap only once on first reference. There is no global
// skin registry: dropping the package and last surface releases its cache.
type Resources struct {
	byID map[string]func() (paint.Resource, error)
}

func (r *Resources) Resolve(id string) (paint.Resource, error) {
	if r != nil {
		if get := r.byID[id]; get != nil {
			return get()
		}
	}
	return paint.Resource{}, fmt.Errorf("no declared asset %q", id)
}

// VerifyAssets also lets a host reuse the same validation after transferring
// a manifest and raw asset blobs over an authenticated local connection.
func VerifyAssets(list []Asset, files map[string][]byte) (*Resources, error) {
	if len(list) != len(files) || len(list) > MaxEntries-2 {
		return nil, fmt.Errorf("wrong number of resources")
	}
	r := &Resources{byID: make(map[string]func() (paint.Resource, error))}
	names := make(map[string]bool)
	pixels, total := 0, 0
	for i, a := range list {
		data := files[a.Path]
		total += len(data)
		if !a.valid() || names[a.Path] || r.byID[a.ID] != nil || len(data) != a.Size || total > MaxExpanded {
			return nil, fmt.Errorf("resources[%d]: invalid resource identity, size or path", i)
		}
		names[a.Path] = true
		sum := sha256.Sum256(data)
		if a.SHA256 != hex.EncodeToString(sum[:]) {
			return nil, fmt.Errorf("resources[%d].sha256 mismatch", i)
		}
		if a.Type == "image/svg+xml" {
			if err := staticSVG(data); err != nil {
				return nil, fmt.Errorf("resources[%d] SVG: %w", i, err)
			}
			icon, err := ui.ParseSVG(data)
			if err != nil {
				return nil, fmt.Errorf("resources[%d]: %w", i, err)
			}
			r.byID[a.ID] = func() (paint.Resource, error) { return paint.Resource{Icon: icon}, nil }
			continue
		}
		cfg, format, e := image.DecodeConfig(bytes.NewReader(data))
		if e != nil || "image/"+format != a.Type || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > MaxSide || cfg.Height > MaxSide {
			return nil, fmt.Errorf("resources[%d] invalid image header, type or dimensions", i)
		}
		pixels += cfg.Width * cfg.Height
		if pixels > MaxPixels {
			return nil, fmt.Errorf("combined image pixel budget exceeded")
		}
		decoded, _, e := image.Decode(bytes.NewReader(data))
		if e != nil || decoded.Bounds().Dx() != cfg.Width || decoded.Bounds().Dy() != cfg.Height {
			return nil, fmt.Errorf("resources[%d] corrupt image payload", i)
		}
		r.byID[a.ID] = sync.OnceValues(func() (paint.Resource, error) {
			return paint.Resource{Bitmap: ui.NewBitmap(decoded)}, nil
		})
	}
	return r, nil
}
