package piano

import (
	"github.com/egoist/mygo"
)

// Show returns the example's view.
func Show(win *mygo.Window) func() {
	return newPiano().view
}
