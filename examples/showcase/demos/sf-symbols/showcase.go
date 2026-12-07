package sfsymbols

import (
	sym "github.com/egoist/mygo/plugins/sfsymbols"
)

// Show returns the example's view.
func Show() func() {
	return newGallery(sym.Names()).view
}
