package theme

import (
	"image/color"

	"gioui.org/font"
	"gioui.org/text"
)

type Theme struct {
	Colors     Colors
	Shape      Shape
	Spacing    Spacing
	Typography Typography

	Shaper *text.Shaper
}

type Colors struct {
	Background color.NRGBA
	Surface    color.NRGBA
	SurfaceAlt color.NRGBA

	Foreground color.NRGBA
	Muted      color.NRGBA
	Border     color.NRGBA

	Primary     color.NRGBA
	OnPrimary   color.NRGBA
	Secondary   color.NRGBA
	OnSecondary color.NRGBA
	Danger      color.NRGBA
	OnDanger    color.NRGBA
	Success     color.NRGBA
	OnSuccess   color.NRGBA
	Warning     color.NRGBA
	OnWarning   color.NRGBA
}

type Shape struct {
	Radius      float32
	BorderWidth float32
	Shadow      Shadow

	HoverLift float32     // dp
	HoverGrow float32     // dp
	Press     PressEffect // retour visuel à l'appui
}

// PressEffect choisit le retour visuel à l'appui.
type PressEffect int

const (
	PressShift PressEffect = iota // le contrôle s'enfonce dans son ombre
	PressTint                     // un voile recouvre le fond
)

type Shadow struct {
	Color   color.NRGBA
	OffsetX float32
	OffsetY float32
	Blur    float32
	Spread  float32
}

type Spacing struct {
	XS float32
	SM float32
	MD float32
	LG float32
	XL float32
}

type Typography struct {
	FontSize float32
	Font     font.Font
}
