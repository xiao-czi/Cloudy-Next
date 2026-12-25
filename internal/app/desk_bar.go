package app

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// How far into the song the lyrics are: a hairline along the foot of the
// capsule, with the time over it while the pointer is on it, which a press or
// a drag along it moves. The lyrics tell the words, and it where in the song
// they are (the user, 2026-12-07).
const (
	deskBarInset = 22 // from the capsule's sides, clear of its corners
	deskBarTouch = 16 // how tall a strip of it takes the pointer
	deskBarThin  = 3  // the line at rest
	deskBarHot   = 5  // and under the pointer
	deskBarLift  = 6  // the line's distance from the strip's bottom
	deskBarMinW  = 40 // the least width it is drawn at, in DIPs
)

// deskSeek is the song's progress along the capsule's bar, as it is dragged.
type deskSeek struct {
	v    float64
	held bool // the pointer pressed on the bar
	hot  bool // the pointer is over it
}

// deskBarShown reports whether the lyrics have the bar: on the capsule's
// styles, with a song to be along.
func (a *app) deskBarShown() bool {
	return !a.settings.DeskVertical && a.deskLookOf(a.settings.DeskStyle).pill.A > 0 && a.pl.Duration() > 0
}

// deskBarRect is the strip of the lyrics' window that the bar takes, in it:
// along the foot of the capsule, which is their body (deskBar).
func (a *app) deskBarRect() ui.Rect {
	if !a.deskBarShown() {
		return ui.Rect{}
	}
	b := a.desk.bodyAt
	if b.W <= 2*deskBarInset {
		return ui.Rect{}
	}
	return ui.Rect{X: b.X + deskBarInset, Y: b.Y + b.H - deskBarTouch, W: b.W - 2*deskBarInset, H: deskBarTouch}
}

// deskBarSeek moves the song to where x is along the bar, in rect r, without
// going to its very end, which would end it as it plays.
func (a *app) deskBarSeek(r ui.Rect, x float32) {
	dur := a.pl.Duration().Seconds()
	if dur <= 0 || r.W <= 0 {
		return
	}
	a.desk.seek.v = min(max(0, dur*float64(clamp01((x-r.X)/r.W))), max(0, dur-1))
}

// inDeskBar reports whether x, y in the lyrics' window is on the bar.
func inDeskBar(r ui.Rect, x, y float32) bool {
	return r.W > 0 && x >= r.X && y >= r.Y && x < r.X+r.W && y < r.Y+r.H
}

// deskBar draws the bar along the capsule at r (its foot, in the capsule's
// own colors), how far the song has played, and the time over it while the
// pointer is on it. The lyrics' window is drawn when the song moves, not on a
// clock (deskNextChange).
func (a *app) deskBar(p *ui.Painter, r ui.Rect, ink ui.Color) {
	pl := a.pl
	dur := pl.Duration().Seconds()
	if dur <= 0 || r.W <= 2*deskBarInset+deskBarMinW {
		return
	}
	st := &a.desk.seek
	at := pl.Position().Seconds()
	if st.held {
		at = st.v
	}
	frac := clamp01(float32(at / dur))
	thick := float32(deskBarThin)
	if st.hot || st.held {
		thick = deskBarHot
	}
	y := r.Y + r.H - deskBarLift - thick/2
	x0, x1 := r.X+deskBarInset, r.X+r.W-deskBarInset
	head := x0 + (x1-x0)*frac
	// The song whole, faint, and along it what has played.
	p.Fill(ui.Rect{X: x0, Y: y, W: x1 - x0, H: thick}, ink.Alpha(0.32), thick/2)
	p.Fill(ui.Rect{X: x0, Y: y, W: max(thick, head-x0), H: thick}, ink.Alpha(0.9), thick/2)
	if st.hot || st.held {
		k := float32(9)
		p.Shadow(ui.Rect{X: head - k/2, Y: y - thick/2, W: k, H: k}, k/2, 0, 1, 3, 0, ui.RGBA(0, 0, 0, 0.35))
		p.Fill(ui.Rect{X: head - k/2, Y: y - thick/2, W: k, H: k}, solid(ink), k/2)
		// How far it has played, and how much of it is left.
		left := max(0, dur-at)
		drawDeskBarTime(p, r, head, y-thick/2-6, fmt.Sprintf("%s / -%s", clock(secs(at)), clock(secs(left))))
	}
}

// drawDeskBarTime draws the times of the capsule's bar at x, over top: how
// far the song has played, and how much of it is left.
func drawDeskBarTime(p *ui.Painter, r ui.Rect, x, top float32, text string) {
	sp := ui.Span{Text: text, Size: 11, Weight: 700, Color: white, Features: "tnum"}
	tw, th := p.MeasureText(200, sp)
	w, h := tw+14, th+6
	bx := min(max(x-w/2, r.X), r.X+r.W-w)
	b := ui.Rect{X: bx, Y: top - h, W: w, H: h}
	p.Shadow(b, h/2, 0, 2, 8, 0, ui.RGBA(0, 0, 0, 0.3))
	p.Fill(b, ui.RGBA(22, 22, 26, 0.92), h/2)
	p.RichText(b.X+7, b.Y+3, 200, sp)
}
