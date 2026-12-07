package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestEveryDemoDraws draws each example once, so that one that panics when
// chosen — a nil analyzer, a window it does not have — fails here rather than
// in the window.
func TestEveryDemoDraws(t *testing.T) {
	for _, d := range demos {
		t.Run(d.name, func(t *testing.T) {
			// Each example keeps its state in a package variable, so this
			// draws the same one the window would.
			tt := ui.NewTester(func(c *ui.Context) { d.show(nil, c) }, 900, 600)
			tt.Frame()
			tt.Frame()
		})
	}
}

// TestEveryDemoClicks clicks every control of each example, so that the ones
// whose buttons ask the window for something — opening a flyout, invalidating
// — are exercised with no window to ask, as they are here.
func TestEveryDemoClicks(t *testing.T) {
	for _, d := range demos {
		t.Run(d.name, func(t *testing.T) {
			var frame int
			tt := ui.NewTester(func(c *ui.Context) { d.show(nil, c) }, 900, 600)
			tt.Frame()
			// The clicks land on the elements the last frame built, one per
			// frame, walking the window left to right and top to bottom.
			for frame = 0; frame < 40; frame++ {
				x := 20 + (frame%16)*55
				y := 40 + (frame/16)*40
				tt.ClickAt(float32(x), float32(y))
				tt.Frame()
			}
		})
	}
}
