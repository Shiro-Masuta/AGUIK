package theme

import "image/color"

// Chaos retourne un thème volontairement excessif : rose, vert fluo,
// bordures épaisses, grosse ombre bleue et survol qui saute.
func Chaos() Theme {
	rgb := func(r, g, b uint8) color.NRGBA { return color.NRGBA{R: r, G: g, B: b, A: 255} }
	ink := rgb(20, 0, 43)

	return Theme{
		Colors: Colors{
			Background: rgb(255, 79, 216),
			Surface:    rgb(198, 255, 0),
			SurfaceAlt: rgb(255, 230, 0),

			Foreground: ink,
			Muted:      rgb(150, 125, 175),
			Border:     ink,

			Primary:     rgb(0, 229, 255),
			OnPrimary:   ink,
			Secondary:   rgb(255, 230, 0),
			OnSecondary: ink,
			Danger:      rgb(255, 107, 0),
			OnDanger:    ink,
			Success:     rgb(0, 255, 163),
			OnSuccess:   ink,
			Warning:     rgb(255, 170, 0),
			OnWarning:   ink,
		},
		Shape: Shape{
			Radius:      22,
			BorderWidth: 5,
			Shadow:      Shadow{Color: rgb(35, 0, 255), OffsetX: 10, OffsetY: 10},
			HoverLift:   6,
			HoverGrow:   6,
			Press:       PressShift,
		},
		Spacing:    Spacing{XS: 4, SM: 8, MD: 12, LG: 16, XL: 24},
		Typography: Typography{FontSize: 16},
	}
}
