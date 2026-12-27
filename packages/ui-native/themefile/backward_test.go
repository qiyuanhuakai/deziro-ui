// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package themefile_test

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"testing"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themefile"
)

// Exported by the released v0.9.1 module with GOWORK=off. See testdata/README.md.
//
//go:embed testdata/cove-0.9.1.dezirotheme
var legacyCove []byte

func TestReadPublished091Archive(t *testing.T) {
	if got := fmt.Sprintf("%x", sha256.Sum256(legacyCove)); got != "b4f5ce98a21981eac9b4bfe94102ac29c4e9be62eff072615d31512b4a5dd060" {
		t.Fatal("historical fixture changed", got)
	}
	pkg, err := themefile.Read(bytes.NewReader(legacyCove), nil)
	if err != nil {
		t.Fatal(err)
	}
	if pkg.Manifest.ID != "reader-091" || pkg.Theme.Name != "Cove 0.9.1" || pkg.Skin.Material() != "blur" {
		t.Fatalf("lost metadata: %v", pkg.Manifest)
	}
	for _, mode := range []string{"light", "dark"} {
		kit, err := pkg.Skin.Kit(mode)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := kit.PaletteColor("accent"); !ok {
			t.Fatal("lost", mode, "palette")
		}
	}
	data, err := themefile.Pack(pkg.Theme, nil, nil)
	if err != nil || !bytes.Equal(legacyCove, data) {
		t.Fatalf("lost existing package content, %v", err)
	}
}
