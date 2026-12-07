package vibrancy

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Show draws the example in c, on a state it starts the first time
// and keeps after that.
func Show(w *mygo.Window, c *ui.Context) {
	if shown == nil {
		shown = &app{}
	}
	shown.win = w
	shown.view(c)
}

// shown is the example's state, nil until it is first drawn.
var shown *app

// setVibrancy sets the window's material where there is a window.
func (a *app) setVibrancy(v mygo.Vibrancy) {
	if a.win != nil {
		a.win.SetVibrancy(v)
	}
}
