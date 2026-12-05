package controls

import "math"

// BoundMagnification clamps a numeric scale to the viewer control range.
// An absent or invalid scale uses actual size.
func BoundMagnification(scale float32) float32 {
	if scale == 0 || math.IsNaN(float64(scale)) || math.IsInf(float64(scale), 0) {
		return 1
	}
	return min(8, max(0.1, scale))
}
