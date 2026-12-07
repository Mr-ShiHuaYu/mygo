package chartstreaming

import (
	"github.com/egoist/mygo"
)

// Show returns the example's view.
func Show(win *mygo.Window) func() {
	return newWaveform("polyline", 15000).view
}
