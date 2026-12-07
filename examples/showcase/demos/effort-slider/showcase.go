package effortslider

// Show returns the example's view.
func Show() func() {
	return newSlider().view
}
