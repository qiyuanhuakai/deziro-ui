// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"strings"
	"testing"
)

func TestItemCardRichTextRetainsLocalFormattingAndOneBoundedImage(t *testing.T) {
	var picture bytes.Buffer
	if err := png.Encode(&picture, image.NewRGBA(image.Rect(0, 0, 12, 8))); err != nil {
		t.Fatal(err)
	}
	embedded := `<img src="data:image/png;base64,` + base64.StdEncoding.EncodeToString(picture.Bytes()) + `" alt="Example image">`
	preview := ParseItemCardRichText(`<p><strong>Bold &amp; bright</strong> <em>italic</em></p>
<script>Script content</script><img src="https://example.invalid/ignored" alt="Remote image">` + embedded + embedded)
	if preview == nil {
		t.Fatal("the rich preview was empty")
	}
	shown := preview.text.String()
	if !strings.Contains(shown, "Bold & bright") || strings.Contains(shown, "Script content") || strings.Contains(shown, "Remote image") {
		t.Fatalf("unexpected preview text %q", shown)
	}
	bold, italic, images := false, false, 0
	for _, paragraph := range preview.text.Paragraphs() {
		for _, run := range paragraph.Runs {
			bold = bold || strings.Contains(run.Text, "Bold") && run.Attributes.Bold()
			italic = italic || strings.Contains(run.Text, "italic") && run.Attributes.Italic
			if run.Attributes.Attachment != nil && run.Attributes.Attachment.Image != nil {
				images++
			}
		}
	}
	if !bold || !italic || images != 1 {
		t.Fatalf("preview attributes: bold %t, italic %t, embedded images %d", bold, italic, images)
	}
	if ParseItemCardRichText(`<img src="https://example.invalid/picture" alt="Remote image">`) != nil {
		t.Fatal("remote-only HTML must fall back to the summary")
	}
}
