package uikit

import (
	"image"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestPreviewToolbarZoomOutUsesActualSizeBeforeImageLayout(t *testing.T) {
	const zoomOut = "Zoom out"
	bitmap := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 2000, 50)))
	var image PreviewImage
	tester := ui.NewTester(func() {
		(Kit{}).PreviewToolbar(ui.Current(), PreviewToolbarOptions{
			Title: "Content preview", Pinned: true, Image: &image,
			ImageLabels: ImageZoomLabels{Out: zoomOut, In: "Zoom in", Fit: "Fit image", FitLabel: "Fit", Actual: "Actual size"},
		})
	}, 560, 100)
	if err := tester.Click(zoomOut); err != nil {
		t.Fatal(err)
	}
	if scale, fitted := image.Zoom(); scale != 0.8 || fitted {
		t.Fatalf("after zooming out: scale = %g, fitted = %t", scale, fitted)
	}

	image.SetZoom(0)
	// A 2,000-pixel panorama fitted to 100 DIPs is below the manual minimum.
	viewport := ui.NewTester(func() { image.Draw(ui.Current(), bitmap, "Panorama") }, 100, 60)
	viewport.Image()
	tester.Image()
	if err := tester.Click(zoomOut); err != nil {
		t.Fatal(err)
	}
	if scale, fitted := image.Zoom(); scale != 0.05 || !fitted {
		t.Fatalf("below the minimum: scale = %g, fitted = %t", scale, fitted)
	}
}

func TestViewerToolbarAcceptsIndependentActionsAndControlledZoom(t *testing.T) {
	zoom := ui.NewSignal(float32(0))
	ink := ui.NewSignal(60.0)
	var toggles int
	draw := func() {
		(Kit{}).ViewerToolbar(ui.Current(), ViewerToolbarOptions{
			Title: "Blueprint", OpacityLabel: "Ink density", Opacity: ink,
			Actions: []ViewerToolbarAction{
				{Label: "Show grid", Run: func() { toggles++ }},
				{Label: "Save drawing", Disabled: true, Run: func() { t.Error("disabled action ran") }},
			},
			Zoom: &ViewerMagnification{
				Labels: ImageZoomLabels{Out: "Reduce", In: "Enlarge", Fit: "Fit drawing", FitLabel: "Fit", Actual: "Actual drawing size"},
				Scale:  zoom.Get, Fit: func() bool { return zoom.Get() == 0 }, Change: zoom.Set,
			},
		})
	}
	for _, width := range []float32{560, 340} {
		viewer := ui.NewTester(draw, width, 130)
		if _, ok := viewer.AccessByRole(ui.RoleToolbar, "Blueprint"); !ok {
			t.Fatal("viewer toolbar has no accessible name")
		}
		if err := viewer.Click("Show grid"); err != nil {
			t.Fatal(err)
		}
		if err := viewer.Click("Enlarge"); err != nil || zoom.Peek() != 1.25 {
			t.Fatalf("enlarge: scale %v, error %v", zoom.Peek(), err)
		}
		if err := viewer.Click("Fit drawing"); err != nil || zoom.Peek() != 0 {
			t.Fatalf("fit: scale %v, error %v", zoom.Peek(), err)
		}
	}
	if toggles != 2 {
		t.Fatalf("show grid ran %d times", toggles)
	}
}
