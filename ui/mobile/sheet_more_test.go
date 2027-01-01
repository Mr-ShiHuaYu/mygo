package mobile

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// sheetTester shows a sheet resting at detents, with a box labeled
// "content" filling it, and returns where the content's top is.
func sheetTester(open *ui.Signal[bool], detents []float32) (*ui.Tester, func() float32) {
	tt := ui.NewTester(func() {
		Sheet(open, SheetOptions{Detents: detents}, func() {
			ui.Box().Style(style.Width(style.Fill), style.Grow(1)).Label("content")
		})
	}, 400, 800)
	return tt, func() float32 {
		r, ok := tt.Find("content")
		if !ok {
			return -1
		}
		return r.Y
	}
}

// The window turned, a sheet stays open at its detent of the new height.
func TestSheetTurns(t *testing.T) {
	open := ui.NewSignal(true)
	tt, top := sheetTester(open, []float32{0.5, 1})
	advance(tt, 2*time.Second)
	tt.Resize(800, 300)
	tt.Frame()
	advance(tt, 2*time.Second)
	if !open.Peek() {
		t.Fatal("turned: it closed")
	}
	if y := top(); y < 130 || y > 170 {
		t.Errorf("turned: its content shows at %v of 300", y)
	}
}

// Opened again as it closes, it opens.
func TestSheetReopens(t *testing.T) {
	open := ui.NewSignal(true)
	tt, top := sheetTester(open, []float32{0.5})
	advance(tt, 2*time.Second)
	open.Set(false)
	tt.Frame()
	advance(tt, 50*time.Millisecond)
	open.Set(true)
	tt.Frame()
	advance(tt, 2*time.Second)
	if y := top(); !open.Peek() || y < 0 || y > 420 {
		t.Errorf("reopened: open %v, its content shows at %v", open.Peek(), y)
	}
}

// A sheet and a drawer opened from closed slide in from off the window,
// as they slide out closing, rather than showing at rest at once.
func TestOpensSliding(t *testing.T) {
	for _, drawer := range []bool{false, true} {
		open := ui.NewSignal(false)
		content := func() { ui.Box().Style(style.Width(style.Fill), style.Grow(1)).Label("content") }
		tt := ui.NewTester(func() {
			ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill))
			if drawer {
				Drawer(open, DrawerOptions{Width: 300}, content)
			} else {
				Sheet(open, SheetOptions{Detents: []float32{0.5}}, content)
			}
		}, 400, 800)
		tt.Frame()
		open.Set(true)
		tt.Frame()
		var path []ui.Rect
		for range 30 {
			r, _ := tt.Find("content")
			path = append(path, r)
			tt.Advance(16 * time.Millisecond)
		}
		first, rest := path[0], path[len(path)-1]
		if drawer && (first.X > -250 || rest.X < -1) || !drawer && (first.Y < 750 || rest.Y > 420) {
			t.Errorf("drawer %v: it went %v … %v", drawer, first, rest)
		}
		between := 0
		for _, r := range path {
			if r != first && r != rest {
				between++
			}
		}
		if between < 3 {
			t.Errorf("drawer %v: it showed %d frames on its way in", drawer, between)
		}
	}
}

// Dragged past its tallest detent, a sheet gives less and less, and its top
// never goes under the system's bar or out of the window.
func TestSheetHeldBelowTop(t *testing.T) {
	const bar = 59
	for _, tc := range []struct {
		detents []float32
		from    float32
	}{
		{[]float32{0.92}, 90},
		{[]float32{0.6, 0.92}, 350},
		{[]float32{0.3}, 590},
		{[]float32{1}, 20},
	} {
		open := ui.NewSignal(true)
		tt, top := sheetTester(open, tc.detents)
		tt.SetInsets(bar, 0, 34, 0)
		advance(tt, 2*time.Second)
		tallest := 800 * (1 - tc.detents[len(tc.detents)-1])
		const grabber = 17 // above the content
		tt.FingerDown(ui.Point{X: 200, Y: tc.from})
		was, step := top(), float32(0)
		for y := tc.from; y > -400; y -= 20 {
			tt.FingerMove(ui.Point{X: 200, Y: y})
			tt.Advance(16 * time.Millisecond)
			now := top()
			if now > was+0.01 {
				t.Fatalf("%v: the finger goes up, the sheet from %v to %v", tc.detents, was, now)
			}
			// Past its detent each step is shorter than the one before.
			if past := now < tallest+grabber-1; past && step > 0 && was-now > step+0.01 {
				t.Errorf("%v: past its detent it goes %v after %v", tc.detents, was-now, step)
			} else if past {
				step = was - now
			}
			was = now
		}
		if limit := min(tallest, bar) + grabber; was < limit-0.01 {
			t.Errorf("%v: pulled up, its content starts at %v, past %v", tc.detents, was, limit)
		}
		tt.FingerUp(ui.Point{X: 200, Y: -400})
		advance(tt, 2*time.Second)
		if y := top(); !open.Peek() || y < tallest+grabber-1 || y > tallest+grabber+1 {
			t.Errorf("%v: let go, open %v, its content starts at %v", tc.detents, open.Peek(), y)
		}
		tt.Close()
	}
}
