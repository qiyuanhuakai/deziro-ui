// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktopstyle

import (
	"fmt"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themecontract"
	"slices"
)

// Environment describes one window. Image means an already authorised
// application image, never a readback of the user's screen.
type Environment struct {
	Mica, Acrylic, LiquidGlass, Blur bool
	Image, ImageBlur, Tint           bool
	ReduceTransparency, HighContrast bool
}

// MaterialReport distinguishes system material, an approximation over a
// local image, an explicit tint, and an opaque fallback.
type MaterialReport struct {
	Requested string   `json:"requested"`
	Effective string   `json:"effective"`
	Status    string   `json:"status"`
	Reason    string   `json:"reason,omitempty"`
	Fallback  [4]uint8 `json:"fallback"`
}

// Capabilities returns a new slice. Compositor support is resolved separately
// per window by ResolveMaterial, never assumed from the operating system.
func Capabilities() []string {
	return themecontract.Capabilities()
}

func CheckCapabilities(required []string) error {
	names := Capabilities()
	seen := map[string]bool{}
	for i, name := range required {
		if seen[name] || !slices.Contains(names, name) {
			return fmt.Errorf("requires[%d]: unsupported or duplicate capability %q", i, name)
		}
		seen[name] = true
	}
	return nil
}

func (s Skin) ResolveMaterial(mode string, env Environment) (MaterialReport, error) {
	w, err := s.Window(mode, false)
	if err != nil {
		return MaterialReport{}, err
	}
	m := MaterialReport{Requested: s.material, Effective: s.material, Status: "supported", Fallback: w.Fill}
	m.Fallback[3] = 255
	if s.material == "opaque" {
		return m, nil
	}
	if env.ReduceTransparency || env.HighContrast {
		m.Effective, m.Status, m.Reason = "opaque", "fallback", "accessibility"
		return m, nil
	}
	if s.material == "liquid-glass" && env.Image && env.ImageBlur {
		m.Effective = "mygo-glass"
		return m, nil
	}
	if env.Image && env.ImageBlur {
		m.Effective = "image-blur"
		if s.material != "blur" {
			m.Status, m.Reason = "approximate", "image-background"
		}
		return m, nil
	}
	if !env.Image && ((s.material == "mica" && env.Mica) || (s.material == "acrylic" && env.Acrylic) || (s.material == "liquid-glass" && env.LiquidGlass) || (s.material == "blur" && env.Blur)) {
		return m, nil
	}
	m.Reason = "material-unavailable"
	if env.Image {
		m.Reason = "image-blur-unavailable"
	}
	if env.Tint {
		m.Effective, m.Status = "tint", "approximate"
	} else {
		m.Effective, m.Status = "opaque", "fallback"
	}
	return m, nil
}
