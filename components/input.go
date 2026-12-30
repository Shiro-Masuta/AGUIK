package components

import (
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/Shiro-Masuta/AGUIK/theme"
)

const defaultInputWidthDp = 200

type Input struct {
	Editor      widget.Editor
	Placeholder string
	Width       float32
	FillWidth   bool
	Size        ButtonSize
	Disabled    bool
	Password    bool // masque la saisie (•••) si true
	changed     bool
	submitted   bool
}

// Changed reports whether the text changed during the most recent Layout.
func (in *Input) Changed() bool { return in.changed }

// Submitted reports whether Enter was pressed during the most recent Layout.
func (in *Input) Submitted() bool { return in.submitted }

func (in *Input) Layout(gtx layout.Context, th *theme.Theme) layout.Dimensions {
	in.changed = false
	in.submitted = false
	in.Editor.SingleLine = true
	in.Editor.ReadOnly = in.Disabled
	in.Editor.Submit = true
	if in.Password {
		in.Editor.Mask = '•' // gioui.org/widget.Editor expose Mask rune pour ça
		in.Editor.InputHint = key.HintPassword
	} else {
		in.Editor.Mask = 0
		in.Editor.InputHint = key.HintText
	}

	if !in.Disabled {
		for {
			event, ok := in.Editor.Update(gtx)
			if !ok {
				break
			}
			switch event.(type) {
			case widget.ChangeEvent:
				in.changed = true
			case widget.SubmitEvent:
				in.submitted = true
			}
		}
	}

	bg, fg := th.Colors.Surface, th.Colors.Foreground
	if in.Disabled {
		bg, fg = th.Colors.Muted, th.Colors.Foreground
	}
	focused := gtx.Focused(&in.Editor) && !in.Disabled

	pad := gtx.Dp(unit.Dp(paddingFor(th, in.Size)))
	width := in.Width
	if width == 0 {
		width = defaultInputWidthDp
	}
	fieldW := gtx.Dp(unit.Dp(width))
	if in.FillWidth {
		fieldW = gtx.Constraints.Max.X
	}
	lineH := gtx.Sp(unit.Sp(th.Typography.FontSize * 1.3))

	ed := material.Editor(&material.Theme{Shaper: th.Shaper}, &in.Editor, in.Placeholder)
	ed.Color = fg
	ed.HintColor = th.Colors.Muted
	ed.SelectionColor = th.Colors.Primary
	ed.TextSize = unit.Sp(th.Typography.FontSize)

	return layoutInputFrame(gtx, th, ed, inputDims{width: fieldW, height: lineH}, pad, bg, focused)
}
