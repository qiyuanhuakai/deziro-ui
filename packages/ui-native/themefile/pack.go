// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package themefile

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/desktop"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/strictjson"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/paint"
)

// Input holds bytes already selected by the author. Pack never opens paths.
type Input struct {
	ID, Path string
	Data     []byte
}

// Pack builds a portable archive, hashes every asset and reads the result
// back through the same bounded consumer before returning any bytes.
func Pack(doc Document, inputs []Input, geometry desktop.GeometryResolver) ([]byte, error) {
	return (Compiler{Geometry: geometry}).Pack(doc, inputs)
}

// Pack requires the same named sets and geometry as Read.
func (c Compiler) Pack(doc Document, inputs []Input) ([]byte, error) {
	if len(inputs) > MaxEntries-2 {
		return nil, fmt.Errorf("too many resources")
	}
	if err := strictjson.Check(doc.Native); err != nil {
		return nil, err
	}
	if err := strictjson.Check(doc.Recipe); err != nil {
		return nil, err
	}
	var recipe struct{ License string }
	if err := json.Unmarshal(doc.Recipe, &recipe); err != nil {
		return nil, err
	}
	var native struct{ Requires []string }
	if err := json.Unmarshal(doc.Native, &native); err != nil {
		return nil, err
	}
	m := Manifest{Format: "dezirotheme", Version: 1, ID: doc.ID, Author: doc.Author, License: recipe.License,
		Entry: "theme.json", Requires: append([]string{}, native.Requires...), Resources: []Asset{}}
	data, err := json.Marshal(doc)
	if err != nil || len(data) > MaxDocuments {
		return nil, fmt.Errorf("invalid or oversized theme entry")
	}
	total := len(data)
	for _, x := range inputs {
		total += len(x.Data)
		if !safeAsset(x.Path) || total > MaxExpanded {
			return nil, fmt.Errorf("invalid path or excessive asset size")
		}
		sum := sha256.Sum256(x.Data)
		typ := map[string]string{".svg": "image/svg+xml", ".png": "image/png", ".webp": "image/webp"}[path.Ext(x.Path)]
		m.Resources = append(m.Resources, Asset{ID: x.ID, Path: x.Path, Type: typ, Size: len(x.Data), SHA256: hex.EncodeToString(sum[:])})
	}
	info, err := json.Marshal(m)
	if err != nil || len(info)+len(data) > MaxDocuments || total+len(info) > MaxExpanded {
		return nil, fmt.Errorf("package size limit exceeded")
	}
	var buf bytes.Buffer
	archive := zip.NewWriter(&buf)
	put := func(name string, b []byte) error {
		w, e := archive.Create(name)
		if e != nil {
			return e
		}
		_, e = w.Write(b)
		return e
	}
	if err = put("manifest.json", info); err != nil {
		return nil, err
	}
	if err = put(m.Entry, data); err != nil {
		return nil, err
	}
	for _, x := range inputs {
		if err = put(x.Path, x.Data); err != nil {
			return nil, err
		}
	}
	if err = archive.Close(); err != nil {
		return nil, err
	}
	if _, err = c.Read(bytes.NewReader(buf.Bytes()), paint.Options{}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
