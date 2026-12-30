package about

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/teeaa/wails-shared/uitest"
)

func open(t *testing.T, info Info) *uitest.Window {
	t.Helper()
	w := uitest.New(t, fluidui.NewUI(), 800, 600)
	if err := w.UI.AddTree(Dialog(info).ID("about")); err != nil {
		t.Fatal(err)
	}
	w.Frame()
	if err := w.UI.OpenOverlay("about"); err != nil {
		t.Fatal(err)
	}
	w.Frame()
	return w
}

func myApp(t *testing.T) Info {
	t.Helper()
	var icon bytes.Buffer
	if err := png.Encode(&icon, image.NewRGBA(image.Rect(0, 0, 512, 512))); err != nil {
		t.Fatal(err)
	}
	return Info{Icon: icon.Bytes(), Name: "My app", Description: "Does things", Version: "v0.1.2", LinkText: "My app on GitHub", URL: "https://example.com"}
}

// texts lists what can be read, from top to bottom.
func texts(w *uitest.Window) []string {
	var out []string
	for _, v := range w.UI.Inspect() {
		if v.Text != "" && w.UI.Visible(v.ID) {
			out = append(out, v.Text)
		}
	}
	return out
}

func icon(w *uitest.Window) *fluidui.Bitmap {
	for _, v := range w.UI.Inspect() {
		if v.Kind == fluidui.ImageKind {
			picture, _ := w.UI.Lookup(v.ID)
			return picture.Image
		}
	}
	return nil
}

func TestWhatItShows(t *testing.T) {
	w := open(t, myApp(t))
	// No title: the name is there already.
	if got, want := texts(w), []string{"My app", "Does things", "Version 0.1.2", "My app on GitHub"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	// Twice the size it has in the window, for sharp screens. FluidUI shrinks a larger one with jagged edges.
	if width, height := icon(w).Size(); width != 320 || height != 320 {
		t.Errorf("the icon is %d by %d", width, height)
	}
	if d, _ := w.UI.Lookup("about"); d.Accessibility == nil || d.Accessibility.Label == nil || *d.Accessibility.Label != "About My app" {
		t.Errorf("a screen reader gets %+v", d.Accessibility)
	}
}

func TestWithoutAVersionOrIcon(t *testing.T) {
	info := myApp(t)
	info.Version, info.Icon = "", []byte("not a picture")
	w := open(t, info)
	if got, want := texts(w), []string{"My app", "Does things", "My app on GitHub"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if icon(w) != nil {
		t.Error("it shows a broken icon")
	}
}

func TestTheCornerCloses(t *testing.T) {
	w := open(t, myApp(t))
	b, _ := w.UI.Bounds("about")
	x, y := b.X+b.W-26, b.Y+24
	w.UI.PointerDown(x, y)
	w.UI.PointerUp(x, y)
	w.Frame()
	if d, _ := w.UI.Lookup("about"); d.Open {
		t.Error("it is still open")
	}
	if err := w.UI.OpenOverlay("about"); err != nil {
		t.Errorf("open it again: %v", err)
	}
}

func TestTheLink(t *testing.T) {
	was := openURL
	t.Cleanup(func() { openURL = was })
	var opened string
	var failure, told error
	openURL = func(url string) error { opened = url; return failure }

	info := myApp(t)
	info.OnError = func(err error) { told = err }
	w := open(t, info)
	click := func() {
		t.Helper()
		for _, v := range w.UI.Inspect() {
			if v.Text == info.LinkText {
				w.Click(v.ID)
				return
			}
		}
		t.Fatal("there is no link")
	}
	if click(); opened != info.URL || told != nil {
		t.Errorf("opened %q, error %v", opened, told)
	}
	failure = errors.New("no browser")
	if click(); !errors.Is(told, failure) {
		t.Errorf("the user was told %v", told)
	}
}
