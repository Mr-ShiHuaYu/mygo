package piano

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Show draws the example in c, on a state it starts the first time
// and keeps after that.
func Show(w *mygo.Window, c *ui.Context) {
	if shown == nil {
		shown = newPiano()
	}
	shown.win = w
	shown.view(c)
}

// shown is the example's state, nil until it is first drawn.
var shown *piano

// update runs fn on the window where there is one: the showcase keeps the
// window, and the example runs inside it.
func (p *piano) update(fn func()) {
	if p.win != nil {
		p.win.Update(fn)
	}
}
