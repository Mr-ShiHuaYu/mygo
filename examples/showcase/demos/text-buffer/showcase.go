package textbuffer

// Show returns the example's view over a buffer of 100000 lines: what its
// main opens, without the window.
func Show() func() {
	return view(newState(100000))
}
