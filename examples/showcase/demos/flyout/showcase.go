package flyout

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Show draws the example in c, on a state it starts the first time and keeps
// after that.
//
// The example opens flyouts of its own, which need a window to be children
// of: w is the one it draws in. Without it the buttons that open one are
// disabled rather than closing a window that is not there — nil's Invalidate
// is what took the program down when they were clicked.
func Show(w *mygo.Window, c *ui.Context) {
	if shown == nil {
		shown = &app{note: ""}
	}
	shown.win = w
	shown.view(c)
}

// shown is the example's state, nil until it is first drawn.
var shown *app
