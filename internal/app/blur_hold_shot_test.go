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

// The play page through the last line changes of a song, for the eyes: the
// lines other than the one sung stay blurred throughout, the end of the list
// included, rather than lifting and coming back at each line (the user,
// 2026-12-06).
func TestBlurHoldShot(t *testing.T) {
	dir := os.Getenv("NM_FIX_FRAMES")
	if dir == "" {
		t.Skip("set NM_FIX_FRAMES")
	}
	_ = dir
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.NpLight = true
	a.settings.LyricBlur = true
	a.settings.LyricBlurLevel = 0.5
	a.pal.accent = ui.Hex("#e8423f")
	a.pl.Cue([]netease.Track{{ID: 9, Name: "Something Just Like This", Artists: []netease.Artist{{Name: "The Chainsmokers"}}, Duration: 200000}})
	lrc := ""
	for i := range 14 {
		lrc += fmt.Sprintf("[%02d:%02d.00]Line number %d of the song\n", i*6/60, i*6%60, i+1)
	}
	a.pl.SetLyrics(lyrics.Build(lrc, "", ""))
	a.nowPlaying = true
	tt := ui.NewTester(a.view, 1440, 900)
	tt.Frame()
	for n, at := range []int{66, 78, 84, 90} {
		a.pl.Hold(time.Duration(at) * time.Second)
		tt.Advance(60 * time.Millisecond)
		tt.Frame()
		saveFixFrame(t, tt, fmt.Sprintf("blur-%d.png", n))
		tt.Advance(600 * time.Millisecond)
		tt.Frame()
		saveFixFrame(t, tt, fmt.Sprintf("blur-%d-settled.png", n))
	}
}
