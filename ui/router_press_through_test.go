package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// Going back, the page leaving slides over the one that shows again: a
// press or a scroll on what still shows of it reaches nothing of the page
// under it, and one beside it does.
func TestLeavingPageCovers(t *testing.T) {
	r := NewRouter("/list")
	r.Transition = PageSlide
	r.Animation = &Animation{Duration: 200 * time.Millisecond, Ease: Linear}
	clicks := 0
	scroll := NewScrollState()
	tt := NewTester(func() {
		r.View(func(rt *Route) {
			if rt.Match("/list") {
				ScrollView().TrackScroll(scroll).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
					Box().Style(style.Width(style.Fill), style.Height(900), style.NoShrink(true)).OnClick(func() { clicks++ })
				})
			} else {
				Box().Style(style.Width(style.Fill), style.Height(style.Fill)).OnClick(func() { t.Error("the page leaving is clicked") })
			}
		})
	}, 400, 300)
	defer tt.Close()
	left, right := Point{20, 150}, Point{300, 150} // of both pages, half gone
	r.Push("/list/1")
	tt.Advance(time.Second)
	r.Back()
	tt.Frame()
	tt.Advance(100 * time.Millisecond) // half of it has gone
	tt.ClickAt(right)
	tt.Wheel(right, 0, 50, true, 0)
	if clicks != 0 || scroll.Y() != 0 {
		t.Errorf("under the page leaving: %d clicks, scrolled %v", clicks, scroll.Y())
	}
	tt.ClickAt(left)
	if clicks != 1 {
		t.Errorf("beside the page leaving: %d clicks", clicks)
	}
	tt.Advance(time.Second)
	tt.ClickAt(right)
	if clicks != 2 {
		t.Errorf("gone, the page leaving still covers: %d clicks", clicks)
	}
	if n := len(tt.e.inertRoots) + len(tt.e.inertCovers); n != 0 {
		t.Errorf("%d pages gone are still held", n)
	}
}
