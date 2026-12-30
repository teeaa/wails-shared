package draw

import (
	"math"
	"strings"
	"testing"
)

func TestShorten(t *testing.T) {
	atMost := func(n int) func(string) bool {
		return func(s string) bool { return len([]rune(s)) <= n }
	}
	for _, c := range []struct {
		name, text string
		room       int
		want       string
	}{
		{"it fits", "table", 5, "table"},
		{"too long", "connection", 5, "conn…"},
		{"letters of several bytes", "äöåäöå", 4, "äöå…"},
		{"line breaks", "a\nb\tc", 9, "a b c"},
		{"empty", "", 5, ""},
		{"no room at all", "table", 0, "…"},
	} {
		if got := Shorten(c.text, atMost(c.room)); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func TestShortenDoesNotMeasureHugeText(t *testing.T) {
	longest := 0
	got := Shorten(strings.Repeat("x", 1e6), func(s string) bool {
		longest = max(longest, len(s))
		return true
	})
	if longest > 1000 || !strings.HasSuffix(got, "…") {
		t.Errorf("measured %d bytes, result ends in %q", longest, got[max(0, len(got)-5):])
	}
}

func TestScrollingStaysInside(t *testing.T) {
	var s Scrollbar
	s.Resize(1000, 100)
	for _, c := range []struct{ to, want float64 }{{5000, 900}, {-5, 0}, {300, 300}} {
		if s.ScrollTo(c.to); s.Offset != c.want {
			t.Errorf("scrolling to %v gave %v", c.to, s.Offset)
		}
	}
	if s.Resize(150, 100); s.Offset != 50 || s.Limit() != 50 {
		t.Errorf("after rows went away: at %v of %v", s.Offset, s.Limit())
	}
	if s.Resize(50, 100); s.Offset != 0 || s.Limit() != 0 {
		t.Errorf("everything fits: at %v of %v", s.Offset, s.Limit())
	}
}

func TestReveal(t *testing.T) {
	var s Scrollbar
	s.Resize(1000, 100)
	s.ScrollTo(500)
	for _, c := range []struct {
		name           string
		from, to, want float64
	}{
		{"above", 200, 220, 200},
		{"below", 290, 310, 210},
		{"already there", 250, 270, 210},
		{"larger than the view: its start", 400, 700, 400},
	} {
		if s.Reveal(c.from, c.to); s.Offset != c.want {
			t.Errorf("%s: %v, want %v", c.name, s.Offset, c.want)
		}
	}
}

func TestHandle(t *testing.T) {
	for _, c := range []struct {
		name                  string
		content, view, offset float64
		wantStart, wantLength float64
	}{
		{"half of it fits", 200, 100, 100, 50, 50},
		{"never too small to grab", 1e6, 100, 1e6, 76, 24},
		{"everything fits", 100, 100, 0, 0, 0},
		{"the view is smaller than the handle", 1000, 10, 1000, 0, 10},
		{"no view yet", 1000, 0, 0, 0, 0},
		{"less than no view", 1000, -20, 0, 0, 0},
	} {
		var s Scrollbar
		s.Resize(c.content, c.view)
		s.ScrollTo(c.offset)
		if start, length := s.Handle(); start != c.wantStart || length != c.wantLength {
			t.Errorf("%s: %v long at %v", c.name, length, start)
		}
	}
}

func TestDragging(t *testing.T) {
	var s Scrollbar
	s.Resize(400, 100) // the handle is 25 long
	s.Press(10)
	if !s.Dragging || s.Offset != 0 {
		t.Errorf("pressing the handle: dragging %v, at %v", s.Dragging, s.Offset)
	}
	if s.Drag(47.5); math.Abs(s.Offset-150) > 1e-9 {
		t.Errorf("dragging the handle halfway: %v", s.Offset)
	}
	if s.Drag(-50); s.Offset != 0 {
		t.Errorf("dragging past the start: %v", s.Offset)
	}
	if s.Press(100); s.Offset != 300 {
		t.Errorf("pressing beside the handle: %v", s.Offset)
	}
	s.Resize(400, 10) // the handle fills the track
	s.Press(5)
	if s.Drag(5); math.IsNaN(s.Offset) || s.Offset < 0 || s.Offset > s.Limit() {
		t.Errorf("without room to drag: %v", s.Offset)
	}
}
