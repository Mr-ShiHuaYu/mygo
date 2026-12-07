package textinput

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Show draws the example in c, on a state it starts the first time and keeps
// after that.
//
// The example's own main starts its text under the caret and shapes it before
// the first frame; a field with neither a shaped layout nor a caret position
// is one the view cannot draw, and drawing it overflowed the stack.
func Show(_ *mygo.Window, c *ui.Context) {
	if shown == nil {
		shown = &field{text: "Type here: é, 😀, العربية, עברית"}
		end := ui.UTF16Len(shown.text)
		shown.selection = ui.TextInputSelection{Range: ui.TextInputRange{Start: end, End: end}}
		shown.shape()
	}
	shown.view(c)
}

// shown is the example's state, nil until it is first drawn.
var shown *field
