package chartstreaming

// Show returns the example's view.
func Show() func() {
	return newWaveform("polyline", 15000).view
}
