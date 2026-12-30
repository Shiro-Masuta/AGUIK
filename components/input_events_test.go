package components

import (
	"image"
	"testing"

	"gioui.org/io/key"
	"gioui.org/layout"

	"github.com/Shiro-Masuta/AGUIK/internal/uitest"
)

func TestInputReportsChangeAndSubmit(t *testing.T) {
	h := uitest.New(image.Pt(320, 160))
	in := &Input{Placeholder: "Name", Width: 240}
	draw := func(gtx layout.Context) layout.Dimensions { return in.Layout(gtx, &h.Theme) }

	dims := h.Frame(draw)
	h.Click(dims.Size.Div(2))
	h.Frame(draw)
	h.Queue(key.EditEvent{Range: key.Range{}, Text: "A"})
	h.Frame(draw)
	if !in.Changed() || in.Editor.Text() != "A" {
		t.Fatalf("Changed() = %v, text = %q; want true and A", in.Changed(), in.Editor.Text())
	}

	h.Queue(key.Event{Name: key.NameReturn, State: key.Press})
	h.Frame(draw)
	if !in.Submitted() {
		t.Fatal("Input.Submitted() should report Enter")
	}
	h.Frame(draw)
	if in.Changed() || in.Submitted() {
		t.Fatal("editor events should reset on the next frame")
	}
}

func TestTextAreaReportsChangeAndOptionalSubmit(t *testing.T) {
	h := uitest.New(image.Pt(320, 200))
	area := &TextArea{Placeholder: "Notes", Width: 240, SubmitOnEnter: true}
	draw := func(gtx layout.Context) layout.Dimensions { return area.Layout(gtx, &h.Theme) }

	dims := h.Frame(draw)
	h.Click(dims.Size.Div(2))
	h.Frame(draw)
	h.Queue(key.EditEvent{Range: key.Range{}, Text: "note"})
	h.Frame(draw)
	if !area.Changed() || area.Editor.Text() != "note" {
		t.Fatalf("Changed() = %v, text = %q; want true and note", area.Changed(), area.Editor.Text())
	}

	h.Queue(key.Event{Name: key.NameReturn, State: key.Press})
	h.Frame(draw)
	if !area.Submitted() {
		t.Fatal("TextArea.Submitted() should report Enter when SubmitOnEnter is enabled")
	}
}
