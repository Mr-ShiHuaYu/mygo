package flyout

import (
	"github.com/egoist/mygo"
)

// Show returns the example's view, embedded in the showcase window.
func Show(win *mygo.Window) func() {
	a := newApp(win)
	a.embedded = true
	return a.view
}
