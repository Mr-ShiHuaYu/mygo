package textbuffer

import "github.com/egoist/mygo"

// Show returns the example's view over a buffer of 100000 lines: what its
// main opens, without the window.
func Show(win *mygo.Window) func() {
	return view(newState(100000))
}
