package theme

import "image/color"

// Kawaii retourne un thème pastel : rose, lavande et menthe, coins très
// ronds et ombre douce.
func Kawaii() Theme {
	rgb := func(r, g, b uint8) color.NRGBA { return color.NRGBA{R: r, G: g, B: b, A: 255} }
	plum := rgb(90, 42, 78)

	return Theme{
		Colors: Colors{
			Background: rgb(255, 240, 246),
			Surface:    rgb(255, 255, 255),
			SurfaceAlt: rgb(255, 227, 240),

			Foreground: plum,
			Muted:      rgb(178, 140, 168),
			Border:     rgb(240, 150, 190),

			Primary:     rgb(255, 166, 201), // rose bonbon
			OnPrimary:   plum,
			Secondary:   rgb(205, 180, 255), // lavande
			OnSecondary: plum,
			Danger:      rgb(255, 143, 143),
			OnDanger:    plum,
			Success:     rgb(168, 230, 207), // menthe
			OnSuccess:   plum,
			Warning:     rgb(255, 224, 138),
			OnWarning:   plum,
		},
		Shape: Shape{
			Radius:      18,
			BorderWidth: 2,
			Shadow:      Shadow{Color: rgb(255, 196, 220), OffsetX: 3, OffsetY: 3},
			HoverLift:   2,
			HoverGrow:   1,
			Press:       PressShift,
		},
		Spacing:    Spacing{XS: 4, SM: 8, MD: 12, LG: 16, XL: 24},
		Typography: Typography{FontSize: 15},
	}
}
