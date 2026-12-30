package components

import (
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/Shiro-Masuta/AGUIK/theme"
)

type TextArea struct {
	Editor        widget.Editor
	Placeholder   string
	Width         float32
	FillWidth     bool
	Lines         int // nombre de lignes visibles ; 0 -> 4 par défaut
	SubmitOnEnter bool
	Size          ButtonSize
	Disabled      bool
	changed       bool
	submitted     bool
}

// Changed reports whether the text changed during the most recent Layout.
func (ta *TextArea) Changed() bool { return ta.changed }

// Submitted reports whether Enter was pressed while SubmitOnEnter was enabled.
func (ta *TextArea) Submitted() bool { return ta.submitted }

func (ta *TextArea) Layout(gtx layout.Context, th *theme.Theme) layout.Dimensions {
	ta.changed = false
	ta.submitted = false
	ta.Editor.SingleLine = false
	ta.Editor.ReadOnly = ta.Disabled
	ta.Editor.Submit = ta.SubmitOnEnter
	ta.Editor.InputHint = key.HintText

	if !ta.Disabled {
		for {
			event, ok := ta.Editor.Update(gtx)
			if !ok {
				break
			}
			switch event.(type) {
			case widget.ChangeEvent:
				ta.changed = true
			case widget.SubmitEvent:
				ta.submitted = true
			}
		}
	}

	bg, fg := th.Colors.Surface, th.Colors.Foreground
	if ta.Disabled {
		bg, fg = th.Colors.Muted, th.Colors.Foreground
	}
	focused := gtx.Focused(&ta.Editor) && !ta.Disabled

	pad := gtx.Dp(unit.Dp(paddingFor(th, ta.Size)))
	width := ta.Width
	if width == 0 {
		width = defaultInputWidthDp
	}
	fieldW := gtx.Dp(unit.Dp(width))
	if ta.FillWidth {
		fieldW = gtx.Constraints.Max.X
	}

	lines := ta.Lines
	if lines == 0 {
		lines = 4
	}
	lineH := gtx.Sp(unit.Sp(th.Typography.FontSize * 1.3))

	ed := material.Editor(&material.Theme{Shaper: th.Shaper}, &ta.Editor, ta.Placeholder)
	ed.Color = fg
	ed.HintColor = th.Colors.Muted
	ed.SelectionColor = th.Colors.Primary
	ed.TextSize = unit.Sp(th.Typography.FontSize)

	return layoutInputFrame(gtx, th, ed, inputDims{width: fieldW, height: lineH * lines}, pad, bg, focused)
}
