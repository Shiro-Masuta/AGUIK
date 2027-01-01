package components

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"github.com/Shiro-Masuta/AGUIK/theme"
)

// FrameResult décrit la géométrie dessinée par Frame.
type FrameResult struct {
	BgRect    image.Rectangle
	RestRect  image.Rectangle
	CanvasDim image.Point
}

// FrameState décrit l'état d'interaction du contrôle encadré.
type FrameState struct {
	Hovered, Pressed, Focused bool
}

// Frame dessine le cadre commun (ombre, bordure, fond, retours visuels)
// selon le style du thème.
func Frame(gtx layout.Context, th *theme.Theme, innerW, innerH int, bg color.NRGBA, st FrameState) FrameResult {
	dp := func(v float32) int { return gtx.Dp(unit.Dp(v)) }

	baseX, baseY := dp(th.Shape.Shadow.OffsetX), dp(th.Shape.Shadow.OffsetY)
	lift := dp(th.Shape.HoverLift)
	grow := dp(th.Shape.HoverGrow)
	borderW := dp(th.Shape.BorderWidth)
	radius := dp(th.Shape.Radius)

	var contentOffX, contentOffY, shadowOffX, shadowOffY int
	shadowVisible := true
	tint := th.Shape.Press == theme.PressTint
	// En mode décalage, le focus garde le rendu "enfoncé" d'origine.
	shift := !tint && (st.Pressed || st.Focused)
	switch {
	case shift:
		contentOffX, contentOffY = baseX, baseY
		shadowVisible = false
	case st.Hovered:
		contentOffX, contentOffY = -lift, -lift
		shadowOffX, shadowOffY = baseX+grow, baseY+grow
	default:
		shadowOffX, shadowOffY = baseX, baseY
	}

	padLeft, padTop := lift, lift
	padRight, padBottom := baseX+grow, baseY+grow

	outerW := innerW + 2*borderW
	outerH := innerH + 2*borderW
	canvasW := padLeft + outerW + padRight
	canvasH := padTop + outerH + padBottom

	if shadowVisible {
		shadowRect := image.Rectangle{
			Min: image.Pt(padLeft+shadowOffX, padTop+shadowOffY),
			Max: image.Pt(padLeft+shadowOffX+outerW, padTop+shadowOffY+outerH),
		}
		shadowClip := roundRect(shadowRect, radius)
		paint.FillShape(gtx.Ops, th.Shape.Shadow.Color, shadowClip.Op(gtx.Ops))
	}

	borderRect := image.Rectangle{
		Min: image.Pt(padLeft+contentOffX, padTop+contentOffY),
		Max: image.Pt(padLeft+contentOffX+outerW, padTop+contentOffY+outerH),
	}
	bgRect := image.Rectangle{
		Min: borderRect.Min.Add(image.Pt(borderW, borderW)),
		Max: borderRect.Max.Sub(image.Pt(borderW, borderW)),
	}
	// Sans bordure, seul le fond est peint : il peut être transparent.
	if borderW > 0 {
		borderClip := roundRect(borderRect, radius)
		paint.FillShape(gtx.Ops, th.Colors.Border, borderClip.Op(gtx.Ops))
	}

	innerRadius := radius - borderW
	if innerRadius < 0 {
		innerRadius = 0
	}
	bgClip := roundRect(bgRect, innerRadius)
	paint.FillShape(gtx.Ops, bg, bgClip.Op(gtx.Ops))

	if tint && st.Pressed {
		veil := th.Colors.Foreground
		veil.A = 40
		paint.FillShape(gtx.Ops, veil, bgClip.Op(gtx.Ops))
	}
	if tint && st.Focused {
		w := dp(2)
		ring := roundRect(bgRect.Inset(w/2), innerRadius)
		stroke := clip.Stroke{Path: ring.Path(gtx.Ops), Width: float32(w)}
		paint.FillShape(gtx.Ops, th.Colors.Primary, stroke.Op())
	}

	restRect := image.Rectangle{
		Min: image.Pt(padLeft, padTop),
		Max: image.Pt(padLeft+outerW, padTop+outerH),
	}

	return FrameResult{
		BgRect:    bgRect,
		RestRect:  restRect,
		CanvasDim: image.Pt(canvasW, canvasH),
	}
}

// roundRect limite le rayon à la moitié du plus petit côté : au-delà, Gio
// dessine des courbes qui se croisent et déforment la forme.
func roundRect(r image.Rectangle, radius int) clip.RRect {
	radius = max(0, min(radius, min(r.Dx(), r.Dy())/2))
	return clip.RRect{Rect: r, SE: radius, SW: radius, NE: radius, NW: radius}
}

// FrameOverhead retourne les marges ajoutées autour du contenu, en pixels.
func FrameOverhead(gtx layout.Context, th *theme.Theme) image.Point {
	dp := func(v float32) int { return gtx.Dp(unit.Dp(v)) }
	base := image.Pt(dp(th.Shape.Shadow.OffsetX), dp(th.Shape.Shadow.OffsetY))
	lift := dp(th.Shape.HoverLift)
	grow := dp(th.Shape.HoverGrow)
	borderW := dp(th.Shape.BorderWidth)
	return image.Pt(
		lift+base.X+grow+2*borderW,
		lift+base.Y+grow+2*borderW,
	)
}
