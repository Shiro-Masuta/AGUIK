package theme

import "image/color"

// NeoSharp retourne un néobrutalisme clair : angles droits, noir franc, couleurs vives.
func NeoSharp() Theme {
	return Theme{
		Colors: Colors{
			Background:  color.NRGBA{R: 255, G: 248, B: 231, A: 255},
			Surface:     color.NRGBA{R: 255, G: 255, B: 255, A: 255},
			SurfaceAlt:  color.NRGBA{R: 255, G: 239, B: 194, A: 255},
			Foreground:  color.NRGBA{R: 17, G: 17, B: 17, A: 255},
			Muted:       color.NRGBA{R: 140, G: 140, B: 140, A: 255},
			Border:      color.NRGBA{R: 17, G: 17, B: 17, A: 255},
			Primary:     color.NRGBA{R: 255, G: 210, B: 63, A: 255},
			OnPrimary:   color.NRGBA{R: 17, G: 17, B: 17, A: 255},
			Secondary:   color.NRGBA{R: 255, G: 144, B: 194, A: 255},
			OnSecondary: color.NRGBA{R: 17, G: 17, B: 17, A: 255},
			Danger:      color.NRGBA{R: 255, G: 107, B: 94, A: 255},
			OnDanger:    color.NRGBA{R: 17, G: 17, B: 17, A: 255},
			Success:     color.NRGBA{R: 123, G: 216, B: 143, A: 255},
			OnSuccess:   color.NRGBA{R: 17, G: 17, B: 17, A: 255},
			Warning:     color.NRGBA{R: 255, G: 166, B: 48, A: 255},
			OnWarning:   color.NRGBA{R: 17, G: 17, B: 17, A: 255},
		},
		Shape: Shape{
			Radius:      0,
			BorderWidth: 3,
			Shadow: Shadow{
				Color:   color.NRGBA{R: 17, G: 17, B: 17, A: 255},
				OffsetX: 5,
				OffsetY: 5,
			},
			HoverLift: 2,
			HoverGrow: 2,
			Press:     PressShift,
		},
		Spacing:    Spacing{XS: 4, SM: 8, MD: 12, LG: 16, XL: 24},
		Typography: Typography{FontSize: 14},
	}
}
