package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
)

// What a finger pressed or drags hears that the finger was taken away where
// the finger last was, as by a second finger that pinches or by the system,
// and no move to where the finger went down, to the window's corner or out
// of the window.
func TestFingerCanceledInPlace(t *testing.T) {
	cancels := map[string]func(tt *Tester){
		"canceled": func(tt *Tester) { tt.FingerCancel() },
		"second finger": func(tt *Tester) { // as internal/mobile tells it
			tt.e.event(platform.SurfaceEvent{Kind: platform.PointerUp, X: -1e6, Y: -1e6, Touch: true, Pointer: platform.PointerTouch, Canceled: true})
			tt.e.event(platform.SurfaceEvent{Kind: platform.PointerLeave, Touch: true})
			tt.Frame()
		},
	}
	for how, cancel := range cancels {
		for _, tc := range []struct {
			name string
			axes []style.Axis
			to   []Point
		}{
			{"resting", nil, nil},
			{"within the slop", nil, []Point{{203, 204}}},
			{"dragging down", []style.Axis{style.Vertical}, []Point{{200, 230}, {202, 280}, {203, 300}}},
			{"dragging across", []style.Axis{style.Horizontal}, []Point{{230, 200}, {300, 203}}},
		} {
			var heard []PointerEvent
			tt := NewTester(func() {
				Box().Style(style.Width(400), style.Height(400)).DragAxis(tc.axes...).
					OnPointer(func(ev PointerEvent) { heard = append(heard, ev) })
			}, 400, 400)
			last := Point{200, 200}
			tt.FingerDown(last)
			for _, p := range tc.to {
				tt.Advance(16 * time.Millisecond)
				tt.FingerMove(p)
				last = p
			}
			n := len(heard)
			cancel(tt)
			if got := heard[n:]; len(got) != 1 || got[0].Kind != PointerCancel || got[0].Window != last {
				for _, ev := range got {
					t.Logf("%v at %v", ev.Kind, ev.Window)
				}
				t.Errorf("%s, %s at %v: it hears the above, want a cancel there alone", tc.name, how, last)
			}
			tt.Close()
		}
	}
}
