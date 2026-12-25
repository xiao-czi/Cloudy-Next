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

// The desktop lyrics' window, as it shows a long line sung, with the fill
// and without: NM_FIX_FRAMES names where the frames go.
func TestDeskKaraokeFrames(t *testing.T) {
	dir := os.Getenv("NM_FIX_FRAMES")
	if dir == "" {
		t.Skip("set NM_FIX_FRAMES")
	}
	text := "Barefoot on the grass listening to our favourite song"
	words := strings.Fields(text)
	for _, style := range []string{"outline", "light"} {
		for _, karaoke := range []bool{true, false} {
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.DeskLyrics, a.settings.DeskWords = true, true
			a.settings.DeskScale, a.settings.DeskStyle = 0.8, style
			a.pal.accent = ui.Hex("#e8423f")
			a.pl.Cue([]netease.Track{{ID: 7, Name: "Barefoot on the grass", Duration: 200000}})
			l := lyrics.Line{At: 0, End: 8 * time.Second, Text: text,
				Translation: "赤脚踩在草地上，听着我们喜欢的歌曲", Timed: true}
			step := 8 * time.Second / time.Duration(len(words))
			for i, w := range words {
				l.Words = append(l.Words, lyrics.Word{Text: w + " ", Start: step * time.Duration(i), End: step * time.Duration(i+1)})
			}
			a.pl.SetLyrics([]lyrics.Line{l, {At: 8 * time.Second, End: 12 * time.Second, Text: "next line"}})
			a.pl.Hold(3000 * time.Millisecond)
			w, h := a.deskSize()
			tt := ui.NewTester(a.deskView, w, h)
			tt.Frame()
			// Settings may be read from disk as the first frame is built.
			a.settings.LyricKaraoke = karaoke
			tt.Advance(time.Second)
			tt.Frame()
			main, _ := a.deskLines()
			t.Logf("%s karaoke=%v: scroll %v, size %v, %dx%d", style, karaoke, main.scroll, main.size, w, h)
			saveFixFrame(t, tt, fmt.Sprintf("desk-%s-karaoke-%v.png", style, karaoke))
		}
	}
}
