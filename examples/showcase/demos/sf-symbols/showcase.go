package sfsymbols

import (
	"github.com/egoist/mygo"
	sym "github.com/egoist/mygo/plugins/sfsymbols"
)

// Show returns the example's view.
func Show(win *mygo.Window) func() {
	return newGallery(sym.Names()).view
}
