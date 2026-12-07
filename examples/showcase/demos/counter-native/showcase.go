package counternative

import "github.com/egoist/mygo"

// Show returns the example's view: the counter its main hands the window.
func Show(win *mygo.Window) func() {
	return counter
}
