package app

import (
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/lyrics"
)

// Now Playing's glow (settings.NpLight), kept as faint as iOS keeps its
// light: what is lit reads by the dark around it, and little more is added.
// The line sung has a soft aura as far as it has been sung, a word held for
// a second or more swells and settles as Apple Music's do, and a bar has a
// haze around what fills it.

// How strongly a line sung and a bar glow, in the alpha of their light.
const (
	lineAura  = 0.62 // a line
	barHaze   = 0.16 // what fills a bar
	barHead   = 0.22 // a bar's head
	wordSwell = 0.45 // a word held, at the height of it
)

// wordLit returns how much of word wd has been sung at pos, from 0 to 1.
func wordLit(wd lyrics.Word, pos time.Duration) float32 {
	return clamp01(float32((pos - wd.Start).Seconds() / max(0.05, (wd.End-wd.Start).Seconds())))
}

// wordHeld returns how much word wd swells at pos, from 0: as AMLL, which
// follows Apple Music's lyrics, has it. Only a word held a second or more
// does, the more the longer it is held, and the last of a line the most: up
// as it begins, and back to nothing by its end, so that a line at rest and
// the many short words of one have no swell at all.
func wordHeld(wd lyrics.Word, last bool, pos time.Duration) float32 {
	held := (wd.End - wd.Start).Seconds()
	if held < 1 {
		return 0
	}
	v := held / 3
	if v > 1 {
		v = math.Sqrt(v)
	} else {
		v = v * v * v
	}
	v *= 0.5
	span := held
	if last {
		v *= 1.5
		span *= 1.2
	}
	t := (pos - wd.Start).Seconds() / span
	if t <= 0 || t >= 1 {
		return 0
	}
	// Quickly up to the middle, and slowly down.
	if t < 0.5 {
		u := 1 - t*2
		return float32(min(v, 0.8) * (1 - u*u))
	}
	u := (t - 0.5) * 2
	return float32(min(v, 0.8) * (1 - u*u*(3-2*u)))
}

// lineGlow is the line sung again in light, blurred around it, as far as it
// has been sung where it has words: those to come are left out of it, for
// nothing to glow ahead of the singer. A word's color keeps a little alpha:
// at none it would fall back to the color of the text around it, in full, as
// a span does.
//
// It is one text of the same spans as the line is drawn in, so that it wraps
// and sits where the letters do: laid out row by row itself, its rows broke at
// other words than the letters' did and the light sat off them (the user,
// 2026-12-17).
func (a *app) lineGlow(c *ui.Context, l lyrics.Line, pos time.Duration, st linesStyle, room float32) ui.Element {
	aura := lineAura * a.glowGain()
	if l.Text == "" || room <= 0 || aura <= 0.02 {
		return ui.Element{}
	}
	if len(l.Words) > 0 && pos < l.Words[0].Start {
		return ui.Element{}
	}
	ink := lyricInk(a, st)
	runs := a.glowRuns(c, l, pos, ink)
	if len(runs) == 0 {
		return ui.Element{}
	}
	rt := ui.RichText(c.Key("glow")).FontSize(ink.size).FontWeight(ink.weight).
		LineHeight(ink.lineHeight).LetterSpacing(ink.spacing)
	rt.Children(func() {
		for i, r := range runs {
			alpha := max(min(aura*r.lit, 1), 0.02)
			if r.lit <= 0 {
				// Not zero, which a span reads as unset, and fills with the
				// color around it.
				alpha = 1.0 / 255
			}
			ui.Text(c.Key(i), r.text).TextColor(a.glowColor.Alpha(alpha))
		}
	})
	return rt.Blur(ink.size * 0.22).Cache().Absolute().Top(0).Left(0).PassThrough()
}

// glowRuns is how far each run of the line is lit, in the runs the line is
// drawn in: the letters of 逐字高亮 as karaokeLine splits them, the words of
// the other fills, or the whole line where it is drawn whole.
func (a *app) glowRuns(c *ui.Context, l lyrics.Line, pos time.Duration, ink glyphInk) []glyphRun {
	fill := a.lyricFill()
	if fill == "glyph" && len(l.Words) > 0 && l.Timed {
		widths := a.widthsOf(c, ink.font, l.Words, ink.size, ink.weight)
		reach := karaokeReach(widths, l.Words, pos)
		if !karaokeTimed(l.Words) {
			reach = karaokeReachAcross(karaokeLineWidth(widths), l, pos)
		}
		gl := a.glyphLineOf(c, l.Words, "", ink)
		return glyphRuns(gl, glyphLetterReach(gl, l.Words, widths, reach))
	}
	// Timed words, the other fills: the light follows the word being sung.
	if len(l.Words) > 0 && l.Timed {
		runs := make([]glyphRun, 0, len(l.Words))
		for _, wd := range l.Words {
			lit := wordLit(wd, pos)
			if pos < wd.Start {
				lit = 0
			}
			runs = append(runs, glyphRun{wd.Text, lit})
		}
		return runs
	}
	// A line the lyric gives no word times for, filled across its own span:
	// the light crosses the letters at the same pace the letters fill.
	// Spread words (Timed false) fall here too: the glow used to light the
	// whole line at once, so what had not been sung yet, and the wrapped
	// second row, glowed as well (the user, 2026-12-18).
	if a.noWordsFill() {
		gl := a.glyphLineOf(c, nil, l.Text, ink)
		span := max(0.05, (l.End - l.At).Seconds())
		at := clamp01(float32((pos - l.At).Seconds() / span))
		return glyphRuns(gl, at*gl.total)
	}
	return []glyphRun{{l.Text, 1}}
}

// glowSegments is the light of text lit letter by letter, lit is how far each
// letter is in, 0 to 1: one text laid out as the row is, each letter a span
// of its own color, blurred and kept. Laid out as runs of letters lit alike,
// one run to a row, the runs joined and split as the light crossed them, the
// light shifted and fluttered as it went (the user, 2026-12-18): a span's
// style only breaks the text and keeps its place, so the light sits still.
// Blurred a letter at a time, a letter is no unit of light at all — the
// engine blurs runs, and a text of its own glowed hard (the user, 2026-12-15).
func (a *app) glowSegments(c *ui.Context, key any, text string, lits []float32, ink glyphInk, aura float32) ui.Element {
	rs := []rune(text)
	if len(rs) == 0 || len(lits) != len(rs) || aura <= 0.02 {
		return ui.Element{}
	}
	step := func(lit float32) float32 { return float32(int(clamp01(lit)*12+0.5)) / 12 }
	rt := ui.RichText(c.Key(key)).NoWrap().FontSize(ink.size).FontWeight(ink.weight).
		LineHeight(ink.lineHeight).LetterSpacing(ink.spacing)
	rt.Children(func() {
		for i, r := range rs {
			lit := step(lits[i])
			alpha := max(min(aura*lit, 1), 0.02)
			if lit <= 0 {
				// Not zero, which a span reads as unset, and fills with the
				// color around it.
				alpha = 1.0 / 255
			}
			ui.Text(c.Key(i), string(r)).TextColor(a.glowColor.Alpha(alpha))
		}
	})
	return rt.Blur(ink.size * 0.22).Cache()
}

// rowPen is where each letter of a row is set, and how wide it shows across
// it: measured from the row's start, with the spacing the row is set in, the
// way drawnWidths measures its words. A space measured alone comes out as
// nothing at all (the measure drops it), so the spaces at the end of a prefix
// are added back by the width a space shows at between two letters.
func (a *app) rowPen(c *ui.Context, text string, ink glyphInk) (xs, ws []float32) {
	rs := []rune(text)
	n := len(rs)
	xs, ws = make([]float32, n), make([]float32, n)
	if n == 0 {
		return xs, ws
	}
	with, _ := a.widthOf(c, ink.font, "n n", ink.size, ink.weight)
	without, _ := a.widthOf(c, ink.font, "nn", ink.size, ink.weight)
	space := max(with-without, 0)
	pos := make([]float32, n+1)
	trim := 0 // spaces the prefix ends in
	for k := 1; k <= n; k++ {
		if rs[k-1] == ' ' {
			trim++
		} else {
			trim = 0
		}
		wide, _ := a.widthOf(c, ink.font, strings.TrimRight(string(rs[:k]), " "), ink.size, ink.weight)
		pos[k] = wide + float32(trim)*space + ink.spacing*float32(k)
	}
	for i := 0; i < n; i++ {
		xs[i] = pos[i]
		ws[i] = pos[i+1] - pos[i]
	}
	return xs, ws
}

// glowCut is the light of a row of the sweep, lit as far as cut has got across
// it, in the widths the letters show at: each letter's place across the row as
// the row is set — measured one letter at a time, spaces counted as nothing,
// the light ran ahead of the cut by a couple of letters (the user, 2026-12-17).
func (a *app) glowCut(c *ui.Context, key any, text string, cut float32, ink glyphInk, aura float32) ui.Element {
	rs := []rune(text)
	xs, widths := a.rowPen(c, text, ink)
	lits := make([]float32, len(rs))
	for i := range rs {
		lit := float32(1)
		if widths[i] > 0 {
			lit = clamp01((cut - xs[i]) / widths[i])
		}
		lits[i] = lit
	}
	return a.glowSegments(c, key, text, lits, ink, aura)
}

// drawBarGlow paints the haze of a bar around fill, to a head at cy. A shadow spreads
// what it has over its blur: from something as thin as a bar it needs a
// spread near its blur to show at all, which is what makes these faint
// rather than the alphas alone.
func drawBarGlow(p *ui.Painter, fill ui.Rect, cy float32, color ui.Color, gain float32) {
	if gain <= 0.01 {
		return
	}
	p.Shadow(fill, fill.H/2, 0, 0, 12, 3, color.Alpha(min(barHaze*gain, 1)))
	p.Shadow(ui.Rect{X: fill.X + fill.W, Y: cy}, 0, 0, 0, 12, 5, color.Alpha(min(barHead*gain, 1)))
}

// glowGain is how far the listener has turned the glow up, 1 as it was tuned.
func (a *app) glowGain() float32 { return float32(a.settings.GlowLevel) * 2 }

