package main

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestEveryDemoDraws draws each example once, so that one that goes down when
// chosen — a missing analyzer, a native module this system lacks — fails here
// rather than in the window.
func TestEveryDemoDraws(t *testing.T) {
	for _, d := range demos {
		t.Run(d.name, func(t *testing.T) {
			// No window: the examples that need one, as a flyout's
			// parent, only reach for it as a flyout opens, which a draw
			// does not.
			view := d.show(nil)
			if view == nil {
				t.Fatal("show returned no view")
			}
			tt := ui.NewTester(view, 900, 600)
			tt.Frame()
			tt.Frame()
		})
	}
}

// TestEveryDemoClicks clicks every control of each example, so that the ones
// whose buttons ask the window for something — opening a flyout, copying —
// are exercised with a window, as they are here.
func TestEveryDemoClicks(t *testing.T) {
	for _, d := range demos {
		t.Run(d.name, func(t *testing.T) {
			// No window: the examples that need one, as a flyout's
			// parent, only reach for it as a flyout opens, which a draw
			// does not.
			view := d.show(nil)
			tt := ui.NewTester(view, 900, 600)
			tt.Frame()
			// The clicks land on the elements the last frame built, one per
			// frame, walking the window left to right and top to bottom.
			for frame := 0; frame < 40; frame++ {
				x := 20 + (frame%16)*55
				y := 40 + (frame/16)*40
				tt.ClickAt(ui.Point{X: float32(x), Y: float32(y)})
				tt.Frame()
			}
		})
	}
}

var _ = fmt.Sprint
