package app

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/lyrics"
	"netease-music-mygo/internal/netease"
)

// The desktop lyrics, long line, light capsule and outline, half sung and
// all of it: NM_FIX_FRAMES names the directory.
func TestDeskLightFrames(t *testing.T) {
	dir := os.Getenv("NM_FIX_FRAMES")
	if dir == "" {
		t.Skip("set NM_FIX_FRAMES")
	}
	text := "That was when I ruled the world"
	for _, style := range []string{"light", "outline"} {
		for _, at := range []time.Duration{600 * time.Millisecond, 2900 * time.Millisecond} {
			for _, karaoke := range []bool{true, false} {
				a := newTestApp()
				a.settings = defaultSettings()
				a.settings.DeskLyrics, a.settings.DeskWords = true, true
				a.settings.DeskScale, a.settings.DeskStyle = 0.8, style
				a.pal.accent = ui.Hex("#3f6f9f")
				a.pl.Cue([]netease.Track{{ID: 7, Name: "Viva La Vida", Duration: 200000}})
				l := lyrics.Line{At: 0, End: 3 * time.Second, Text: text, Timed: true}
				words := strings.Fields(text)
				step := 3 * time.Second / time.Duration(len(words))
				for i, w := range words {
					l.Words = append(l.Words, lyrics.Word{Text: w + " ", Start: step * time.Duration(i), End: step * time.Duration(i+1)})
				}
				l.Translation = "那就是我的统治世界"
				a.pl.SetLyrics([]lyrics.Line{l, {At: 3 * time.Second, End: 6 * time.Second, Text: "next line"}})
				a.pl.Hold(at)
				w, h := a.deskSize()
				tt := ui.NewTester(a.deskView, w, h)
				tt.Frame()
				a.settings.LyricKaraoke = karaoke
				tt.Advance(time.Second)
				tt.Frame()
				main, _ := a.deskLines()
				t.Logf("%s at %v karaoke=%v: scroll %v", style, at, karaoke, main.scroll)
				saveFixFrame(t, tt, fmt.Sprintf("desk-%s-%d-%s.png", style, at.Milliseconds(), map[bool]string{true: "on", false: "off"}[karaoke]))
			}
		}
	}
}
