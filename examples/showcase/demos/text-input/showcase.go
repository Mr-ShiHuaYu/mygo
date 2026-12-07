package textinput

import (
	"github.com/egoist/mygo"
)

// Show returns the example's view.
func Show(win *mygo.Window) func() {
	return newField("Type here: é, 😀, العربية, עברית").view
}
