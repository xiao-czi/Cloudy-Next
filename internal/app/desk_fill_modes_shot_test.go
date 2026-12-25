package app

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/lyrics"
	"netease-music-mygo/internal/netease"
)

func deskFillApp(fill string, words bool) *app {
	text := "Barefoot on the grass listening to our favourite song"
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.DeskLyrics, a.settings.DeskWords = true, words
	a.settings.DeskScale, a.settings.DeskStyle = 0.8, "outline"
	a.settings.LyricKaraoke, a.settings.LyricFill = true, fill
	a.pal.accent = ui.Hex("#e8423f")
	a.pl.Cue([]netease.Track{{ID: 7, Name: "Barefoot on the grass", Duration: 200000}})
	l := lyrics.Line{At: 0, End: 8 * time.Second, Text: text, Timed: true}
	fields := strings.Fields(text)
	step := 8 * time.Second / time.Duration(len(fields))
	for i, w := range fields {
		l.Words = append(l.Words, lyrics.Word{Text: w + " ", Start: step * time.Duration(i), End: step * time.Duration(i+1)})
	}
	a.pl.SetLyrics([]lyrics.Line{l, {At: 8 * time.Second, End: 12 * time.Second, Text: "next line"}})
	return a
}

// The desktop lyrics filled, as they show it: a cut along the line, the fill
// the play page may be set to follow. NM_FIX_FRAMES names where it goes.
func TestDeskFillShot(t *testing.T) {
	dir := os.Getenv("NM_FIX_FRAMES")
	if dir == "" {
		t.Skip("set NM_FIX_FRAMES")
	}
	a := deskFillApp("glyph", true)
	a.pl.Hold(3 * time.Second)
	w, h := a.deskSize()
	tt := ui.NewTester(a.deskView, w, h)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	saveFixFrame(t, tt, "desk.png")
}

// With 逐字高亮 off the light still crosses the line: the window must ask for
// the frames it moves in, not wait for the next line (the user, 2026-12-05).
func TestDeskFillWithoutWordHighlight(t *testing.T) {
	a := deskFillApp("sweep", false)
	lines, _ := a.shownLyrics()
	if len(lines) == 0 {
		t.Fatal("no lines")
	}
	for _, at := range []time.Duration{500, 1500, 3000, 5000, 7000} {
		a.pl.Hold(at * time.Millisecond)
		if d := a.deskNextChange(lines, at*time.Millisecond); d > 40*time.Millisecond {
			t.Fatalf("at %v the fill waits %v", at*time.Millisecond, d)
		}
	}
	// Off, the fill is off too: the window waits for the next line.
	a.settings.LyricKaraoke = false
	a.pl.Hold(3 * time.Second)
	if d := a.deskNextChange(lines, 3*time.Second); d <= 40*time.Millisecond {
		t.Fatalf("without the fill the window still asks every frame (%v)", d)
	}
}
