package app

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/lyrics"
	"netease-music-mygo/internal/netease"
)

// wrapLine sets the line the report was made on, its words timed across it.
func wrapLine() lyrics.Line {
	const text = "So it's gonna be forever or it's gonna go down in flames"
	at := time.Duration(0)
	end := 12 * time.Second
	return lyrics.Line{At: at, End: end, Text: text, Timed: true,
		Words: lyrics.SpreadWords(text, at, end), Translation: "所以要么天长地久，要么在烈焰中落幕"}
}

// glowRowHeights draws the light of a line and the run of its letters in the
// box a line sits in, at a width, and returns how tall each came out: a light
// that broke at another word than the letters stands a row taller or shorter.
func glowRowHeights(a *app, w float32, pos time.Duration) (glow, run float32) {
	l := wrapLine()
	st := linesStyle{size: 18, weight: 600, lineHeight: 1.4}
	ink := lyricInk(a, st)
	var g, r ui.Element
	var gh, rh float32
	tt := ui.NewTester(func(c *ui.Context) {
		c.Root().Background(ui.Hex("#101014"))
		col := ui.Column(c).Width(w).AlignItems(ui.Start).Padding(5, 12)
		col.Children(func() {
			sung := ui.Box(c.Key("sung"))
			sung.Children(func() {
				g = a.lineGlow(c, l, pos, st, w-24)
				// The fill's own run, as karaokeRunes sets it: every letter of
				// every word, one run each, at the box's width.
				r = ui.RichText(c.Key("run")).FontSize(ink.size).FontWeight(ink.weight).
					LineHeight(ink.lineHeight).LetterSpacing(ink.spacing)
				r.Children(func() {
					for wi, wd := range l.Words {
						for ri, ch := range []rune(wd.Text) {
							ui.Text(c.Key([2]int{wi, ri}), string(ch)).TextColor(ink.lit)
						}
					}
				})
				// Where the last pass put each: read here, in the pass that
				// builds them, as the page reads its lines.
				gh, rh = g.LayoutBounds().H, r.LayoutBounds().H
			})
		})
	}, int(w)+200, 600)
	tt.Frame()
	tt.Frame()
	tt.Frame()
	return gh, rh
}

// The light of a line breaks where its letters break, at whatever width the
// pane leaves it: set to the box it sits in, and with every letter of the line
// kept in its run, sung or not (the user, 2026-12-07).
func TestGlowBreaksWithItsLetters(t *testing.T) {
	a := &app{settings: settings{GlowLevel: 0.6, NpLight: true}, glowColor: white}
	a.pal.accent = ui.Hex("#e8423f")
	l := wrapLine()
	for _, pos := range []time.Duration{6 * time.Second, 11 * time.Second, 12 * time.Second} {
		for w := float32(260); w <= 720; w += 20 {
			glow, run := glowRowHeights(a, w, pos)
			if run == 0 {
				t.Fatalf("width %v: the run was not laid out", w)
			}
			if glow != run {
				t.Fatalf("width %v at %v: the light is %v tall, the letters %v: it broke at another word", w, pos, glow, run)
			}
		}
	}
	_ = l
}

// A frame of the line lit over its letters, at a width it breaks at, for the
// eye: NM_FIX_FRAMES names the directory.
func TestGlowWrapShot(t *testing.T) {
	dir := os.Getenv("NM_FIX_FRAMES")
	if dir == "" {
		t.Skip("set NM_FIX_FRAMES")
	}
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.NpLight = true
	a.settings.LyricGlowOff = false
	a.settings.GlowLevel = 0.5
	a.settings.LyricKaraoke = true
	a.settings.LyricFill = "glyph"
	a.settings.LyricBlur = true
	a.settings.LyricTilt = 0.5
	a.settings.LyricTrans = true
	a.pal.accent = ui.Hex("#e8423f")
	a.pl.Cue([]netease.Track{{ID: 7, Name: "Blank Space", Artists: []netease.Artist{{Name: "Taylor Swift"}}, Duration: 231000}})
	l := wrapLine()
	l.At, l.End = 0, 12*time.Second
	lines := []lyrics.Line{l}
	lines = append(lines, lyrics.Line{At: 12 * time.Second, End: 20 * time.Second, Text: "Blank space, baby"})
	a.pl.SetLyrics(lines)
	a.nowPlaying = true
	for _, w := range []int{1200, 1463, 1600} {
		tt := ui.NewTester(a.view, w, 914)
		a.pl.Hold(11 * time.Second)
		tt.Frame()
		tt.Advance(500 * time.Millisecond)
		tt.Frame()
		saveFixFrame(t, tt, fmt.Sprintf("glow-wrap-%d.png", w))
	}
}
