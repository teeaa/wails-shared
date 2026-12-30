package draw

// Scrollbar is one direction of an area that scrolls and draws its own bar. Everything is in the same unit, such as
// pixels, and the bar's track is as long as the view.
type Scrollbar struct {
	Offset   float64 // where the view starts in the content
	Content  float64
	View     float64
	Dragging bool    // set by Press. The app clears it when the button is released
	grab     float64 // where on the handle it was taken
}

const smallestHandle = 24

// Limit is the largest offset, or 0 if everything fits.
func (s *Scrollbar) Limit() float64 { return max(0, s.Content-s.View) }

// Resize sets the length of the content and of the view, and keeps the offset inside.
func (s *Scrollbar) Resize(content, view float64) {
	s.Content, s.View = content, max(0, view)
	s.ScrollTo(s.Offset)
}

// ScrollTo goes to an offset, or as close as there is content.
func (s *Scrollbar) ScrollTo(offset float64) { s.Offset = max(0, min(s.Limit(), offset)) }

// Reveal scrolls as little as possible to show a part of the content. Of a part larger than the view, it shows the start.
func (s *Scrollbar) Reveal(from, to float64) {
	if from < s.Offset {
		s.ScrollTo(from)
	} else if to > s.Offset+s.View {
		s.ScrollTo(min(from, to-s.View))
	}
}

// Handle is where on the track the handle starts and how long it is. The length is 0 if there is nothing to scroll.
func (s *Scrollbar) Handle() (start, length float64) {
	if s.Limit() == 0 {
		return 0, 0
	}
	length = min(s.View, max(smallestHandle, s.View*s.View/s.Content))
	return (s.View - length) * s.Offset / s.Limit(), length
}

// Press starts dragging from a point on the track. Beside the handle, the handle jumps there.
func (s *Scrollbar) Press(at float64) {
	start, length := s.Handle()
	s.Dragging, s.grab = true, at-start
	if at < start || at > start+length {
		s.grab = length / 2
		s.Drag(at)
	}
}

// Drag moves the handle with the pointer, after Press.
func (s *Scrollbar) Drag(at float64) {
	if _, length := s.Handle(); s.View > length {
		s.ScrollTo((at - s.grab) / (s.View - length) * s.Limit())
	}
}
