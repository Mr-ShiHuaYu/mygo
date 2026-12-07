package farm

// Show returns the example's view.
func Show() func() {
	return newFarm(true).view
}
