package textinput

import (
	"github.com/egoist/mygo"
)

// Show returns the example's view.
func Show(win *mygo.Window) func() {
	// Keep the sample text to glyphs Windows XP's default SimSun face has.
	// XP ships no font with an emoji cmap, and SimSun has no Arabic or
	// Hebrew, so those runes shaped as invisible .notdef boxes on XP: the
	// field looked garbled and characters seemed impossible to delete
	// (they were there, just not drawn). Latin accents and CJK all draw.
	return newField("Type here: café, résumé, 世界, 你好").view
}
