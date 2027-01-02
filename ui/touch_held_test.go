package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// A list inside what a finger drags the same way (DragAxis), as a sheet's,
// scrolls first, whether the finger moves at once or rests on it until it
// presses what is around the list. At the list's top a finger going down
// drags what is around it, both ways too.
func TestHeldFingerScrollsInsideDrag(t *testing.T) {
	for _, tc := range []struct {
		name          string
		scrolled, dy  float32
		scrolls, drag bool
	}{
		{"up from the top", 0, -60, true, false},
		{"up", 200, -60, true, false},
		{"down", 200, 60, true, false},
		{"down at the top", 0, 60, false, true},
	} {
		for _, rest := range []time.Duration{0, 150 * time.Millisecond} {
			scroll := NewScrollState()
			moved := false
			tt := NewTester(func() {
				Column().Style(style.Width(400), style.Height(400)).OnClick(func() {}).DragAxis(style.Vertical).
					OnPointer(func(ev PointerEvent) { moved = moved || ev.Kind == PointerMove && ev.Window.Y != 200 }).
					Children(func() {
						ScrollView().TrackScroll(scroll).Style(style.Width(style.Fill), style.Grow(1)).Children(func() {
							Box().Style(style.Height(2000), style.NoShrink(true))
						})
					})
			}, 400, 400)
			scroll.ScrollTo(0, tc.scrolled)
			tt.Frame()
			at := Point{200, 200}
			tt.FingerDown(at)
			tt.Advance(rest)
			for i := 1; i <= 6; i++ {
				tt.FingerMove(Point{at.X, at.Y + tc.dy*float32(i)/6})
				tt.Advance(16 * time.Millisecond)
			}
			if got := scroll.Y() != tc.scrolled; got != tc.scrolls {
				t.Errorf("%s, after %v: scrolled from %v to %v", tc.name, rest, tc.scrolled, scroll.Y())
			}
			if moved != tc.drag {
				t.Errorf("%s, after %v: drags what is around it: %v", tc.name, rest, moved)
			}
			tt.FingerUp(Point{at.X, at.Y + tc.dy})
			tt.Close()
		}
	}
}
