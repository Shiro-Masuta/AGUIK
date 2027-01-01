package theme

import (
	"math"
	"testing"
)

func relativeLuminance(red, green, blue uint8) float64 {
	linearize := func(component uint8) float64 {
		value := float64(component) / 255
		if value <= 0.04045 {
			return value / 12.92
		}
		return math.Pow((value+0.055)/1.055, 2.4)
	}
	return 0.2126*linearize(red) + 0.7152*linearize(green) + 0.0722*linearize(blue)
}

func TestNeoRoundedSemanticForegroundContrast(t *testing.T) {
	th := NeoRounded()
	pairs := []struct {
		name string
		fg   [3]uint8
		bg   [3]uint8
	}{
		{"primary", [3]uint8{th.Colors.OnPrimary.R, th.Colors.OnPrimary.G, th.Colors.OnPrimary.B}, [3]uint8{th.Colors.Primary.R, th.Colors.Primary.G, th.Colors.Primary.B}},
		{"secondary", [3]uint8{th.Colors.OnSecondary.R, th.Colors.OnSecondary.G, th.Colors.OnSecondary.B}, [3]uint8{th.Colors.Secondary.R, th.Colors.Secondary.G, th.Colors.Secondary.B}},
		{"success", [3]uint8{th.Colors.OnSuccess.R, th.Colors.OnSuccess.G, th.Colors.OnSuccess.B}, [3]uint8{th.Colors.Success.R, th.Colors.Success.G, th.Colors.Success.B}},
		{"warning", [3]uint8{th.Colors.OnWarning.R, th.Colors.OnWarning.G, th.Colors.OnWarning.B}, [3]uint8{th.Colors.Warning.R, th.Colors.Warning.G, th.Colors.Warning.B}},
		{"danger", [3]uint8{th.Colors.OnDanger.R, th.Colors.OnDanger.G, th.Colors.OnDanger.B}, [3]uint8{th.Colors.Danger.R, th.Colors.Danger.G, th.Colors.Danger.B}},
	}

	for _, pair := range pairs {
		t.Run(pair.name, func(t *testing.T) {
			fg := relativeLuminance(pair.fg[0], pair.fg[1], pair.fg[2])
			bg := relativeLuminance(pair.bg[0], pair.bg[1], pair.bg[2])
			if fg < bg {
				fg, bg = bg, fg
			}
			contrast := (fg + 0.05) / (bg + 0.05)
			if contrast < 4.5 {
				t.Fatalf("contrast = %.2f:1, want at least 4.5:1", contrast)
			}
		})
	}
}
