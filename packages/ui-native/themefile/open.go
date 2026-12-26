// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package themefile

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/desktop"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/strictjson"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/paint"
)

// Package and theme versions evolve independently. A portable package
// intentionally contains no application window or action layout.
type Manifest struct {
	Format     string   `json:"format"`
	Version    int      `json:"version"`
	ID         string   `json:"id"`
	Entry      string   `json:"entry"`
	Author     string   `json:"author"`
	License    string   `json:"license"`
	Requires   []string `json:"requires"`
	Components string   `json:"components,omitempty"`
	Resources  []Asset  `json:"resources"`
}

type Document struct {
	Format      string          `json:"format"`
	Version     int             `json:"version"`
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Author      string          `json:"author"`
	Source      string          `json:"source,omitempty"`
	Notices     []string        `json:"notices,omitempty"`
	Recipe      json.RawMessage `json:"recipe"`
	Native      json.RawMessage `json:"native"`
}

// Compiler lets an application opt into additional named geometry and
// typed control sets without linking preset artwork into the core renderer.
// The zero value supports independent designs and the original control sets.
type Compiler struct {
	Geometry desktop.GeometryResolver
	Controls desktop.ControlResolver
}

type Package struct {
	Manifest Manifest
	Theme    Document
	Recipe   controls.CompiledTheme
	Skin     desktop.Skin
}

var themeID = regexp.MustCompile("^[a-z0-9]+(-[a-z0-9]+)*$")

func label(value string, limit int) bool {
	return strings.TrimSpace(value) != "" && utf8.RuneCountInString(value) <= limit && strings.IndexFunc(value, unicode.IsControl) < 0
}

// Read consumes exactly one ZIP in memory. No filename ever becomes a host
// file name and no renderer is invoked until the full package passes.
func Read(input io.Reader, geometry desktop.GeometryResolver) (Package, error) {
	return ReadWithOptions(input, geometry, paint.Options{})
}

// ReadWithOptions supplies a local clock and accessibility preferences. The
// asset resolver is always replaced with this package's private resources.
func ReadWithOptions(input io.Reader, geometry desktop.GeometryResolver, opts paint.Options) (Package, error) {
	return (Compiler{Geometry: geometry}).Read(input, opts)
}

// Read validates an archive and resolves its typed controls. No external asset resolver is used.
func (c Compiler) Read(input io.Reader, opts paint.Options) (Package, error) {
	compressed, err := io.ReadAll(io.LimitReader(input, MaxFile+1))
	if err != nil {
		return Package{}, err
	}
	if len(compressed) > MaxFile || !bytes.HasPrefix(compressed, []byte("PK\x03\x04")) {
		return Package{}, fmt.Errorf("expected a ZIP up to 8 MiB")
	}
	z, err := zip.NewReader(bytes.NewReader(compressed), int64(len(compressed)))
	if err != nil {
		return Package{}, err
	}
	if len(z.File) > MaxEntries {
		return Package{}, fmt.Errorf("more than %d files", MaxEntries)
	}
	members := make(map[string]*zip.File)
	var total, descriptions uint64
	for _, f := range z.File {
		name := f.Name
		if f.Flags&1 != 0 || f.NonUTF8 || !f.Mode().IsRegular() || members[name] != nil || f.Method != zip.Store && f.Method != zip.Deflate {
			return Package{}, fmt.Errorf("unexpected or duplicate ZIP entry %q", name)
		}
		if f.UncompressedSize64 > MaxExpanded-total {
			return Package{}, fmt.Errorf("expanded data exceeds 32 MiB")
		}
		total += f.UncompressedSize64
		switch name {
		case "manifest.json", "theme.json", "components.json":
			descriptions += f.UncompressedSize64
		default:
			if !safeAsset(name) {
				return Package{}, fmt.Errorf("unsafe or unsupported path %q", name)
			}
		}
		if descriptions > MaxDocuments {
			return Package{}, fmt.Errorf("descriptions exceed 256 KiB")
		}
		members[name] = f
	}
	get := func(name string) ([]byte, error) {
		f := members[name]
		if f == nil {
			return nil, fmt.Errorf("missing or reused file %q", name)
		}
		delete(members, name)
		reader, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer reader.Close()
		data, err := io.ReadAll(io.LimitReader(reader, int64(f.UncompressedSize64)+1))
		if err != nil || uint64(len(data)) != f.UncompressedSize64 {
			return nil, fmt.Errorf("bad size or CRC for %q", name)
		}
		return data, nil
	}
	manifest, err := get("manifest.json")
	if err != nil {
		return Package{}, err
	}
	var m Manifest
	if err = strictjson.Decode(manifest, &m); err != nil {
		return Package{}, fmt.Errorf("manifest.json: %w", err)
	}
	if m.Format != "dezirotheme" || m.Version != 1 || m.Entry != "theme.json" || len(m.ID) > 48 || !themeID.MatchString(m.ID) ||
		m.Requires == nil || m.Resources == nil || m.Components != "" && m.Components != "components.json" ||
		!label(m.Author, 80) || !label(m.License, 256) {
		return Package{}, fmt.Errorf("invalid manifest identity, entry point or version")
	}
	if err = desktop.CheckCapabilities(m.Requires); err != nil {
		return Package{}, err
	}
	entry, err := get(m.Entry)
	if err != nil {
		return Package{}, err
	}
	var doc Document
	if err = strictjson.Decode(entry, &doc); err != nil {
		return Package{}, fmt.Errorf("theme.json: %w", err)
	}
	if doc.Format != "deziro-native-theme" || doc.Version != 3 || doc.ID != m.ID || doc.Author != m.Author ||
		!label(doc.Name, 80) || doc.Description != "" && !label(doc.Description, 240) || doc.Source != "" && !label(doc.Source, 1024) || len(doc.Notices) > 32 {
		return Package{}, fmt.Errorf("theme.json: invalid identity or version")
	}
	for _, notice := range doc.Notices {
		if len(notice) > 4096 {
			return Package{}, fmt.Errorf("notice too long")
		}
	}
	var meta struct{ License string }
	if err = json.Unmarshal(doc.Recipe, &meta); err != nil || meta.License != m.License {
		return Package{}, fmt.Errorf("recipe.license differs from manifest")
	}
	recipe, err := controls.ReadCompiledTheme(bytes.NewReader(doc.Recipe))
	if err != nil {
		return Package{}, fmt.Errorf("theme.json recipe: %w", err)
	}
	if m.Components != "" {
		separate, err := get(m.Components)
		if err != nil {
			return Package{}, err
		}
		var fields, parts map[string]json.RawMessage
		if err = strictjson.Decode(doc.Native, &fields); err != nil {
			return Package{}, fmt.Errorf("native: %w", err)
		}
		if err = strictjson.Decode(separate, &parts); err != nil {
			return Package{}, fmt.Errorf("components.json: %w", err)
		}
		for k, v := range parts {
			if fields[k] != nil || k != "controls" && k != "layers" && k != "typography" {
				return Package{}, fmt.Errorf("components.json: unexpected or repeated field %q", k)
			}
			fields[k] = v
		}
		doc.Native, err = json.Marshal(fields)
		if err != nil {
			return Package{}, err
		}
	}
	blobs := make(map[string][]byte)
	for i, a := range m.Resources {
		if !a.valid() {
			return Package{}, fmt.Errorf("resources[%d] invalid", i)
		}
		blobs[a.Path], err = get(a.Path)
		if err != nil {
			return Package{}, err
		}
	}
	if len(members) > 0 {
		return Package{}, fmt.Errorf("undeclared ZIP member")
	}
	resources, err := VerifyAssets(m.Resources, blobs)
	if err != nil {
		return Package{}, err
	}
	opts.Resolve = resources.Resolve
	skin, err := desktop.CompileSkinWithSets(recipe, doc.Native, c.Geometry, c.Controls, opts)
	if err != nil {
		return Package{}, fmt.Errorf("native: %w", err)
	}
	return Package{Manifest: m, Theme: doc, Recipe: recipe, Skin: skin}, nil
}
