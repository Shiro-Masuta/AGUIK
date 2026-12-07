package overlay

import (
	"image"
	"testing"
	"time"

	"gioui.org/layout"

	"github.com/Shiro-Masuta/AGUIK/internal/uitest"
)

func TestToasterShowAndPurgeExpiredEntries(t *testing.T) {
	h := uitest.New(image.Pt(400, 300))
	toaster := &Toaster{}
	toaster.Show(ToastConfig{Title: "Current"})
	toaster.entries = append(toaster.entries, toastEntry{
		alert:    toaster.entries[0].alert,
		deadline: time.Now().Add(-time.Second),
	})

	h.Frame(func(gtx layout.Context) layout.Dimensions {
		return toaster.Layout(gtx, &h.Theme)
	})

	if len(toaster.entries) != 1 {
		t.Fatalf("live toast count = %d, want 1", len(toaster.entries))
	}
	if toaster.entries[0].alert.Title != "Current" {
		t.Fatalf("remaining toast title = %q, want Current", toaster.entries[0].alert.Title)
	}
}

func TestToasterShowDurationSetsDeadline(t *testing.T) {
	toaster := &Toaster{}
	before := time.Now()
	toaster.Show(ToastConfig{Title: "Timed", Duration: time.Minute})

	if len(toaster.entries) != 1 {
		t.Fatalf("toast count = %d, want 1", len(toaster.entries))
	}
	deadline := toaster.entries[0].deadline
	if deadline.Before(before.Add(time.Minute)) || deadline.After(time.Now().Add(time.Minute)) {
		t.Fatalf("deadline = %v, want approximately one minute from now", deadline)
	}
}
