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

// A long line slid along, with the fill: NM_FIX_FRAMES names where it goes.
func TestDeskSlideKaraokeFrame(t *testing.T) {
	dir := os.Getenv("NM_FIX_FRAMES")
	if dir == "" {
		t.Skip("set NM_FIX_FRAMES")
	}
	text := strings.Repeat("barefoot on the grass listening to our favourite song ", 3)
	words := strings.Fields(text)
	for _, karaoke := range []bool{true, false} {
		a := newTestApp()
		a.settings = defaultSettings()
		a.settings.DeskLyrics, a.settings.DeskWords = true, true
		a.settings.DeskScale, a.settings.DeskStyle = 0.8, "outline"
		a.pal.accent = ui.Hex("#e8423f")
		a.pl.Cue([]netease.Track{{ID: 7, Name: "Barefoot on the grass", Duration: 200000}})
		l := lyrics.Line{At: 0, End: 30 * time.Second, Text: text, Timed: true}
		step := 30 * time.Second / time.Duration(len(words))
		for i, w := range words {
			l.Words = append(l.Words, lyrics.Word{Text: w + " ", Start: step * time.Duration(i), End: step * time.Duration(i+1)})
		}
		a.pl.SetLyrics([]lyrics.Line{l, {At: 30 * time.Second, End: 40 * time.Second, Text: "next line"}})
		a.pl.Hold(14 * time.Second)
		w, h := a.deskSize()
		tt := ui.NewTester(a.deskView, w, h)
		tt.Frame()
		a.settings.LyricKaraoke = karaoke
		tt.Advance(time.Second)
		tt.Frame()
		main, _ := a.deskLines()
		t.Logf("karaoke=%v: scroll %v, size %v, %dx%d", karaoke, main.scroll, main.size, w, h)
		saveFixFrame(t, tt, "deskslide-"+map[bool]string{true: "on", false: "off"}[karaoke]+".png")
	}
}
