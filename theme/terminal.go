package theme

import "image/color"

// Terminal retourne un style console : noir, vert, angles droits, sans ombre.
func Terminal() Theme {
	return Theme{
		Colors: Colors{
			Background:  color.NRGBA{R: 5, G: 8, B: 5, A: 255},
			Surface:     color.NRGBA{R: 10, G: 16, B: 10, A: 255},
			SurfaceAlt:  color.NRGBA{R: 18, G: 28, B: 18, A: 255},
			Foreground:  color.NRGBA{R: 200, G: 247, B: 197, A: 255},
			Muted:       color.NRGBA{R: 78, G: 107, B: 78, A: 255},
			Border:      color.NRGBA{R: 47, G: 107, B: 58, A: 255},
			Primary:     color.NRGBA{R: 31, G: 111, B: 52, A: 255},
			OnPrimary:   color.NRGBA{R: 240, G: 255, B: 240, A: 255},
			Secondary:   color.NRGBA{R: 124, G: 227, B: 139, A: 255},
			OnSecondary: color.NRGBA{R: 4, G: 16, B: 6, A: 255},
			Danger:      color.NRGBA{R: 255, G: 107, B: 107, A: 255},
			OnDanger:    color.NRGBA{R: 26, G: 5, B: 5, A: 255},
			Success:     color.NRGBA{R: 63, G: 207, B: 106, A: 255},
			OnSuccess:   color.NRGBA{R: 4, G: 16, B: 6, A: 255},
			Warning:     color.NRGBA{R: 229, G: 192, B: 123, A: 255},
			OnWarning:   color.NRGBA{R: 26, G: 18, B: 0, A: 255},
		},
		Shape: Shape{
			Radius:      0,
			BorderWidth: 1,
			Press:       PressTint,
		},
		Spacing:    Spacing{XS: 4, SM: 8, MD: 12, LG: 16, XL: 24},
		Typography: Typography{FontSize: 14},
	}
}
