// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import "testing"

func TestAttachmentCapacityReservesCompleteOverflowRows(t *testing.T) {
	for _, height := range []float32{176, 240, 320, 600} {
		for _, media := range []bool{false, true} {
			tiles, names, thumbnail := attachmentPreviewCapacity(480, height, 30, media)
			used := float32(44 + names*30)
			if tiles > 0 {
				used += thumbnail + 30
			}
			if tiles > 4 || names > 6 || used > height-90 {
				t.Fatalf("height=%v media=%v: %d tiles, %d names use %v", height, media, tiles, names, used)
			}
		}
	}
}
