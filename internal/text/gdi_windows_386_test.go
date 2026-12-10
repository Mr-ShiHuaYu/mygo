//go:build windows && 386

package text

import "testing"

// TestXPFontFallback checks that a rune missing from XP's default SimSun
// (U+2212 minus, U+25BE chevron) is shaped with a fallback face that has it,
// instead of an empty .notdef box. Arial and Segoe UI have both; SimSun has
// neither. This is what made the counter's "−" button blank on Windows XP.
func TestXPFontFallback(t *testing.T) {
	e := newEngine().(*xpEngine)
	base := e.fontFor(Style{})
	if base == nil {
		t.Fatal("no default face loaded; are the XP fonts present?")
	}
	// U+2212 is absent from SimSun but present in Arial on every XP install.
	if base.covers('−') {
		t.Log("U+2212 already covered by the default face; nothing to fall back")
	} else {
		fb := e.faceForRune(base, '−')
		if fb == base || !fb.covers('−') {
			t.Error("U+2212: no fallback face found that has the glyph")
		} else {
			t.Logf("U+2212: fallback to face %q", fb.face.Font.Describe().Family)
		}
	}
}

// TestXPShapeMissingGlyph shapes a lone U+2212 and checks the glyph is not
// .notdef. HarfBuzz returns glyph ID 0 for a rune the face cannot draw.
func TestXPShapeMissingGlyph(t *testing.T) {
	e := newEngine().(*xpEngine)
	lines := e.shape([]rune{'−'}, Style{Size: 20}, nil, 0, false, false)
	// Dig into the shaped lines to confirm a real glyph. A .notdef has ID
	// 0; a fallback must give a non-zero ID.
	found := false
	for _, line := range lines {
		for _, run := range line.runs {
			for _, g := range run.glyphs {
				found = true
				if g.ID == 0 {
					t.Error("U+2212 shaped as .notdef (ID 0) on XP engine")
				}
			}
		}
	}
	if !found {
		t.Fatal("U+2212 produced no drawable glyph")
	}
}
