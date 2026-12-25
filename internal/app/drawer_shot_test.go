package app

import (
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/lyrics"
	"netease-music-mygo/internal/netease"
)

// The comments on their way out over the lyrics, and where they rest: the
// drawer slides as a tinted panel and turns to glass as it settles.
// NM_FIX_FRAMES names where the frames go.
func TestCommentDrawerShots(t *testing.T) {
	dir := os.Getenv("NM_FIX_FRAMES")
	if dir == "" {
		t.Skip("set NM_FIX_FRAMES")
	}
	_ = dir
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.LyricBlur = true
	a.settings.LyricBlurLevel = 0.5
	a.pal.accent = ui.Hex("#e8423f")
	a.pl.Cue([]netease.Track{{ID: 13, Name: "Viva La Vida", Artists: []netease.Artist{{Name: "Coldplay"}}, Duration: 240000}})
	lines := lyrics.Build("[00:00.00]I used to rule the world\n[00:06.00]Seas would rise when I gave the word\n[00:12.00]Now in the morning I sleep alone\n", "", "")
	a.pl.SetLyrics(lines)
	a.nowPlaying, a.npPane = true, paneLyrics
	a.pl.Hold(8 * time.Second)
	tt := ui.NewTester(a.view, 1600, 1000)
	tt.Frame()
	a.npComments = true
	for n := range 3 {
		tt.Advance(120 * time.Millisecond)
		tt.Frame()
		saveFixFrame(t, tt, "drawer-"+string(rune('0'+n))+".png")
	}
	tt.Advance(time.Second)
	tt.Frame()
	saveFixFrame(t, tt, "drawer-out.png")
}
