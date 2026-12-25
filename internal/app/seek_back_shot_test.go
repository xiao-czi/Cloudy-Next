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

// Seeking back from deep in a song to its start shows the lines after the one
// lit: they used to be left unbuilt, judged clear of the pane by where they
// lay in the last frame they were built (the user, 2026-12-06: half the
// lyrics gone). NM_FIX_FRAMES names the frame it saves.
func TestLyricsSeekBackShot(t *testing.T) {
	dir := os.Getenv("NM_FIX_FRAMES")
	if dir == "" {
		t.Skip("set NM_FIX_FRAMES")
	}
	_ = dir
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.LyricBlur = true
	a.settings.LyricBlurLevel = 0.5
	a.settings.NpLight = true
	a.pal.accent = ui.Hex("#e8423f")
	a.pl.Cue([]netease.Track{{ID: 11, Name: "Long Song", Artists: []netease.Artist{{Name: "Nobody"}}, Duration: 300000}})
	lrc := ""
	for i := range 40 {
		lrc += fmt.Sprintf("[%02d:%02d.00]Line number %d of the song\n", i*4/60, i*4%60, i+1)
	}
	a.pl.SetLyrics(lyrics.Build(lrc, "", ""))
	a.nowPlaying = true
	tt := ui.NewTester(a.view, 1440, 900)
	tt.Frame()
	// Deep in the song, then back to its start.
	a.pl.Hold(120 * time.Second)
	tt.Advance(time.Second)
	tt.Frame()
	a.pl.Hold(4 * time.Second)
	tt.Advance(1200 * time.Millisecond)
	tt.Frame()
	for _, n := range []int{2, 3, 4, 5, 6} {
		if _, ok := tt.Find(fmt.Sprintf("Line number %d of the song", n)); !ok {
			t.Errorf("line %d is missing after seeking back", n)
		}
	}
	saveFixFrame(t, tt, "seek-back.png")
}
