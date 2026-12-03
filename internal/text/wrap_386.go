//go:build windows && 386

package text

// Line breaking for the XP engine. DirectWrite, Core Text and Pango all
// find a text's line breaks themselves; on XP there is no such engine, so
// the rules a Chinese or Latin paragraph is broken by are here, in Go:
// after a space or a hyphen, between Han and Kana, and never before a rune
// that may not start a line nor after one that may not end it.

import (
	"strconv"
	"strings"
	"unicode"

	ot "github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/shaping"
)

// noBreakBefore are the runes that may not start a line: closing
// punctuation, closing brackets and quotes, and the small kana and
// iteration marks that attach to the rune before them.
func noBreakBefore(r rune) bool {
	switch r {
	case '，', '。', '、', '．', '！', '？', '；', '：', '）', '〕', '】', '」', '』',
		'〉', '》', '］', '｝', '〗', '〙', '〛', 'ー', '々', '〆', 'ぁ', 'ぃ', 'ぅ',
		'ぇ', 'ぉ', 'っ', 'ゃ', 'ゅ', 'ょ', 'ゎ', 'ァ', 'ィ', 'ゥ', 'ェ', 'ォ', 'ッ',
		'ャ', 'ュ', 'ョ', 'ヮ', '・', '～', '％', '‰', '℃', '…', '‥', '°',
		',', '.', '!', '?', ';', ':', ')', ']', '}', '%', '\u2019', '\u201d', '\u00bb':
		return true
	}
	return false
}

// noBreakAfter are the runes that may not end a line: opening brackets
// and quotes.
func noBreakAfter(r rune) bool {
	switch r {
	case '（', '〔', '【', '「', '『', '〈', '《', '［', '｛', '〖', '〘', '〚',
		'(', '[', '{', '$', '\u2018', '\u201c', '\u00ab':
		return true
	}
	return false
}

// wideBreak reports whether a rune is written without spaces, so that a
// line may break on either side of it: Han and Kana. Hangul is written
// with spaces, and is broken at them like Latin.
func wideBreak(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana)
}

// xpBreak returns the glyph index the line starting at glyph start should
// end at, given that glyph i is the first that does not fit: the last
// opportunity before it, or i itself for a word wider than the line. With
// wholeWords, only spaces and soft hyphens are opportunities, so that a
// word is never split.
func xpBreak(glyphs []Glyph, text []rune, start, i int, wholeWords bool) int {
	for k := i; k > start; k-- {
		if k >= len(glyphs) {
			continue
		}
		r := glyphs[k].Cluster
		if r <= 0 || r >= len(text) {
			continue
		}
		prev := text[r-1]
		if prev == softHyphen && !wholeWords {
			return k
		}
		if wholeWords {
			if prev == ' ' || prev == '\t' {
				return k
			}
			continue
		}
		if canBreakBetween(text, r) {
			return k
		}
	}
	if wholeWords {
		// Keeping words whole, a word wider than the line stays on it
		// rather than being split: the line overflows until a space.
		return start
	}
	return i
}

// canBreakBetween reports whether a line may end between text[r-1] and
// text[r].
func canBreakBetween(text []rune, r int) bool {
	if r <= 0 || r >= len(text) {
		return false
	}
	prev, cur := text[r-1], text[r]
	if prev == softHyphen {
		return true
	}
	if noBreakBefore(cur) || noBreakAfter(prev) {
		return false
	}
	switch prev {
	case ' ', '\t', '-', '\u2010', '/', '\u3001':
		return true
	}
	return wideBreak(prev) && wideBreak(cur)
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
