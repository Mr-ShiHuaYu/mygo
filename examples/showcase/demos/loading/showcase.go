package loading

// Show returns the example's view.
func Show() func() {
	return newGallery().view
}
