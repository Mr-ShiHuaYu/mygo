package markdownchat

// Show returns the example's view.
func Show() func() {
	return newChat().view
}
