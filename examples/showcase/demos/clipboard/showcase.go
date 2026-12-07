package clipboard

// Show returns the example's view.
func Show() func() {
	return newDemo().view
}
