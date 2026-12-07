package mayoi

// Show returns the example's view.
func Show() func() {
	return newMayoi(true).view
}
