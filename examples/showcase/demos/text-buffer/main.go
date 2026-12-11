// Text-buffer edits a document of 100,000 lines, kept in an indexed buffer
// (a rope) of which the editor lays out and paints only the lines in view:
// opening it, typing in it and scrolling through it cost what they do in a
// short one.
//
//	go run ./examples/text-buffer
package textbuffer

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func document(lines int) string {
	var source strings.Builder
	for i := range lines {
		// The editor draws in a monospace face (Courier New on XP), which
		// has Latin accents but no CJK, emoji or Arabic/Hebrew. Those runes
		// shaped as .notdef boxes that looked like undeletable garbage, so
		// keep the sample to glyphs this face actually has.
		fmt.Fprintf(&source, "Line %d: editable text, café, résumé, naïve\n", i+1)
	}
	return source.String()
}

var (
	page  = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(10))
	title = s.Of(s.FontSize(22), s.FontWeight(s.Bold))
	area  = s.Of(s.Grow(1), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(6), s.Overflow(s.Clip))
)

// view shows the buffer of st, and what it holds, which follows the edits.
func view(st *editor.State) func() {
	return func() {
		ui.Column().Style(page).Children(func() {
			ui.Text("Indexed text input").Style(title)
			ui.Text(func() string {
				v := st.Version()
				return fmt.Sprintf("%d lines · %d bytes · version %d", st.Buffer.LineCount(), st.Buffer.Len(), v)
			})
			editor.View(st).Style(area).Label("Document").Focus()
		})
	}
}

func newState(lines int) *editor.State {
	return &editor.State{Buffer: editor.NewBuffer(document(lines)), SoftWrap: true, LineNumbers: editor.LineNumbersOff}
}

