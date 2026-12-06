//go:build windows && 386

package text

// Line breaking for the XP engine. DirectWrite, Core Text and Pango all
// find a text's line breaks themselves; on XP there is no such engine, so
// the breaks come from the same code the other engines fall back to:
// Unicode's line breaking algorithm (lineBreaks), with the breaks inside
// a word taken out for the languages that keep words whole, Korean's
// (keepWordsWhole).

import (
	"math"
	"strconv"
	"strings"

	ot "github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/segmenter"
	"github.com/go-text/typesetting/shaping"
)

// xpBreaks reports, for each rune of text and for its end, whether a line
// may break before it.
func xpBreaks(text []rune, style Style, spans []Span) []bool {
	var seg segmenter.Segmenter
	breaks := lineBreaks(&seg, nil, text)
	if keepsAnyWords(style.Lang, spans) {
		keepWordsWhole(breaks, text, style.Lang, spans)
	}
	return breaks
}

// xpBreak returns the glyph index the line starting at glyph start should
// end at, given that glyph i is the first that does not fit: the last
// break before it, or start when there is none, for the caller to decide
// between overflowing and splitting the word. With wholeWords, only
// spaces and soft hyphens are breaks, so that a word is never split.
func xpBreak(glyphs []Glyph, text []rune, breaks []bool, start, i int, wholeWords, rtl bool) int {
	// A space that does not fit ends the line: the spaces after a break
	// hang past its edge, and the caller keeps them on the line. Not in a
	// right-to-left line, whose glyphs run the other way.
	if !wholeWords && !rtl && i < len(glyphs) && xpSpace(text, glyphs[i]) {
		return i
	}
	for k := i; k > start; k-- {
		if k >= len(glyphs) {
			continue
		}
		r := glyphs[k].Cluster
		if r <= 0 || r >= len(text) {
			continue
		}
		if wholeWords {
			if prev := text[r-1]; prev == ' ' || prev == '\t' || prev == softHyphen {
				return k
			}
			continue
		}
		if r < len(breaks) && breaks[r] {
			return k
		}
	}
	return start
}

// xpWordWidth is how wide the word starting at glyph from is: up to the
// next break, without the spaces that end it, which hang past the edge.
func xpWordWidth(glyphs []Glyph, text []rune, breaks []bool, from int) float32 {
	var w float32
	for k := from; k < len(glyphs); k++ {
		if k > from {
			if r := glyphs[k].Cluster; r < len(breaks) && breaks[r] {
				break
			}
		}
		if !xpSpace(text, glyphs[k]) {
			w += glyphs[k].Advance
		}
	}
	return w
}

// xpAdvance is a glyph's advance: shaping's, in pixels, plus any letter
// spacing. A tab's is worked out per line, once the line knows where it
// has got to.
func xpAdvance(text []rune, g shaping.Glyph, letterSpacing float32) float32 {
	if r := g.ClusterIndex; r >= 0 && r < len(text) && text[r] == '\t' {
		return 0
	}
	// GDI gives a run's advances in whole pixels, and so does this: a
	// glyph's kerned advance is quantized, which keeps a line shaped on
	// its own as wide as the same line shaped inside its paragraph. The
	// alternative -- HarfBuzz's 1/64 pixels -- makes the two differ by a
	// kern pair at each chunk's first glyph, and a line that then breaks
	// one word apart.
	return float32(math.Round(float64(g.Advance)/64)) + letterSpacing
}

// xpTab reports whether a glyph is a tab.
func xpTab(text []rune, g Glyph) bool {
	r := g.Cluster
	return r >= 0 && r < len(text) && text[r] == '\t'
}

// xpTabAdvance is how far a tab at x reaches: to the next multiple of the
// tab stop, as a tab stop is a column grid and not a width.
func xpTabAdvance(x, tabStop float32) float32 {
	if tabStop <= 0 {
		return 0
	}
	rem := float32(math.Mod(float64(x), float64(tabStop)))
	if rem < 1e-3 {
		return tabStop
	}
	return tabStop - rem
}

// xpSpace reports whether a glyph draws a space, whose rune a break may
// hang at the end of a line.
func xpSpace(text []rune, g Glyph) bool {
	r := g.Cluster
	return r >= 0 && r < len(text) && (text[r] == ' ' || text[r] == '\t')
}

// xpFeatures parses a style's OpenType features, comma separated: a tag
// turns one on, and tag=value sets it, as "tnum, liga=0, salt=2".
func xpFeatures(s string) []shaping.FontFeature {
	if s == "" {
		return nil
	}
	var out []shaping.FontFeature
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		tag, value := part, 1
		if i := strings.IndexByte(part, '='); i >= 0 {
			tag = strings.TrimSpace(part[:i])
			if v, err := strconv.Atoi(strings.TrimSpace(part[i+1:])); err == nil {
				value = v
			}
		}
		if len(tag) == 0 || len(tag) > 4 {
			continue
		}
		out = append(out, shaping.FontFeature{Tag: ot.MustNewTag(tag), Value: uint32(value)})
	}
	return out
}
