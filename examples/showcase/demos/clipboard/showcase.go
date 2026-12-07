package clipboard

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Show draws the example in c, on a state it starts the first time
// and keeps after that.
func Show(w *mygo.Window, c *ui.Context) {
	if shown == nil {
		shown = &demo{note: note{Title: "A portable note", Body: "Shared clipboard and drag representations."}}
	}
	shown.win = w
	shown.view(c)
}

// shown is the example's state, nil until it is first drawn.
var shown *demo

// refresh draws the note again, where there is a window to draw it in.
func (d *demo) refresh() {
	if d.win != nil {
		d.win.Invalidate()
	}
}
