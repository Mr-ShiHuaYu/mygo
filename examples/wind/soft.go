package main

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The software renderer's fallback: the wind's shaders take seconds a
// frame on a CPU, so where the frame has no GPU this draws a much lighter
// field of drifting characters with the same wind, gusts, pointer warmth
// and click ripples. The characters are shaped once per look, not per frame.
const (
	softStepX, softStepY float32 = 30, 36
	softGlyphSize                = 10
	// The shaders ease in over revealTime and fadeTime; the CPU field comes
	// in much sooner so the page shows its wind as soon as it opens.
	softRevealTime      = 0.6
	softFadeTime        = 800 * time.Millisecond
)

// lookChars returns the characters of the look named name.
func lookChars(name string) string {
	for _, l := range looks {
		if l.name == name {
			return l.chars
		}
	}
	return looks[0].chars
}

// softPrepare caches the glyphs of the current look's characters.
func (t *texture) softPrepare() {
	if t.softLook == t.w.look && t.softGlyphs != nil {
		return
	}
	t.softLook = t.w.look
	t.softGlyphs = map[rune][]ui.Glyph{}
	f := ui.Font{Family: family, Size: softGlyphSize, Weight: 400, Antialiased: true}
	for _, r := range lookChars(t.w.look) {
		t.softGlyphs[r] = ui.Shape(string(r), f)
	}
}

// drawSoft paints a drifting character field on a software renderer.
func (t *texture) drawSoft(p *ui.Painter, r ui.Rect, dark bool) {
	if r.W < 40 || r.H < 40 {
		return
	}
	now := p.Now()
	if t.shown.IsZero() {
		t.shown = now
	}
	moving := !t.still && !t.calm
	if moving {
		t.step(now)
	}
	t.hand.frame(t.clock(now))
	if moving && t.energy == 0 && !t.hand.busy(t.clock(now)) {
		t.calm = true
	}

	reveal := float32((0.25 + 0.75*smooth((t.active-t.revealFrom)/softRevealTime)) * t.energy)
	if t.still {
		reveal = 1
	}
	fade := float32(1)
	if since := now.Sub(t.shown); since < softFadeTime {
		e := fadeEase(float32(since)/float32(softFadeTime))
		fade = 0.25 + 0.75*e*e
	}
	alpha := reveal * fade

	if alpha > 0.02 {
		t.softPrepare()
		h, wt := t.w.heading, float32(t.windTime)
		ch, sh := cos(h), float32(math.Sin(float64(h)))
		chars := []rune(lookChars(t.w.look))
		var inkR, inkG, inkB, glowR, glowG, glowB uint8
		if dark {
			inkR, inkG, inkB = 150, 158, 170
			glowR, glowG, glowB = 90, 175, 240
		} else {
			inkR, inkG, inkB = 120, 117, 110
			glowR, glowG, glowB = 45, 105, 215
		}
		turn := int(wt * 2)
		p.Clip(r, 0, func() {
			row := 0
			for y := softStepY / 2; y < r.H-softStepY/4; y += softStepY {
				col := 0
				for x := softStepX / 2; x < r.W-softStepX/4; x += softStepX {
					px, py := r.X+x, r.Y+y
					along, across := px*ch+py*sh, -px*sh+py*ch
					phase := (along-wt*t.w.speed)/t.w.gustLength*6.283185 +
						0.7*float32(math.Sin(float64(across/t.w.gustWidth*3.14159+wt*0.3)))
					swell := float32(math.Sin(float64(phase)))*0.5 + 0.5
					swell *= swell

					wake := float32(0)
					for _, w := range t.hand.warm {
						dx, dy := x-w.x, y-w.y
						wake += w.heat / (1 + (dx*dx+dy*dy)*w.reach)
					}
					ripple := float32(0)
					for _, tp := range t.hand.taps {
						age := t.hand.now - tp.at
						if age < 0 || age > tapLife {
							continue
						}
						d := hypot(x-tp.x, y-tp.y)
						ripple += tp.force * float32(math.Exp(-float64(abs(d-age*240))/22)) *
							float32(math.Exp(-float64(age)/1.1))
					}
					v := min(1, swell*0.75+wake*0.9+ripple*1.2)
					if v > 0.06 {
						idx := (row*7 + col*3 + turn) % len(chars)
						if idx < 0 {
							idx += len(chars)
						}
						gs := t.softGlyphs[chars[idx]]
						if len(gs) > 0 {
							a := (0.16 + 0.66*v) * alpha
							var c s.Color
							if v > 0.45 {
								c = s.RGBA(glowR, glowG, glowB, a)
							} else {
								c = s.RGBA(inkR, inkG, inkB, a)
							}
							dx := (v-0.5)*8*ch + wake*6*ch - ripple*10*sh
							dy := (v-0.5)*8*sh + wake*6*sh + ripple*10*ch
							p.Glyphs(gs, px+dx, py+dy+softGlyphSize*0.35, c)
						}
					}
					col++
				}
				row++
			}
		})
	}

	switch {
	case !t.still && !t.calm:
		t.again(t.interval(now))
	case now.Sub(t.shown) < softFadeTime:
		t.again(frameTime)
	}
}
