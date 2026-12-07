package wind

import (
	"github.com/egoist/mygo"
	"math/rand/v2"
)

// Show returns the example's view.
func Show(win *mygo.Window) func() {
	return newApp(rand.Uint32()).view
}
