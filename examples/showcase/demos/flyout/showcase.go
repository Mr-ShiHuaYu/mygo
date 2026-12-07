package flyout

// Show returns the example's view.
func Show() func() {
	return newApp().view
}
