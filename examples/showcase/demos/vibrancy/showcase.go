package vibrancy

import (
	"github.com/egoist/mygo"
)

// Show returns the example's view, embedded in the showcase window.
func Show(win *mygo.Window) func() {
	a := newApp(string(mygo.VibrancySidebar))
	a.embedded = true
	return a.view
}
