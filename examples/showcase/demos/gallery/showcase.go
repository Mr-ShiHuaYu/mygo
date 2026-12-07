package gallery

import "github.com/egoist/mygo"

// Show returns the gallery's view: the toolkit's own window, with its
// sidebar of pages, its toolbar and the history of the pages visited. It
// shows whole rather than a page alone, since the pages are what its
// sidebar offers.
func Show(win *mygo.Window) func() {
	g := newGallery(pagePath("Controls"))
	// The languages its Languages page offers, as its main sets them.
	mygo.App.SetLanguages(galleryLanguages...)
	return g.view
}
