package overlay

import (
	"image"
	"testing"

	"gioui.org/layout"
	"gioui.org/unit"

	"github.com/Shiro-Masuta/AGUIK/internal/uitest"
)

func TestDialogActionClickReportsIndexAndAutoCloses(t *testing.T) {
	h := uitest.New(image.Pt(400, 300))
	d := &Dialog{
		Open:      true,
		Title:     "Confirm",
		AutoClose: true,
		Actions:   []DialogAction{{Text: "Cancel"}, {Text: "OK"}},
	}
	draw := func(gtx layout.Context) layout.Dimensions { return d.Layout(gtx, &h.Theme) }
	h.Frame(draw)
	d.actionBtns[1].Clickable.Click()
	h.Frame(draw)
	if d.Clicked() != 1 {
		t.Fatalf("Clicked() = %d, want 1", d.Clicked())
	}
	if d.Open {
		t.Fatal("dialog should close after an action when AutoClose is enabled")
	}
	h.Frame(draw)
	if d.Clicked() != -1 {
		t.Fatalf("Clicked() after next frame = %d, want -1", d.Clicked())
	}
}

func TestDialogCardClampsWidthToParent(t *testing.T) {
	h := uitest.New(image.Pt(240, 260))
	d := &Dialog{Title: "Confirm", Width: 360}
	dims := h.Frame(func(gtx layout.Context) layout.Dimensions {
		return d.layoutCard(gtx, &h.Theme, gtx.Dp(unit.Dp(d.Width)))
	})
	if dims.Size.X > h.Max.X {
		t.Fatalf("dialog card width = %d, exceeds parent width %d", dims.Size.X, h.Max.X)
	}
}
