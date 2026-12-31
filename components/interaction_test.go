package components

import (
	"image"
	"image/color"
	"testing"

	"gioui.org/layout"
	"gioui.org/widget"
	"golang.org/x/exp/shiny/materialdesign/icons"

	"github.com/Shiro-Masuta/AGUIK/internal/uitest"
)

func testIcon(t *testing.T) *widget.Icon {
	t.Helper()
	ic, err := widget.NewIcon(icons.NavigationArrowUpward)
	if err != nil {
		t.Fatal(err)
	}
	return ic
}

func center(size image.Point) image.Point { return size.Div(2) }

func TestIconButtonClickedLastsOneFrame(t *testing.T) {
	h := uitest.New(image.Pt(300, 300))
	b := IconButton{Icon: testIcon(t)}
	draw := func(gtx layout.Context) layout.Dimensions { return b.Layout(gtx, &h.Theme) }

	dims := h.Frame(draw)
	h.Click(center(dims.Size))

	h.Frame(draw)
	if !b.Clicked() {
		t.Fatal("Clicked = false après un clic")
	}
	h.Frame(draw)
	if b.Clicked() {
		t.Fatal("Clicked doit retomber à false à la frame suivante")
	}
}

func TestIconButtonDisabledIgnoresClicks(t *testing.T) {
	h := uitest.New(image.Pt(300, 300))
	b := IconButton{Icon: testIcon(t), Disabled: true}
	draw := func(gtx layout.Context) layout.Dimensions { return b.Layout(gtx, &h.Theme) }

	dims := h.Frame(draw)
	h.Click(center(dims.Size))
	h.Frame(draw)
	if b.Clicked() {
		t.Fatal("un bouton désactivé ne doit pas réagir")
	}
}

func TestButtonClickAndDisabledState(t *testing.T) {
	h := uitest.New(image.Pt(300, 200))
	b := Button{Text: "Save"}
	draw := func(gtx layout.Context) layout.Dimensions { return b.Layout(gtx, &h.Theme) }
	h.Frame(draw)
	b.Clickable.Click()
	h.Frame(draw)
	if !b.Clicked() {
		t.Fatal("Button.Clicked() should report its programmatic click")
	}

	b.Disabled = true
	b.Clickable.Click()
	h.Frame(draw)
	if b.Clicked() {
		t.Fatal("disabled button must ignore clicks")
	}
}

func TestButtonStyleOverridesVariantColors(t *testing.T) {
	h := uitest.New(image.Pt(100, 100))
	background := color.NRGBA{R: 12, G: 34, B: 56, A: 255}
	foreground := color.NRGBA{R: 210, G: 220, B: 230, A: 255}

	bg, fg := buttonColors(&h.Theme, ButtonPrimary, &ButtonStyle{Background: &background}, false)
	if bg != background {
		t.Fatalf("custom background = %#v, want %#v", bg, background)
	}
	if fg != h.Theme.Colors.OnPrimary {
		t.Fatalf("unmodified foreground = %#v, want OnPrimary %#v", fg, h.Theme.Colors.OnPrimary)
	}

	bg, fg = buttonColors(&h.Theme, ButtonPrimary, &ButtonStyle{
		Background: &background,
		Foreground: &foreground,
	}, false)
	if bg != background || fg != foreground {
		t.Fatalf("custom colors = (%#v, %#v), want (%#v, %#v)", bg, fg, background, foreground)
	}

	bg, fg = buttonColors(&h.Theme, ButtonPrimary, &ButtonStyle{
		Background: &background,
		Foreground: &foreground,
	}, true)
	if bg != h.Theme.Colors.Muted || fg != h.Theme.Colors.Foreground {
		t.Fatalf("disabled colors = (%#v, %#v), want muted theme colors", bg, fg)
	}
}

func TestCheckboxAndSwitchToggleOnPointerClick(t *testing.T) {
	tests := []struct {
		name string
		view func(*testing.T, *uitest.Harness) (layout.Widget, *bool)
	}{
		{
			name: "checkbox",
			view: func(t *testing.T, h *uitest.Harness) (layout.Widget, *bool) {
				c := &Checkbox{}
				return func(gtx layout.Context) layout.Dimensions { return c.Layout(gtx, &h.Theme) }, &c.Bool.Value
			},
		},
		{
			name: "switch",
			view: func(t *testing.T, h *uitest.Harness) (layout.Widget, *bool) {
				s := &Switch{}
				return func(gtx layout.Context) layout.Dimensions { return s.Layout(gtx, &h.Theme) }, &s.Bool.Value
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := uitest.New(image.Pt(300, 200))
			draw, value := tc.view(t, h)
			dims := h.Frame(draw)
			h.Click(center(dims.Size))
			h.Frame(draw)
			if !*value {
				t.Fatal("control did not toggle on click")
			}
		})
	}
}

func TestCheckboxLabelIsPartOfMinimumTouchTarget(t *testing.T) {
	h := uitest.New(image.Pt(320, 120))
	checkbox := &Checkbox{Label: "Accept terms"}
	draw := func(gtx layout.Context) layout.Dimensions { return checkbox.Layout(gtx, &h.Theme) }
	dims := h.Frame(draw)
	minimumTarget := h.PxPerDp * 48
	if float32(dims.Size.X) < minimumTarget || float32(dims.Size.Y) < minimumTarget {
		t.Fatalf("target size = %v, want at least 48 dp on each axis", dims.Size)
	}

	h.Click(image.Pt(dims.Size.X-2, dims.Size.Y/2))
	h.Frame(draw)
	if !checkbox.Bool.Value {
		t.Fatal("clicking the label area should toggle the checkbox")
	}
}

func TestRadioGroupAndTabsSelection(t *testing.T) {
	t.Run("radio group", func(t *testing.T) {
		h := uitest.New(image.Pt(300, 200))
		r := &RadioGroup{Options: []RadioOption{{Label: "First"}, {Label: "Second"}}, Selected: -1}
		draw := func(gtx layout.Context) layout.Dimensions { return r.Layout(gtx, &h.Theme) }
		h.Frame(draw)
		r.btns[1].Click()
		h.Frame(draw)
		if r.Selected != 1 {
			t.Fatalf("Selected = %d, want 1", r.Selected)
		}
		r.Disabled = true
		r.btns[0].Click()
		h.Frame(draw)
		if r.Selected != 1 {
			t.Fatalf("disabled RadioGroup changed selection to %d", r.Selected)
		}
	})

	t.Run("tabs", func(t *testing.T) {
		h := uitest.New(image.Pt(300, 200))
		tabs := &Tabs{Items: []TabItem{{Label: "First"}, {Label: "Second"}}}
		draw := func(gtx layout.Context) layout.Dimensions { return tabs.Layout(gtx, &h.Theme) }
		h.Frame(draw)
		tabs.btns[1].Click()
		h.Frame(draw)
		if tabs.Active != 1 {
			t.Fatalf("Active = %d, want 1", tabs.Active)
		}
		tabs.Disabled = true
		tabs.btns[0].Click()
		h.Frame(draw)
		if tabs.Active != 1 {
			t.Fatalf("disabled Tabs changed active index to %d", tabs.Active)
		}
	})
}

func TestSidebarClickChangesActive(t *testing.T) {
	h := uitest.New(image.Pt(300, 400))
	th := &h.Theme
	icon := testIcon(t)

	var probe IconButton
	probe.Icon = icon
	btn := h.Frame(func(gtx layout.Context) layout.Dimensions { return probe.Layout(gtx, th) }).Size

	s := Sidebar{Items: []SidebarItem{{Icon: icon}, {Icon: icon}, {Icon: icon}}}
	draw := func(gtx layout.Context) layout.Dimensions { return s.Layout(gtx, th) }
	h.Frame(draw)

	// Origine du contenu : marge du cadre + bordure + padding de la sidebar.
	origin := int(th.Shape.HoverLift) + int(th.Shape.BorderWidth) + int(th.Spacing.SM)
	gap := int(th.Spacing.SM)
	second := image.Pt(origin+btn.X/2, origin+btn.Y+gap+btn.Y/2)

	h.Click(second)
	h.Frame(draw)
	if s.Active != 1 {
		t.Fatalf("Active = %d, want 1", s.Active)
	}
}
