package codeeditor

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Show draws the example in c, on a state it starts the first time
// and keeps after that.
func Show(_ *mygo.Window, c *ui.Context) {
	if shown == nil {
		shown = newCodeEditor()
	}
	shown.view(c)
}

// shown is the example's state, nil until it is first drawn.
var shown *app

func newCodeEditor() *app {
	a := &app{inline: "Words", selected: "server.go"}
	for _, s := range samples {
		a.files = append(a.files, newFile(s.name, s.text))
	}
	return a
}
