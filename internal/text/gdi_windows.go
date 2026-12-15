//go:build windows && 386

package text

// This is the Windows XP text engine. DirectWrite does not exist on XP, so
// glyphs are loaded from the system's OpenType fonts with go-text, shaped
// with HarfBuzz and rasterized with the project's own vector rasterizer.
// It implements the full engine interface, in Go alone, without any Vista+
// API.

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"unicode"

	"github.com/egoist/mygo/internal/scene"
	"github.com/egoist/mygo/internal/vec"
	"github.com/go-text/typesetting/di"
	font "github.com/go-text/typesetting/font"
	ot "github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/language"
	"github.com/go-text/typesetting/shaping"
	"golang.org/x/image/math/fixed"
	"golang.org/x/text/unicode/bidi"
)

// xpface is a loaded face, its units-per-em, its vertical metrics as
// fractions of the em, and a cache of mygo Fonts.
type xpface struct {
	face *font.Face
	upem float32
	// ascent, descent and lineGap are the font's vertical metrics, as
	// fractions of the em; descent is positive, below the baseline.
	ascent, descent, lineGap float32
	// underlineTop, underlineThick, strikeTop and strikeThick are the
	// decorations' offsets above the baseline and thicknesses, as
	// fractions of the em.
	underlineTop, underlineThick, strikeTop, strikeThick float32
	mu                                                   sync.Mutex
	cache                                                map[float32]*Font
}

// xpfamily is one loaded system font family.
type xpfamily struct {
	name       string
	monospaced bool
	faces      []*xpface
}

// xpEngine implements engine using system OpenType fonts on Windows XP.
type xpEngine struct {
	shapeScratch
	mu        sync.Mutex
	families  map[string]*xpfamily // lower-case family name
	appFonts  map[string]*xpfamily // the app's, by lower-case family name
	system    map[string]*xpfamily // the ones XP ships, for listing
	shaper    shaping.HarfbuzzShaper
	systemDir string
	outline   vec.Rasterizer
}

func newEngine() engine {
	e := &xpEngine{
		families: make(map[string]*xpfamily),
		appFonts: make(map[string]*xpfamily),
		system:   make(map[string]*xpfamily),
	}
	e.systemDir = os.Getenv("WINDIR")
	if e.systemDir == "" {
		e.systemDir = `C:\Windows`
	}
	e.loadSystemFonts()
	return e
}

// Font files XP ships (or commonly has). SimSun covers Chinese, Arial Latin.
var xpFontNames = []struct {
	file   string
	family string
}{
	{"simsun.ttc", "SimSun"},
	{"simhei.ttf", "SimHei"},
	{"arial.ttf", "Arial"},
	{"arialbd.ttf", "Arial"},
	{"ariali.ttf", "Arial"},
	{"arialbi.ttf", "Arial"},
	{"times.ttf", "Times New Roman"},
	{"timesbd.ttf", "Times New Roman"},
	{"cour.ttf", "Courier New"},
	{"msyh.ttf", "Microsoft YaHei"},
}

// addSystemFaces adds the faces of a family XP ships: they are looked up
// and listed among the system's.
func (e *xpEngine) addSystemFaces(family string, faces ...*font.Face) {
	e.addFaces(family, faces...)
	e.mu.Lock()
	e.system[strings.ToLower(family)] = e.families[strings.ToLower(family)]
	e.mu.Unlock()
}

func (e *xpEngine) addFaces(family string, faces ...*font.Face) {
	key := strings.ToLower(family)
	fam := e.families[key]
	if fam == nil {
		fam = &xpfamily{name: family}
		e.families[key] = fam
	}
	for _, f := range faces {
		xf := &xpface{face: f, upem: float32(f.Font.Upem())}
		xf.measure()
		fam.faces = append(fam.faces, xf)
	}
}

// measure reads the face's metrics, as fractions of the em, falling back
// to the em box for the fonts that lack them.
func (xf *xpface) measure() {
	upem := xf.upem
	if upem <= 0 {
		upem = 1000
		xf.upem = upem
	}
	xf.ascent, xf.descent, xf.lineGap = 0.88, 0.12, 0.0
	if ext, ok := xf.face.FontHExtents(); ok {
		if ext.Ascender > 0 {
			xf.ascent = ext.Ascender / upem
		}
		if d := -ext.Descender / upem; d > 0 {
			xf.descent = d
		}
		if ext.LineGap > 0 {
			xf.lineGap = ext.LineGap / upem
		}
	}
	// GDI's own defaults, which XP's fonts agree with: a thin line a
	// tenth of an em below the baseline, and a strike a third above it.
	xf.underlineTop, xf.underlineThick = 0.10, 0.05
	if v := xf.face.LineMetric(font.UnderlinePosition); v != 0 {
		xf.underlineTop = -v / upem
	}
	if v := xf.face.LineMetric(font.UnderlineThickness); v > 0 {
		xf.underlineThick = v / upem
	}
	if xf.underlineThick < 0.02 {
		xf.underlineThick = 0.05
	}
	xf.strikeTop, xf.strikeThick = 0.33, xf.underlineThick
	if v := xf.face.LineMetric(font.StrikethroughPosition); v > 0 {
		xf.strikeTop = v / upem
	}
	if v := xf.face.LineMetric(font.StrikethroughThickness); v > 0 {
		xf.strikeThick = v / upem
	}
}

// systemFont is one of the system's font files, decoded once for the
// whole process. Its Font is read-only and safe for concurrent use, while
// the Face over it is not: a Face caches extents, a rune-to-glyph map and a
// ppem, so each engine wraps the shared Font in its own Face.
type systemFont struct {
	family string
	fonts  []*font.Font
}

// xpSystemFonts holds the system's fonts as decoded, once. Decoding them
// costs about 120 MB of heap (simsun.ttc and simhei.ttf are 20 MB of file;
// their tables are far larger in memory), and an engine is made for every
// text.System New makes, of which a test suite makes hundreds: decoding
// per engine exhausted a 32-bit address space (#XP-386). The Fonts are
// read-only once decoded, so every engine shares them.
var xpSystemFonts = struct {
	once sync.Once
	list []systemFont
}{}

// loadSystemFonts decodes the system's font files once per process, and
// gives the engine its own Faces over them.
func loadSystemFonts(dir string) []systemFont {
	xpSystemFonts.once.Do(func() {
		for _, n := range xpFontNames {
			data, err := os.ReadFile(filepath.Join(dir, n.file))
			if err != nil {
				continue
			}
			r := bytes.NewReader(data)
			if strings.HasSuffix(strings.ToLower(n.file), ".ttc") {
				faces, err := font.ParseTTC(r)
				if err != nil {
					continue
				}
				sf := systemFont{family: n.family}
				for _, f := range faces {
					sf.fonts = append(sf.fonts, f.Font)
				}
				if len(sf.fonts) > 0 {
					xpSystemFonts.list = append(xpSystemFonts.list, sf)
				}
			} else {
				face, err := font.ParseTTF(r)
				if err != nil {
					continue
				}
				xpSystemFonts.list = append(xpSystemFonts.list,
					systemFont{family: n.family, fonts: []*font.Font{face.Font}})
			}
		}
	})
	return xpSystemFonts.list
}

func (e *xpEngine) loadSystemFonts() {
	dir := filepath.Join(e.systemDir, "Fonts")
	for _, sf := range loadSystemFonts(dir) {
		// A Face per engine over the shared Font: the Font is the decoded
		// file a second engine must not pay for again, the Face is the
		// small, mutable view of it that must not be shared.
		faces := make([]*font.Face, len(sf.fonts))
		for i, f := range sf.fonts {
			faces[i] = font.NewFace(f)
		}
		e.addSystemFaces(sf.family, faces...)
	}
}

// fontFor resolves the first family of style that is loaded, defaulting to
// the UI font.
func (e *xpEngine) fontFor(style Style) *xpface {
	families := strings.Split(style.Family, ",")
	if style.Family == "" {
		families = []string{"SimSun", "Arial"}
	}
	for _, fam := range families {
		fam = strings.Trim(strings.TrimSpace(fam), `"'`)
		switch fam {
		case "", "system-ui", "sans-serif":
			fam = "SimSun"
		case "monospace":
			fam = "Courier New"
		}
		if f := e.pickFamily(fam, style.weight(), style.Italic); f != nil {
			return f
		}
	}
	for _, fam := range e.families {
		if len(fam.faces) > 0 {
			return fam.faces[0]
		}
	}
	return nil
}

// runRange is the runes the glyphs [start, end) of a shaped line hold: the
// least and the greatest rune their clusters name, as a half-open range.
//
// A left-to-right run's clusters ascend and a right-to-left run's descend,
// so which end of the run holds its first rune differs with the direction;
// the least and greatest cluster are its first and last rune either way.
// Reading the pair as left to right is what gave a right-to-left line the
// last rune alone — שלום came out as the range 3..4 — and every caret in
// such a line stood at that one place (#XP-386).
//
// A run ends one past its last rune, at the next cluster, which is the
// last glyph's own where the run ends the line.
func runRange(glyphs []Glyph, start, end int) (from, to int) {
	lo, hi := -1, -1
	for _, g := range glyphs[start:end] {
		if g.Cluster < 0 {
			continue // the ellipsis, which stands for no rune of its own
		}
		if lo < 0 || g.Cluster < lo {
			lo = g.Cluster
		}
		if g.Cluster > hi {
			hi = g.Cluster
		}
	}
	if lo < 0 {
		return 0, 0
	}
	return lo, hi + 1
}

// pickFamily returns the face of a family closest to a style: the one
// whose weight and style match, and failing both, the one that matches
// the weight, as DirectWrite picks.
func (e *xpEngine) pickFamily(name string, weight int, italic bool) *xpface {
	fam := e.families[strings.ToLower(name)]
	if fam == nil || len(fam.faces) == 0 {
		return nil
	}
	wantBold := weight >= 600
	best, bestScore := fam.faces[0], -1
	for _, f := range fam.faces {
		d := f.face.Font.Describe()
		score := 0
		if (d.Aspect.Weight >= 600) == wantBold {
			score += 2
		}
		if (d.Aspect.Style != font.StyleNormal) == italic {
			score++
		}
		if score > bestScore {
			best, bestScore = f, score
		}
	}
	return best
}

func (e *xpEngine) font(style Style) *Font {
	size := style.FontSize()
	if f := e.fontFor(style); f != nil {
		return e.fontOf(f, size)
	}
	return &Font{Size: size, Ascent: size * 0.8, Descent: size * 0.2}
}

// fontOf caches a *Font per (face,size) so glyphs and layouts share it.
func (e *xpEngine) fontOf(xf *xpface, size float32) *Font {
	xf.mu.Lock()
	defer xf.mu.Unlock()
	if xf.cache == nil {
		xf.cache = make(map[float32]*Font)
	}
	if f, ok := xf.cache[size]; ok {
		return f
	}
	f := &Font{
		Size:           size,
		Ascent:         size * xf.ascent,
		Descent:        size * xf.descent,
		LineGap:        size * xf.lineGap,
		data:           xf,
		underlineTop:   size * xf.underlineTop,
		underlineThick: size * xf.underlineThick,
		strikeTop:      size * xf.strikeTop,
		strikeThick:    size * xf.strikeThick,
	}
	xf.cache[size] = f
	return f
}

// fontCount is how many Fonts the engine holds: one for each size of each
// face it laid out. A frame that animates a size makes one a frame, and
// the System lets them all go once they pass its budget.
func (e *xpEngine) fontCount() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	n := 0
	for _, fams := range []map[string]*xpfamily{e.families, e.appFonts, e.system} {
		for _, fam := range fams {
			for _, xf := range fam.faces {
				xf.mu.Lock()
				n += len(xf.cache)
				xf.mu.Unlock()
			}
		}
	}
	return n
}

// forgetFonts lets go of the Fonts made so far. The faces stay: they are
// the system's own font files, read once, and the caches fill again as
// text is laid out.
func (e *xpEngine) forgetFonts() {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, fams := range []map[string]*xpfamily{e.families, e.appFonts, e.system} {
		for _, fam := range fams {
			for _, xf := range fam.faces {
				xf.mu.Lock()
				clear(xf.cache)
				xf.mu.Unlock()
			}
		}
	}
}

// releaseFonts has nothing to release: a Font's face is a Go object over
// bytes the system owns.
func (e *xpEngine) releaseFonts() {}

// piece is a run of the paragraph's runes shaped at once: one style's.
type piece struct {
	from, to int
	style    Style
}

// piecesOf splits the text where its style changes, as spans set it.
func piecesOf(text []rune, style Style, spans []Span) []piece {
	if len(spans) == 0 {
		return []piece{{0, len(text), style}}
	}
	var out []piece
	for i := 0; i < len(text); {
		end, st := len(text), style
		if k := spanIndex(spans, i); k < len(spans) {
			end = min(spans[k].End, len(text))
			st = spans[k].style(style)
		}
		if end <= i { // a span that ends where it starts covers nothing
			end = i + 1
		}
		if n := len(out); n > 0 && out[n-1].style == st && out[n-1].to == i {
			out[n-1].to = end
		} else {
			out = append(out, piece{i, end, st})
		}
		i = end
	}
	return out
}

// objectAt reports whether rune i is an inline object, with the width of
// its box and the rune just past it when it is.
func objectAt(spans []Span, i int) (box float32, end int, ok bool) {
	if k := spanIndex(spans, i); k < len(spans) && spans[k].ObjectWidth > 0 {
		return spans[k].ObjectWidth, spans[k].End, true
	}
	return 0, 0, false
}

// nextObject returns where the first inline object after rune i starts, or
// -1 when the rest of the paragraph is text.
func nextObject(spans []Span, i int) int {
	for k := spanIndex(spans, i); k < len(spans); k++ {
		if spans[k].ObjectWidth > 0 && spanStart(spans, k) >= i {
			return spanStart(spans, k)
		}
	}
	return -1
}

// bidiRun is a stretch of one paragraph at one direction, as the Unicode
// bidirectional algorithm splits it. The XP engine has no DirectWrite to
// do this for it: it shapes each run at its own direction, and lays a
// right-to-left run's glyphs down in reverse.
type bidiRun struct {
	from, to int // runes of the paragraph
	rtl      bool
}

// bidiRuns splits text with the Unicode bidirectional algorithm. It
// returns nil when the text is one left-to-right run, which needs no
// splitting: the common case costs no allocation beyond the parse.
func bidiRuns(text []rune) []bidiRun {
	if !hasRTLRunes(text) {
		return nil
	}
	var p bidi.Paragraph
	if _, err := p.SetString(string(text)); err != nil {
		return nil
	}
	ord, err := p.Order()
	if err != nil {
		return nil
	}
	n := ord.NumRuns()
	if n <= 1 {
		return nil
	}
	runs := make([]bidiRun, 0, n)
	for i := 0; i < n; i++ {
		r := ord.Run(i)
		start, end := r.Pos()
		// Pos reports the run's runes as a half-open range over the
		// paragraph: end is the last rune's index, not one past it.
		end++
		if start < 0 || end > len(text) || start >= end {
			continue
		}
		runs = append(runs, bidiRun{from: start, to: end, rtl: r.Direction() == bidi.RightToLeft})
	}
	if len(runs) <= 1 {
		return nil
	}
	return runs
}

// hasRTLRunes reports whether text holds a rune of a right-to-left script,
// the only thing that can make the bidirectional algorithm split it. Text
// without one is one left-to-right run, which the caller shapes whole.
func hasRTLRunes(text []rune) bool {
	for _, r := range text {
		if unicode.In(r, unicode.Hebrew, unicode.Arabic, unicode.Syriac,
			unicode.Thaana, unicode.Nko, unicode.Samaritan, unicode.Mandaic, unicode.Adlam) {
			return true
		}
	}
	return false
}

// rtlAt reports whether the run containing rune i of runs is right to
// left, for a paragraph split at d: splitAt gives a run per piece, and a
// piece's runes are its own.
func rtlAt(runs []bidiRun, from, i int) bool {
	at := from + i
	for _, r := range runs {
		if at >= r.from && at < r.to {
			return r.rtl
		}
	}
	return false
}

// shape shapes one paragraph: HarfBuzz for the glyphs of each run of one
// style, then the line breaks of wrap_386.go to fit the width.
// covers reports whether the face has a glyph for r. SimSun, XP's default
// UI font, lacks some symbols (U+2212 minus) that Arial and Segoe UI have;
// a rune absent from the face shapes as .notdef, a blank box.
func (xf *xpface) covers(r rune) bool {
	if xf == nil || xf.face == nil {
		return false
	}
	_, ok := xf.face.Font.NominalGlyph(r)
	return ok
}

// runCovered reports whether face can draw every rune of text[from:to].
func (e *xpEngine) runCovered(face *xpface, text []rune, from, to int) bool {
	for i := from; i < to; i++ {
		if !face.covers(text[i]) {
			return false
		}
	}
	return true
}

// faceForRune returns a face other than base that can draw r when base
// lacks its glyph; otherwise it returns base. XP's fonts cover different
// scripts (Courier New has no Chinese, SimSun has no U+2212 minus), so a
// rune absent from the style's face falls back to the first XP font that
// has it, then to the app's registered fonts and any other loaded family.
// Without this, Chinese text in a monospace style (a TextArea or input's
// placeholder, say) draws as .notdef boxes on the 386 engine, which
// DirectWrite's system font fallback does on newer Windows.
func (e *xpEngine) faceForRune(base *xpface, r rune) *xpface {
	if base.covers(r) {
		return base
	}
	for _, nf := range xpFontNames {
		if fam := e.families[strings.ToLower(nf.family)]; fam != nil {
			for _, f := range fam.faces {
				if f != base && f.covers(r) {
					return f
				}
			}
		}
	}
	// Fonts the app registered, and any other loaded family, in a stable
	// order so equal runs pick the same face.
	seen := map[*xpfamily]bool{}
	for _, fams := range []map[string]*xpfamily{e.appFonts, e.families} {
		keys := make([]string, 0, len(fams))
		for k := range fams {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fam := fams[k]
			if fam == nil || seen[fam] {
				continue
			}
			seen[fam] = true
			for _, f := range fam.faces {
				if f != base && f.covers(r) {
					return f
				}
			}
		}
	}
	return base
}

// shapeRun shapes text[from:to] with one face and appends its glyphs.
func (e *xpEngine) shapeRun(glyphs []Glyph, text []rune, from, to int, xf *xpface, size float32, runDir di.Direction, st Style, rtl bool) []Glyph {
	if to <= from || xf == nil {
		return glyphs
	}
	ppem := uint16(math.Round(float64(size)))
	if ppem < 1 {
		ppem = 1
	}
	xf.face.SetPpem(ppem, ppem)
	f := e.fontOf(xf, size)
	out := e.shaper.Shape(shaping.Input{
		Text:         text,
		RunStart:     from,
		RunEnd:       to,
		Direction:    runDir,
		Face:         xf.face,
		Size:         fixed.Int26_6(math.Round(float64(size) * 64)),
		Language:     language.NewLanguage(st.Lang),
		FontFeatures: xpFeatures(st.Features),
	})
	for _, g := range out.Glyphs {
		glyphs = append(glyphs, Glyph{
			Font:    f,
			ID:      uint32(g.GlyphID),
			Size:    size,
			X:       0,
			Y:       0,
			Advance: xpAdvance(text, g, st.LetterSpacing),
			Cluster: g.ClusterIndex,
			Runes:   0,
			RTL:     rtl,
		})
	}
	return glyphs
}

func (e *xpEngine) shape(text []rune, style Style, spans []Span, width float32, rtl, wholeWords bool) []shapedLine {
	if len(text) == 0 {
		return nil
	}
	// The layout works out how far a tab reaches (Style.TabSize spaces of
	// the font); the glyph's advance follows from where the line has got
	// to, which only the line knows.
	tabStop := style.tabStop
	// Fresh slices: the layout keeps what shape returns while it shapes
	// again (an ellipsis, a narrower line), so reusing a scratch buffer
	// would overwrite lines it still draws.
	var glyphs []Glyph
	bidiSplit := bidiRuns(text)
	for _, p := range piecesOf(text, style, spans) {
		xf := e.fontFor(p.style)
		if xf == nil {
			continue
		}
		size := p.style.FontSize()
		ppem := uint16(math.Round(float64(size)))
		if ppem < 1 {
			ppem = 1
		}
		xf.face.SetPpem(ppem, ppem)
		f := e.fontOf(xf, size)
		for at := p.from; at < p.to; {
			// The direction of this stretch: the paragraph's, unless the
			// bidirectional algorithm found a run of the other one here.
			// Each run shapes at its own direction, and its glyphs are
			// laid down in reverse, which is what makes Hebrew and
			// Arabic read right to left through the Latin around them.
			runRTL := rtl
			segEnd := p.to
			if bidiSplit != nil {
				runRTL = rtlAt(bidiSplit, 0, at)
				for _, r := range bidiSplit {
					if at >= r.from && at < r.to {
						segEnd = min(r.to, p.to)
						break
					}
				}
			}
			runDir := di.DirectionLTR
			if runRTL {
				runDir = di.DirectionRTL
			}
			// An inline object is not a glyph of the font: its span says
			// how wide its box is, and the line makes room for that, not
			// for whatever the font draws in place of the rune. Shaping
			// the placeholder rune would measure its .notdef box and the
			// line would break in the wrong place, so the object gets a
			// glyph of its own and the text around it is shaped without
			// it.
			if box, end, ok := objectAt(spans, at); ok {
				glyphs = append(glyphs, Glyph{
					Font:    f,
					Size:    size,
					Advance: box,
					Cluster: at,
					RTL:     runRTL,
					Object:  true,
				})
				at = min(max(end, at+1), p.to)
				continue
			}
			end := segEnd
			if next := nextObject(spans, at); next >= 0 && next < end {
				end = next
			}
			// Shape the run with one face when it covers every rune, as it
			// normally does; kerning and ligatures then work as before. Only
			// when a rune is missing do we split, giving that rune a face
			// that has it (SimSun lacks U+2212, which Arial has), so it
			// draws instead of an empty .notdef box.
			if e.runCovered(xf, text, at, end) {
				glyphs = e.shapeRun(glyphs, text, at, end, xf, size, runDir, p.style, runRTL)
			} else {
				seg := at
				face := e.faceForRune(xf, text[at])
				for i := at + 1; i < end; i++ {
					if next := e.faceForRune(xf, text[i]); next != face {
						glyphs = e.shapeRun(glyphs, text, seg, i, face, size, runDir, p.style, runRTL)
						seg, face = i, next
					}
				}
				// The last stretch runs to end; shape it too.
				glyphs = e.shapeRun(glyphs, text, seg, end, face, size, runDir, p.style, runRTL)
			}
			at = end
		}
	}
	if len(glyphs) == 0 {
		return nil
	}

	// Break the glyphs into lines: the rune a glyph starts says where a
	// line may end, as the shaping gave it back. A line as wide as the
	// width fits it: the layout summed the same advances and may come out
	// a rounding under them.
	wrapAt := width
	if width > 0 {
		wrapAt = width + 1e-3
	}
	var breaks []int
	if width > 0 {
		// Where a line may break at all: the paragraph's, once, rather
		// than a scan back through every candidate at each overflow.
		legal := xpBreaks(text, style, spans)
		start, pen := 0, float32(0)
		for i := 0; i < len(glyphs); i++ {
			adv := glyphs[i].Advance
			if tabStop > 0 && xpTab(text, glyphs[i]) {
				adv = xpTabAdvance(pen, tabStop)
			}
			if pen+adv > wrapAt && i > start {
				at := xpBreak(glyphs, text, legal, start, i, wholeWords, rtl)
				if at <= start {
					// No break inside what precedes. A word wider than a
					// line breaks at i anyway, as CSS's overflow-wrap has
					// it; one that fits on a line of its own lets this
					// line overflow to its end instead of splitting the
					// word, as the languages that keep words whole wrap.
					// Words kept whole never split at all.
					if wholeWords {
						at = 0
					} else if xpWordWidth(glyphs, text, legal, start) > wrapAt+1 {
						at = i
					} else {
						at = 0
					}
				}
				if at > start {
					// The spaces after the break hang past the line's
					// edge: they stay on this line so the next one starts
					// at a word, and the layout leaves them out of its
					// width.
					for at < len(glyphs) && xpSpace(text, glyphs[at]) {
						at++
					}
					breaks = append(breaks, at)
					start, pen = at, 0
					for k := at; k < len(glyphs) && k < i; k++ {
						pen += glyphs[k].Advance
					}
				}
			}
			pen += adv
		}
	}

	var lines []shapedLine
	line := func(from, to int) {
		x := float32(0)
		for k := from; k < to; k++ {
			if tabStop > 0 && xpTab(text, glyphs[k]) {
				glyphs[k].Advance = xpTabAdvance(x, tabStop)
			}
			glyphs[k].X = x
			x += glyphs[k].Advance
		}
		// A line holds a run per font: a span of another size or family
		// draws its own glyphs, and the line makes room for them.
		var runs []shapedRun
		for start := from; start < to; {
			end := start + 1
			for end < to && glyphs[end].Font == glyphs[start].Font {
				end++
			}
			runeFrom, runeTo := runRange(glyphs, start, end)
			runs = append(runs, shapedRun{font: glyphs[start].Font, start: runeFrom, end: runeTo, glyphs: glyphs[start:end]})
			start = end
		}
		if len(runs) == 0 {
			return
		}
		// The line spans every run it holds, whichever direction its
		// glyphs run in: a right-to-left line's runs come in the order
		// its glyphs do, which is the reverse of its runes' (#XP-386).
		lineFrom, lineTo := runs[0].start, runs[0].end
		for _, r := range runs[1:] {
			lineFrom, lineTo = min(lineFrom, r.start), max(lineTo, r.end)
		}
		lines = append(lines, shapedLine{start: lineFrom, end: lineTo, runs: runs})
	}
	prev := 0
	for _, b := range breaks {
		if b <= prev || b >= len(glyphs) {
			continue
		}
		line(prev, b)
		prev = b
	}
	line(prev, len(glyphs))
	return lines
}

// glyph rasterizes a glyph with go-text's outline and our vector rasterizer.
func (e *xpEngine) glyph(f *Font, id uint32, scale, dx float32, shade Shade, subpixel bool) bitmap {
	xf, ok := f.data.(*xpface)
	if !ok || xf == nil || xf.upem <= 0 {
		return bitmap{}
	}
	outline, ok := xf.face.GlyphDataOutline(font.GID(id))
	if !ok {
		return bitmap{}
	}
	// scale is device pixels per DIP, so the em is f.Size of them.
	em := f.Size * scale
	if em <= 0 {
		return bitmap{}
	}
	s := em / xf.upem

	minX, minY := float32(math.MaxFloat32), float32(math.MaxFloat32)
	maxX, maxY := float32(-math.MaxFloat32), float32(-math.MaxFloat32)
	for _, seg := range outline.Segments {
		for _, p := range seg.ArgsSlice() {
			x, y := float32(p.X)*s+dx, -float32(p.Y)*s
			if x < minX {
				minX = x
			}
			if y < minY {
				minY = y
			}
			if x > maxX {
				maxX = x
			}
			if y > maxY {
				maxY = y
			}
		}
	}
	if minX > maxX || minY > maxY {
		return bitmap{}
	}
	left := int(math.Floor(float64(minX)))
	top := int(math.Floor(float64(minY)))
	w := int(math.Ceil(float64(maxX))) - left + 1
	h := int(math.Ceil(float64(maxY))) - top + 1
	if w <= 0 || h <= 0 || w > 512 || h > 512 {
		return bitmap{}
	}

	px := func(p ot.SegmentPoint) (float32, float32) {
		return float32(p.X)*s + dx - float32(left), -float32(p.Y)*s - float32(top)
	}
	e.outline.Reset(w, h)
	for _, seg := range outline.Segments {
		args := seg.ArgsSlice()
		switch seg.Op {
		case ot.SegmentOpMoveTo:
			x, y := px(args[0])
			e.outline.MoveTo(x, y)
		case ot.SegmentOpLineTo:
			x, y := px(args[0])
			e.outline.LineTo(x, y)
		case ot.SegmentOpQuadTo:
			x1, y1 := px(args[0])
			x2, y2 := px(args[1])
			e.outline.QuadTo(x1, y1, x2, y2)
		case ot.SegmentOpCubeTo:
			x1, y1 := px(args[0])
			x2, y2 := px(args[1])
			x3, y3 := px(args[2])
			e.outline.CubeTo(x1, y1, x2, y2, x3, y3)
		}
	}
	e.outline.ClosePath()
	pix := make([]byte, w*h)
	e.outline.Mask(pix, w)
	return bitmap{left: left, top: top, w: w, h: h, pix: pix}
}

func (e *xpEngine) positions(f *Font, scale float32, subpixel bool) (int, bool) { return 1, true }

func (e *xpEngine) baseline(y float32) float32 { return float32(math.Round(float64(y))) }

// decorate places underlines and strikethroughs as GDI does: run by run
// along their advances, an underline at its font's offset below the
// baseline and a strikethrough at its own above it, both on whole pixels
// and as thick as the font says.
func (e *xpEngine) decorate(r decoRange) []Stroke {
	s := r.scale
	base := r.baseline() * s
	var out []Stroke
	r.runs(func(f *Font, i, j int) {
		x0, x1 := r.span(i, j)
		var top, thick float32
		if r.d == Underline {
			top = float32(math.Round(float64(base))) + float32(math.Round(float64(f.underlineTop*s)))
			thick = f.underlineThick * s
		} else {
			top = base - f.strikeTop*s
			thick = f.strikeThick * s
		}
		if thick < 1 {
			thick = 1
		}
		bottom := float32(math.Round(float64(top + thick)))
		top = float32(math.Round(float64(top)))
		if bottom <= top {
			bottom = top + 1
		}
		out = append(out, Stroke{X0: (r.x + x0) * s, X1: (r.x + x1) * s, Top: top, Bottom: bottom})
	})
	return out
}

func (e *xpEngine) join() bool { return false }

func (e *xpEngine) textParams() (scene.TextParams, bool) { return scene.TextParams{}, false }

func (e *xpEngine) register(data []byte, family string) error {
	face, err := font.ParseTTF(bytes.NewReader(data))
	if err != nil {
		return err
	}
	key := family
	if key == "" {
		key = face.Font.Describe().Family
	}
	// The face goes under the family the app gives, and under its own too:
	// asking for the font's family finds every face registered, whatever
	// family the app filed it under. Only the app's name is listed as a
	// family of the app's.
	names := []string{key}
	own := face.Font.Describe().Family
	if own != "" && !strings.EqualFold(own, key) {
		names = append(names, own)
	}
	e.mu.Lock()
	lower := strings.ToLower(key)
	fam := e.appFonts[lower]
	if fam == nil {
		fam = &xpfamily{name: key, monospaced: xpMonospaced(face)}
		e.appFonts[lower] = fam
	}
	xf := &xpface{face: face, upem: float32(face.Font.Upem())}
	xf.measure()
	fam.faces = append(fam.faces, xf)
	e.mu.Unlock()
	for _, n := range names {
		e.addFaces(n, face)
	}
	return nil
}

func (e *xpEngine) appFamilies() []FontFamily {
	e.mu.Lock()
	defer e.mu.Unlock()
	var out []FontFamily
	for _, fam := range e.appFonts {
		if len(fam.faces) > 0 {
			out = append(out, FontFamily{Name: fam.name, Monospaced: fam.monospaced, Registered: true})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// xpMonospaced reports whether every glyph of a face is as wide as the
// others, as a monospaced font's are.
func xpMonospaced(f *font.Face) bool {
	width := func(r rune) (float32, bool) {
		gid, ok := f.Font.NominalGlyph(r)
		if !ok {
			return 0, false
		}
		return f.HorizontalAdvance(gid), true
	}
	i, ok1 := width('i')
	m, ok2 := width('M')
	w, ok3 := width('W')
	return ok1 && ok2 && ok3 && i == m && m == w
}

func (e *xpEngine) systemFamilies() func() []FontFamily {
	return func() []FontFamily {
		var out []FontFamily
		for _, fam := range e.system {
			out = append(out, FontFamily{Name: fam.name})
		}
		sort.Slice(out, func(i, j int) bool {
			return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
		})
		return out
	}
}

func (e *xpEngine) resetScratch() { e.shapeScratch.resetScratch() }
