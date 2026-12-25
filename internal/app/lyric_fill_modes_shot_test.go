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

// The same line, sung, in both fills the settings offer: a light sweeping
// along it as the desktop lyrics', and a letter at a time. NM_FIX_FRAMES
// names the directory.
func TestLyricFillModesShot(t *testing.T) {
	dir := os.Getenv("NM_FIX_FRAMES")
	if dir == "" {
		t.Skip("set NM_FIX_FRAMES")
	}
	text := "You know that I hate to admit it but I can't help myself from falling"
	for _, mode := range []string{"sweep", "glyph"} {
		a := newTestApp()
		a.settings = defaultSettings()
		a.settings.LyricKaraoke = true
		a.settings.LyricFill = mode
		a.settings.NpLight = true
		a.pal.accent = ui.Hex("#e8423f")
		a.pl.Cue([]netease.Track{{ID: 7, Name: "If I Can't Have You", Artists: []netease.Artist{{Name: "Shawn Mendes"}}, Duration: 200000}})
		lrc := fmt.Sprintf("[00:00.00]I know, that you're the feeling I'm missing\n[00:06.00]%s\n[00:20.00]But everything means nothing\n", text)
		lines := lyrics.Build(lrc, "", "")
		for i := range lines {
			lines[i].End = lines[i].At + 8*time.Second
			lines[i].Words = lyrics.SpreadWords(lines[i].Text, lines[i].At, lines[i].End)
		}
		a.pl.SetLyrics(lines)
		a.nowPlaying = true
		tt := ui.NewTester(a.view, 1440, 900)
		tt.Frame()
		for n, at := range []time.Duration{7800 * time.Millisecond, 8600 * time.Millisecond, 9400 * time.Millisecond} {
			a.pl.Hold(at)
			tt.Advance(300 * time.Millisecond)
			tt.Frame()
			saveFixFrame(t, tt, fmt.Sprintf("%s-%d.png", mode, n))
		}
	}
}
