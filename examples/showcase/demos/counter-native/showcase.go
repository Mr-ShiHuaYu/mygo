package counternative

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Show draws the example in c, on a state it starts the first time
// and keeps after that.
func Show(_ *mygo.Window, c *ui.Context) {
	if shown == nil {
		shown = &counter{}
	}
	shown.view(c)
}

// shown is the example's state, nil until it is first drawn.
var shown *counter
