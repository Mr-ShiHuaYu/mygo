package textinput

// Show returns the example's view.
func Show() func() {
	return newField("Type here: é, 😀, العربية, עברית").view
}
