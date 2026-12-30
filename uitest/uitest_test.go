package uitest

import (
	"fmt"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// failing is a test that remembers why it failed.
type failing struct {
	testing.TB
	why string
}

func (f *failing) Helper() {}

func (f *failing) Fatalf(format string, args ...any) {
	f.why = fmt.Sprintf(format, args...)
	panic(f)
}

// failure tells why do fails its test, or "" if it doesn't.
func failure(t *testing.T, do func(testing.TB)) string {
	f := &failing{TB: t}
	func() {
		defer func() {
			if r := recover(); r != nil && r != f {
				panic(r)
			}
		}()
		do(f)
	}()
	return f.why
}

// window has a button that counts, one below the edge, and one in a dialog that is closed.
func window(t testing.TB) (*Window, *int) {
	w, clicks := New(t, fluidui.NewUI(), 300, 200), 0
	button := func(id string) fluidui.Element {
		return fluidui.NewButton("Count", fluidui.ButtonProps{OnClick: func() { clicks++ }}).ID(id).NoShrink()
	}
	if err := w.UI.AddTree(
		fluidui.FlexColumn(button("count"), fluidui.FlexColumn().Height(fluidui.Px(400)).NoShrink(), button("below")).WithBounds(fluidui.Rect{W: 300, H: 200}),
		fluidui.NewDialog(fluidui.DialogProps{Title: "Closed"}, button("closed")),
	); err != nil {
		t.Fatal(err)
	}
	return w, &clicks
}

func TestClick(t *testing.T) {
	w, clicks := window(t)
	if w.Click("count"); *clicks != 1 {
		t.Errorf("%d clicks", *clicks)
	}
	for _, id := range []string{"below", "closed", "missing"} {
		why := failure(t, func(t testing.TB) {
			w, _ := window(t)
			w.Click(id)
		})
		if !strings.Contains(why, id) {
			t.Errorf("clicking %s: %q", id, why)
		}
	}
}

func TestClickShowsWhatWasPosted(t *testing.T) {
	ui := fluidui.NewUI()
	w, text := New(t, ui, 300, 200), "before"
	if err := ui.AddTree(fluidui.FlexRow(
		fluidui.NewButton("Go", fluidui.ButtonProps{OnClick: func() { ui.Post(func() { text = "after" }) }}).ID("go"))); err != nil {
		t.Fatal(err)
	}
	if w.Click("go"); text != "after" {
		t.Error("what the click posted has not run")
	}
}

func TestWaitFor(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w, _ := window(t)
		done := false
		go func() {
			time.Sleep(time.Second)
			w.UI.Post(func() { done = true })
		}()
		if w.WaitFor("the work", func() bool { return done }); !done {
			t.Error("it did not wait")
		}
		if why := failure(t, func(t testing.TB) {
			w, _ := window(t)
			w.WaitFor("the impossible", func() bool { return false })
		}); !strings.Contains(why, "the impossible") {
			t.Errorf("without an end: %q", why)
		}
	})
}

// A toast goes away by itself, so time has to pass in the window.
func TestTimePasses(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := New(t, fluidui.NewUI(), 300, 200)
		var toaster *fluidui.Toaster
		if err := w.UI.AddTree(fluidui.NewToaster(fluidui.ToasterOptions{}).Into(&toaster)); err != nil {
			t.Fatal(err)
		}
		if _, err := toaster.Add(fluidui.ToastOptions{Title: "Saved", Duration: time.Second}); err != nil {
			t.Fatal(err)
		}
		w.Frame()
		if len(toaster.State()) != 1 {
			t.Fatal("there is no toast")
		}
		time.Sleep(2 * time.Second)
		w.Frame()
		if len(toaster.State()) != 0 {
			t.Error("the toast is still there")
		}
	})
}

func TestMeasuringTextOfItsOwn(t *testing.T) {
	ui := fluidui.NewUI()
	ui.MeasureWidget = func(*fluidui.Widget) (float64, float64) { return 123, 45 }
	w := New(t, ui, 300, 200)
	if err := ui.AddTree(fluidui.FlexRow(fluidui.Text("Hello").ID("text"))); err != nil {
		t.Fatal(err)
	}
	w.Frame()
	if b, _ := ui.Bounds("text"); b.W != 123 {
		t.Errorf("the text is %v wide", b.W)
	}
}
