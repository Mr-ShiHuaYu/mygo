package piano

// Show returns the example's view.
func Show() func() {
	return newPiano().view
}
