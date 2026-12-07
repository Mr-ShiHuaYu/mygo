package markdownchat

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Show draws the example in c, on a state it starts the first time
// and keeps after that.
func Show(w *mygo.Window, c *ui.Context) {
	if shown == nil {
		shown = &chat{}
	}
	shown.win = w
	shown.view(c)
}

// shown is the example's state, nil until it is first drawn.
var shown *chat

// update runs fn on the window where there is one.
func (app *chat) update(fn func()) {
	if app.win != nil {
		app.win.Update(fn)
	}
}
