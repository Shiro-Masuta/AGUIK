package components_test

import (
	"image"
	"testing"

	"gioui.org/layout"

	"github.com/Shiro-Masuta/AGUIK/components"
	"github.com/Shiro-Masuta/AGUIK/components/codeeditor"
	"github.com/Shiro-Masuta/AGUIK/internal/uitest"
	"github.com/Shiro-Masuta/AGUIK/theme"
)

func TestInputAndCodeEditorRespectReducedConstraints(t *testing.T) {
	for _, tc := range []struct {
		name string
		view func(layout.Context, *theme.Theme) layout.Dimensions
	}{
		{
			name: "input",
			view: func(gtx layout.Context, th *theme.Theme) layout.Dimensions {
				return (&components.Input{Width: 280}).Layout(gtx, th)
			},
		},
		{
			name: "code editor",
			view: func(gtx layout.Context, th *theme.Theme) layout.Dimensions {
				return (&codeeditor.CodeEditor{Width: 300, Height: 240}).Layout(gtx, th)
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := uitest.New(image.Pt(100, 70))
			dims := h.Frame(func(gtx layout.Context) layout.Dimensions {
				return tc.view(gtx, &h.Theme)
			})
			if dims.Size.X > h.Max.X || dims.Size.Y > h.Max.Y {
				t.Fatalf("dimensions %v exceed parent max %v", dims.Size, h.Max)
			}
		})
	}
}

func TestInputAndTextAreaFillAvailableWidth(t *testing.T) {
	for _, tc := range []struct {
		name string
		view func(layout.Context, *theme.Theme) layout.Dimensions
	}{
		{
			name: "input",
			view: func(gtx layout.Context, th *theme.Theme) layout.Dimensions {
				return (&components.Input{Width: 120, FillWidth: true}).Layout(gtx, th)
			},
		},
		{
			name: "textarea",
			view: func(gtx layout.Context, th *theme.Theme) layout.Dimensions {
				return (&components.TextArea{Width: 120, FillWidth: true}).Layout(gtx, th)
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := uitest.New(image.Pt(320, 180))
			dims := h.Frame(func(gtx layout.Context) layout.Dimensions {
				return tc.view(gtx, &h.Theme)
			})
			if dims.Size.X != h.Max.X {
				t.Fatalf("width = %d, want available width %d", dims.Size.X, h.Max.X)
			}
		})
	}
}
