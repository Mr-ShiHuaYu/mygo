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

	"github.com/egoist/mygo/internal/scene"
	"github.com/egoist/mygo/internal/vec"
	"github.com/go-text/typesetting/di"
	font "github.com/go-text/typesetting/font"
	ot "github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/language"
	"github.com/go-text/typesetting/shaping"
	"golang.org/x/image/math/fixed"
)

// xpface is a loaded face, its units-per-em, and a cache of mygo Fonts.
type xpface struct {
	face  *font.Face
	upem  float32
	mu    sync.Mutex
	cache map[float32]*Font
}

// xpfamily is one loaded system font family.
type xpfamily struct {
	name  string
	faces []*xpface
}

// xpEngine implements engine using system OpenType fonts on Windows XP.
type xpEngine struct {
	shapeScratch
	mu        sync.Mutex
	families  map[string]*xpfamily // lower-case family name
	appFonts  map[string][]*font.Face
	shaper    shaping.HarfbuzzShaper
	systemDir string
	outline   vec.Rasterizer
}

func newEngine() engine {
	e := &xpEngine{
		families: make(map[string]*xpfamily),
		appFonts: make(map[string][]*font.Face),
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

func (e *xpEngine) addFaces(family string, faces ...*font.Face) {
	key := strings.ToLower(family)
	fam := e.families[key]
	if fam == nil {
		fam = &xpfamily{name: family}
		e.families[key] = fam
	}
	for _, f := range faces {
		fam.faces = append(fam.faces, &xpface{face: f, upem: float32(f.Font.Upem())})
	}
}

func (e *xpEngine) loadSystemFonts() {
	dir := filepath.Join(e.systemDir, "Fonts")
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
			e.addFaces(n.family, faces...)
		} else {
			face, err := font.ParseTTF(r)
			if err != nil {
				continue
			}
			e.addFaces(n.family, face)
		}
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

func (e *xpEngine) pickFamily(name string, weight int, italic bool) *xpface {
	fam := e.families[strings.ToLower(name)]
	if fam == nil || len(fam.faces) == 0 {
		return nil
	}
	if weight >= 600 || italic {
		for _, f := range fam.faces {
			desc := f.face.Font.Describe()
			bold := desc.Aspect.Weight >= 600
			if (weight >= 600) == bold {
				return f
			}
		}
	}
	return fam.faces[0]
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
		Ascent:         size,
		Descent:        size * 0.2,
		LineGap:        size * 0.1,
		data:           xf,
		underlineTop:   size * 0.05,
		underlineThick: size * 0.05,
		strikeTop:      size * 0.35,
		strikeThick:    size * 0.05,
	}
	xf.cache[size] = f
	return f
}

// shape shapes one paragraph: HarfBuzz for glyphs, then a simple wrap at
// grapheme (rune) boundaries to fit width.
func (e *xpEngine) shape(text []rune, style Style, spans []Span, width float32, rtl, wholeWords bool) []shapedLine {
	if len(text) == 0 {
		return nil
	}
	xf := e.fontFor(style)
	if xf == nil {
		return nil
	}
	size := style.FontSize()
	ppem := uint16(math.Round(float64(size)))
	if ppem < 1 {
		ppem = 1
	}
	xf.face.SetPpem(ppem, ppem)
	// HarfBuzz takes the size in pixels (1/64 px fixed point); its output
	// advances are already in pixels.
	pixelSize := fixed.Int26_6(math.Round(float64(size) * 64))

	dir := di.DirectionLTR
	if rtl {
		dir = di.DirectionRTL
	}
	lang := language.NewLanguage(style.Lang)
	out := e.shaper.Shape(shaping.Input{
		Text:      text,
		RunStart:  0,
		RunEnd:    len(text),
		Direction: dir,
		Face:      xf.face,
		Size:      pixelSize,
		Language:  lang,
	})

	f := e.fontOf(xf, size)
	glyphs := make([]Glyph, 0, len(out.Glyphs))
	var pen float32
	// With no width, a single line. With width, wrap when the pen passes it.
	type seg struct{ start, end glyphRange }
	var breaks []int
	for i, g := range out.Glyphs {
		adv := float32(g.Advance) / 64
		if width > 0 && pen > 0 && pen+adv > width && i > 0 {
			breaks = append(breaks, i)
			pen = 0
		}
		pen += adv
		glyphs = append(glyphs, Glyph{
			Font:    f,
			ID:      uint32(g.GlyphID),
			Size:    size,
			X:       0,
			Y:       0,
			Advance: adv,
			Cluster: g.ClusterIndex,
			Runes:   g.RuneCount,
			RTL:     rtl,
		})
	}
	// Build lines from glyph ranges.
	makeLine := func(from, to int, runeFrom, runeTo int) shapedLine {
		r := shapedRun{font: f, start: runeFrom, end: runeTo, glyphs: glyphs[from:to]}
		e.runs = append(e.runs[:0], r)
		return shapedLine{start: runeFrom, end: runeTo, runs: e.runs}
	}
	e.lines = e.lines[:0]
	if len(breaks) == 0 {
		e.lines = append(e.lines, makeLine(0, len(glyphs), 0, len(text)))
		return e.lines
	}
	prev := 0
	for _, b := range breaks {
		runeTo := len(text)
		if b < len(glyphs) {
			runeTo = glyphs[b].Cluster
			if runeTo == 0 {
				runeTo = len(text)
			}
		}
		e.lines = append(e.lines, makeLine(prev, b, glyphs[prev].Cluster, runeTo))
		prev = b
	}
	e.lines = append(e.lines, makeLine(prev, len(glyphs), glyphs[prev].Cluster, len(text)))
	return e.lines
}

type glyphRange struct{ start, end int }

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
	s := scale / xf.upem

	minX, minY := float32(math.MaxFloat32), float32(math.MaxFloat32)
	maxX, maxY := float32(-math.MaxFloat32), float32(-math.MaxFloat32)
	for _, seg := range outline.Segments {
		for _, p := range seg.ArgsSlice() {
			x, y := float32(p.X)*s+dx, -float32(p.Y)*s
			if x < minX { minX = x }
			if y < minY { minY = y }
			if x > maxX { maxX = x }
			if y > maxY { maxY = y }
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
			x, y := px(args[0]); e.outline.MoveTo(x, y)
		case ot.SegmentOpLineTo:
			x, y := px(args[0]); e.outline.LineTo(x, y)
		case ot.SegmentOpQuadTo:
			x1, y1 := px(args[0]); x2, y2 := px(args[1]); e.outline.QuadTo(x1, y1, x2, y2)
		case ot.SegmentOpCubeTo:
			x1, y1 := px(args[0]); x2, y2 := px(args[1]); x3, y3 := px(args[2]); e.outline.CubeTo(x1, y1, x2, y2, x3, y3)
		}
	}
	e.outline.ClosePath()
	pix := make([]byte, w*h)
	e.outline.Mask(pix, w)
	return bitmap{left: left, top: top, w: w, h: h, pix: pix}
}

func (e *xpEngine) positions(f *Font, scale float32, subpixel bool) (int, bool) { return 1, true }

func (e *xpEngine) baseline(y float32) float32 { return float32(math.Round(float64(y))) }

func (e *xpEngine) decorate(r decoRange) []Stroke { return nil }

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
	e.appFonts[strings.ToLower(key)] = append(e.appFonts[strings.ToLower(key)], face)
	// Also make it selectable as a family.
	e.mu.Lock()
	e.addFaces(key, face)
	e.mu.Unlock()
	return nil
}

func (e *xpEngine) appFamilies() []FontFamily {
	var out []FontFamily
	for name, faces := range e.appFonts {
		if len(faces) > 0 {
			out = append(out, FontFamily{Name: name, Registered: true})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (e *xpEngine) systemFamilies() func() []FontFamily {
	return func() []FontFamily {
		var out []FontFamily
		for _, fam := range e.families {
			out = append(out, FontFamily{Name: fam.name})
		}
		sort.Slice(out, func(i, j int) bool {
			return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
		})
		return out
	}
}

func (e *xpEngine) resetScratch() { e.shapeScratch.resetScratch() }
