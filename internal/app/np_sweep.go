package app

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/lyrics"
)

// npSweepPlan is a line in Now Playing laid out row by row for the sweep:
// either the words of a word-timed line, or a line the lyric times whole.
// The rows are shaped once and kept; the sweep itself is painted in a Draw
// callback from the live song position, so a frame only repaints instead of
// building the whole page again. Rebuilding all of Now Playing every frame
// was what made a long syllable step across the screen (the user, 2026-12-23).
type npSweepPlan struct {
	key   npSweepKey
	words bool // rows are the line's words, rather than letters of its text
	drawn []float32
	rowW  []float32
	rows  []*ui.TextLayout
	h     float32
	total float32 // for a text line, its rows' width together
	ink   glyphInk
}

type npSweepKey struct {
	text                   string
	n                      int
	room, size, lineHeight float32
	weight                 int
	font                   string
	words                  bool
}

// npSweepPlanFor returns the words of l laid out for the sweep, shaped again
// only when the words, type or room change.
func (a *app) npSweepPlanFor(c *ui.Context, l lyrics.Line, st linesStyle, room float32) *npSweepPlan {
	if len(l.Words) == 0 || room <= 0 {
		return nil
	}
	var b strings.Builder
	for _, w := range l.Words {
		b.WriteString(w.Text)
	}
	key := npSweepKey{text: b.String(), n: len(l.Words), room: room, size: st.size, lineHeight: st.lineHeight, weight: st.weight, font: a.lyricFamily(), words: true}
	if p := a.npSweepCached(key); p != nil {
		return p
	}
	plan := &npSweepPlan{key: key, words: true, ink: lyricInk(a, st)}
	font := key.font
	drawn := a.drawnWidths(c, font, l.Words, st.size, st.weight)
	groups, rowW, h := a.sweepRows(c, font, l.Words, drawn, st, room)
	plan.drawn, plan.rowW, plan.h = drawn, rowW, h
	uf := ui.Font{Family: font, Size: st.size, Weight: st.weight, LineHeight: st.lineHeight}
	for _, idx := range groups {
		spans := make([]ui.Span, len(idx))
		for j, wi := range idx {
			spans[j] = ui.Span{Text: l.Words[wi].Text, LetterSpacing: plan.ink.spacing}
		}
		plan.rows = append(plan.rows, ui.ShapeRichTextWith(spans, uf, ui.TextShape{}))
	}
	if len(plan.rows) == 0 {
		return nil
	}
	return a.npSweepKeep(plan)
}

// npSweepTextPlanFor returns the letters of l laid out for the sweep, as
// karaokeSweepText breaks lines without word times.
func (a *app) npSweepTextPlanFor(c *ui.Context, l lyrics.Line, st linesStyle, room float32) *npSweepPlan {
	if room <= 0 || l.Text == "" {
		return nil
	}
	key := npSweepKey{text: l.Text, room: room, size: st.size, lineHeight: st.lineHeight, weight: st.weight, font: a.lyricFamily()}
	if p := a.npSweepCached(key); p != nil {
		return p
	}
	plan := &npSweepPlan{key: key, ink: lyricInk(a, st)}
	font := key.font
	uf := ui.Font{Family: font, Size: st.size, Weight: st.weight, LineHeight: st.lineHeight}
	_, h := a.widthOf(c, font, " ", st.size, st.weight)
	if h <= 0 {
		h = st.size * 1.2
	}
	_, widths := a.rowPen(c, l.Text, plan.ink)
	var (
		cur  []rune
		used float32
	)
	flush := func() {
		if len(cur) == 0 {
			return
		}
		text := string(cur)
		if _, hh := a.widthOf(c, font, text, st.size, st.weight); hh > h {
			h = hh
		}
		spans := []ui.Span{{Text: text, LetterSpacing: plan.ink.spacing}}
		plan.rows = append(plan.rows, ui.ShapeRichTextWith(spans, uf, ui.TextShape{}))
		plan.rowW = append(plan.rowW, used)
		cur, used = nil, 0
	}
	for i, r := range []rune(l.Text) {
		rw := widths[i]
		if len(cur) > 0 && used+rw > room {
			flush()
		}
		cur, used = append(cur, r), used+rw
	}
	flush()
	if len(plan.rows) == 0 {
		return nil
	}
	plan.h = h
	for _, w := range plan.rowW {
		plan.total += w
	}
	return a.npSweepKeep(plan)
}

func (a *app) npSweepCached(key npSweepKey) *npSweepPlan {
	for i, p := range a.npSweeps {
		if p != nil && p.key == key {
			if i > 0 {
				copy(a.npSweeps[1:i+1], a.npSweeps[:i])
				a.npSweeps[0] = p
			}
			return p
		}
	}
	return nil
}

func (a *app) npSweepKeep(plan *npSweepPlan) *npSweepPlan {
	if len(a.npSweeps) >= 24 {
		a.npSweeps = a.npSweeps[:23]
	}
	a.npSweeps = append([]*npSweepPlan{plan}, a.npSweeps...)
	return plan
}

// npSweepCuts returns, for each row, how wide the lit part is at pos.
func npSweepCuts(plan *npSweepPlan, l lyrics.Line, pos time.Duration) []float32 {
	var edge float32
	if plan.words {
		edge = karaokeEdge(plan.drawn, l, pos)
	} else {
		edge = karaokeReachAcross(plan.total, l, pos)
	}
	cut := make([]float32, len(plan.rowW))
	var before float32
	for i, w := range plan.rowW {
		cut[i] = min(max(edge-before, 0), w)
		before += w
	}
	return cut
}

// npSweepGlow sets the light of the sweep under its words, painted live as
// far as the singing has got.
func (a *app) npSweepGlow(c *ui.Context, l lyrics.Line, st linesStyle, plan *npSweepPlan) {
	if plan == nil {
		return
	}
	aura := lineAura * a.glowGain()
	if aura <= 0.01 {
		return
	}
	col := a.glowColor.Alpha(min(aura, 1))
	h := plan.h
	ui.Box(c.Key("sweep-glow")).Absolute().Top(0).Left(0).Right(0).Bottom(0).PassThrough().
		Blur(st.size * 0.22).Draw(func(p *ui.Painter, r ui.Rect) {
		pos := a.lyricNow(p.Now())
		for ri, cut := range npSweepCuts(plan, l, pos) {
			if cut <= 0 {
				break
			}
			y := r.Y + float32(ri)*h
			p.Clip(ui.Rect{X: r.X, Y: y, W: cut, H: h}, 0, func() {
				p.TextLayout(plan.rows[ri], r.X, y, col)
			})
		}
		// The light is painted into a blur layer; asking from inside keeps
		// that layer a repaint part of its own, so it updates every frame
		// with the sweep instead of waiting for the whole page to rebuild.
		if a.pl != nil && a.pl.Playing() && !a.sweepPaused() {
			p.AnimationFrameRate(min(a.sweepRate(), float32(sweepGlowFPS)))
		}
	})
}

// sweepPaused reports whether a dialog or the settings covers Now Playing:
// nothing of the sweep shows then, and repainting it under glass only costs.
func (a *app) sweepPaused() bool {
	return a.settingsView.open || a.dialogsUp > 0
}

// The rates the sung line is repainted at while playing: 60 a second even on
// a 144 or 240 Hz display, where every frame cost more; 30 while glass lies
// over Now Playing (a dialog, menu, settings or comments drawer), which has
// to blur what changes underneath every frame. The soft light behind the
// line is a blurred layer (costly on the GPU), so it is repainted at 30 at
// most even when the sharp sweep runs at 60: it is all blur, and 30 looks
// the same.
const (
	sweepFPS        = 60
	sweepCoveredFPS = 30
	sweepGlowFPS    = 30
)

// sweepRate is how often the sweep is painted while the song plays.
func (a *app) sweepRate() float32 {
	if a.settings.PowerSaver || a.npCommentsOut() || a.dialogsUp > 0 || a.menu.open || a.settingsView.open || a.volumeOpen {
		return sweepCoveredFPS
	}
	return sweepFPS
}

// npSweepPaint paints the line sung dark, and lit again clipped to how far
// the singing has got, asking for the next frame from inside the paint so
// that only this line is painted again, not the whole page.
func (a *app) npSweepPaint(c *ui.Context, l lyrics.Line, plan *npSweepPlan) {
	if plan == nil {
		return
	}
	h := plan.h
	ink := plan.ink
	ui.Box(c.Key("sweep-paint")).Absolute().Top(0).Left(0).Right(0).Bottom(0).PassThrough().
		Draw(func(p *ui.Painter, r ui.Rect) {
			pos := a.lyricNow(p.Now())
			for ri, cut := range npSweepCuts(plan, l, pos) {
				y := r.Y + float32(ri)*h
				if ink.dim.A > 0 {
					p.TextLayout(plan.rows[ri], r.X, y, ink.dim)
				}
				if cut > 0 {
					p.Clip(ui.Rect{X: r.X, Y: y, W: cut, H: h}, 0, func() {
						p.TextLayout(plan.rows[ri], r.X, y, ink.lit)
					})
				}
			}
			if a.pl != nil && a.pl.Playing() {
				p.AnimationFrameRate(a.sweepRate())
			}
		})
}

// npSweepPlace reserves the rows' box and adds the live light and paint.
func (a *app) npSweepPlace(c *ui.Context, l lyrics.Line, st linesStyle, plan *npSweepPlan, glow bool) {
	ui.Column(c.Key("sweep-size")).AlignItems(ui.Start).Opacity(0).Children(func() {
		for ri, w := range plan.rowW {
			ui.Box(c.Key(ri)).Width(w).Height(plan.h)
		}
	})
	if glow {
		a.npSweepGlow(c, l, st, plan)
	}
	a.npSweepPaint(c, l, plan)
}
