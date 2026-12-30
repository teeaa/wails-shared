// Package uitest runs a FluidUI window in a test, without a screen.
package uitest

import (
	"testing"
	"time"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Window stands in for the window that would show UI. Use one for each UI, because a second one would start its clock
// again.
type Window struct {
	UI    *fluidui.UI
	t     testing.TB
	size  fluidui.Rect
	start time.Time
}

// New makes a window of this size. Nothing can measure text without a screen, so its size is a guess, unless the UI
// has a MeasureWidget already.
func New(t testing.TB, ui *fluidui.UI, width, height float64) *Window {
	if ui.MeasureWidget == nil {
		ui.MeasureWidget = func(w *fluidui.Widget) (float64, float64) {
			return float64(utf8.RuneCountInString(w.Text))*8 + 20, 24
		}
	}
	return &Window{UI: ui, t: t, size: fluidui.Rect{W: width, H: height}, start: time.Now()}
}

// Frame does what a window does before it draws: it runs what was posted, moves time on and lays out the elements.
func (w *Window) Frame() {
	w.t.Helper()
	w.UI.Flush()
	w.UI.Update(time.Since(w.start))
	if err := w.UI.Layout(w.size); err != nil {
		w.t.Fatalf("lay out the window: %v", err)
	}
}

// WaitFor lets the window work until done, and fails the test after 5 seconds.
func (w *Window) WaitFor(what string, done func() bool) {
	w.t.Helper()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(2 * time.Millisecond) {
		if w.Frame(); done() {
			return
		}
	}
	w.t.Fatalf("still waiting for %s", what)
}

// Click clicks the middle of a widget, which has to be on screen.
func (w *Window) Click(id string) {
	w.t.Helper()
	w.Frame()
	b, ok := w.UI.Bounds(id)
	x, y := b.X+b.W/2, b.Y+b.H/2
	if !ok || b.W <= 0 || b.H <= 0 || !w.UI.Visible(id) || !w.size.Contains(x, y) {
		w.t.Fatalf("%s is not on screen: %+v", id, b)
	}
	w.UI.PointerDown(x, y)
	w.UI.PointerUp(x, y)
	w.Frame()
}
