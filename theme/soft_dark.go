package theme

import "image/color"

// SoftDark retourne la palette de NeoRounded en version douce et arrondie, pour le mobile.
func SoftDark() Theme {
	return Theme{
		Colors: Colors{
			Background:  color.NRGBA{R: 13, G: 17, B: 28, A: 255},
			Surface:     color.NRGBA{R: 21, G: 28, B: 43, A: 255},
			SurfaceAlt:  color.NRGBA{R: 29, G: 39, B: 58, A: 255},
			Foreground:  color.NRGBA{R: 241, G: 243, B: 245, A: 255},
			Muted:       color.NRGBA{R: 107, G: 119, B: 137, A: 255},
			Border:      color.NRGBA{R: 52, G: 66, B: 94, A: 255},
			Primary:     color.NRGBA{R: 47, G: 111, B: 159, A: 255},
			OnPrimary:   color.NRGBA{R: 255, G: 255, B: 255, A: 255},
			Secondary:   color.NRGBA{R: 120, G: 199, B: 232, A: 255},
			OnSecondary: color.NRGBA{R: 13, G: 17, B: 28, A: 255},
			Danger:      color.NRGBA{R: 217, G: 74, B: 91, A: 255},
			OnDanger:    color.NRGBA{R: 13, G: 17, B: 28, A: 255},
			Success:     color.NRGBA{R: 94, G: 184, B: 126, A: 255},
			OnSuccess:   color.NRGBA{R: 13, G: 17, B: 28, A: 255},
			Warning:     color.NRGBA{R: 224, G: 170, B: 72, A: 255},
			OnWarning:   color.NRGBA{R: 13, G: 17, B: 28, A: 255},
		},
		Shape: Shape{
			Radius:      12,
			BorderWidth: 1,
			Press:       PressTint,
		},
		Spacing:    Spacing{XS: 4, SM: 8, MD: 12, LG: 16, XL: 24},
		Typography: Typography{FontSize: 16},
	}
}
