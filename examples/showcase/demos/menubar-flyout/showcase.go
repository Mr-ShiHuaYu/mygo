package menubarflyout

import (
	"github.com/egoist/mygo"
)

// Show returns the example's view, embedded in the showcase window: a
// button opens the panel, so the example never touches the showcase's
// root background or expects a tray icon.
func Show(win *mygo.Window) func() {
	a := newApp()
	a.win = win
	a.embedded = true
	return a.showcaseView()
}
