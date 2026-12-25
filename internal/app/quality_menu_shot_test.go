package app

import (
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/lyrics"
	"netease-music-mygo/internal/netease"
)

// A frame of the quality menu of a song NetEase serves to 320k only: the
// levels above it are not listed, and each says how large its file is.
// NM_FIX_FRAMES names the directory the frame goes in.
func TestQualityMenuFrame(t *testing.T) {
	dir := os.Getenv("NM_FIX_FRAMES")
	if dir == "" {
		t.Skip("set NM_FIX_FRAMES")
	}
	_ = dir
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.Quality = "exhigh"
	tr := netease.Track{ID: 7, Name: "Be What You Wanna Be", Artists: []netease.Artist{{Name: "Darin"}}, Duration: 200000}
	a.pl.Cue([]netease.Track{tr})
	lines := lyrics.Build("[00:00.00]you can be just the one you wanna be\n[00:10.00]doctor, actor, lawyer or a singer\n", "", "")
	a.pl.SetLyrics(lines)
	a.nowPlaying, a.npPane = true, paneLyrics
	a.pl.Hold(3 * time.Second)
	a.qualities = map[int64]map[string]int64{7: {
		"standard": 5 << 20, "higher": 8 << 20, "exhigh": 12 << 20,
	}}
	tt := ui.NewTester(a.view, 1280, 860)
	tt.Frame()
	q := a.qualityAction(&tr)
	a.openMenu(760, 120, 120, true, [][]menuAction{{q}}, nil)
	a.menu.sub = &q
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	saveFixFrame(t, tt, "quality-menu.png")
}
