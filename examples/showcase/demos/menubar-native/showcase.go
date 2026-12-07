package menubarnative

// Show returns the example's view.
func Show() func() {
	return newNotes().view
}
