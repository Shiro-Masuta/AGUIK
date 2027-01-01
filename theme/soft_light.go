package theme

import "image/color"

// SoftLight retourne un thème clair et sobre, à ombre légère.
func SoftLight() Theme {
	return Theme{
		Colors: Colors{
			Background:  color.NRGBA{R: 246, G: 247, B: 249, A: 255},
			Surface:     color.NRGBA{R: 255, G: 255, B: 255, A: 255},
			SurfaceAlt:  color.NRGBA{R: 236, G: 239, B: 243, A: 255},
			Foreground:  color.NRGBA{R: 26, G: 29, B: 35, A: 255},
			Muted:       color.NRGBA{R: 138, G: 147, B: 163, A: 255},
			Border:      color.NRGBA{R: 213, G: 218, B: 225, A: 255},
			Primary:     color.NRGBA{R: 138, G: 180, B: 248, A: 255},
			OnPrimary:   color.NRGBA{R: 11, G: 27, B: 51, A: 255},
			Secondary:   color.NRGBA{R: 184, G: 199, B: 224, A: 255},
			OnSecondary: color.NRGBA{R: 11, G: 27, B: 51, A: 255},
			Danger:      color.NRGBA{R: 242, G: 139, B: 130, A: 255},
			OnDanger:    color.NRGBA{R: 43, G: 7, B: 5, A: 255},
			Success:     color.NRGBA{R: 129, G: 201, B: 149, A: 255},
			OnSuccess:   color.NRGBA{R: 6, G: 33, B: 15, A: 255},
			Warning:     color.NRGBA{R: 253, G: 214, B: 99, A: 255},
			OnWarning:   color.NRGBA{R: 42, G: 31, B: 0, A: 255},
		},
		Shape: Shape{
			Radius:      8,
			BorderWidth: 1,
			Shadow: Shadow{
				Color:   color.NRGBA{R: 0, G: 0, B: 0, A: 31},
				OffsetX: 2,
				OffsetY: 2,
			},
			Press: PressTint,
		},
		Spacing:    Spacing{XS: 4, SM: 8, MD: 12, LG: 16, XL: 24},
		Typography: Typography{FontSize: 16},
	}
}
