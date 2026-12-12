package uikit

import (
	"strings"
	"testing"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

func TestAttachmentNamesAndIconsStayBoundedAndLocal(t *testing.T) {
	rows := ParsePreviewAttachments(`<figure><figcaption>paper &amp; notes.pdf</figcaption></figure><figure><figcaption>table.xlsx</figcaption></figure>`, "")
	if len(rows) != 2 || rows[0].Name != "paper & notes.pdf" || patterns.AttachmentKind(rows[0].Name) != "document" || patterns.AttachmentKind(rows[1].Name) != "spreadsheet" {
		t.Fatal(rows)
	}
	for _, source := range []string{`<img src="https://example.invalid/x">`, `<figure><img src="file:///private"><figcaption>private</figcaption></figure>`} {
		fallback := ParsePreviewAttachments(source, "fallback.zip")
		if len(fallback) != 1 || fallback[0].Name != "fallback.zip" || fallback[0].Bitmap != nil {
			t.Fatal(fallback)
		}
	}
	if len(ParsePreviewAttachments("", strings.Repeat("name.txt\n", 300))) != 256 {
		t.Fatal("unbounded attachment list")
	}
}
