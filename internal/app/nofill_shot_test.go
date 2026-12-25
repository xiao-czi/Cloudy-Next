package app

import (
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/lyrics"
	"netease-music-mygo/internal/netease"
)

// Frames of a song whose lyrics come whole lines at a time (their words
// spread evenly, no word times), under the fills the settings offer, for the
// eyes: NM_FIX_FRAMES names the directory they go in.
func TestNoWordsFillFrames(t *testing.T) {
	dir := os.Getenv("NM_FIX_FRAMES")
	if dir == "" {
		t.Skip("set NM_FIX_FRAMES")
	}
	type look struct {
		name                  string
		karaoke, whole, words bool
	}
	looks := []look{
		{"off", false, true, true},
		{"words-nofill-off", false, false, false},
		{"words-nofill-on", false, false, true},
	}
	for _, lk := range looks {
		a := newTestApp()
		a.settings = defaultSettings()
		a.settings.LyricKaraoke, a.settings.NpWholeLines = lk.karaoke, lk.whole
		a.settings.FillNoWords = lk.words
		a.pl.Cue([]netease.Track{{ID: 7, Name: "灰色と青", Artists: []netease.Artist{{Name: "米津玄師"}}, Duration: 200000}})
		lines := lyrics.Build("[00:00.00]今はなんだかひどく虚しい\n[00:10.00]変わらない何かがありますように\n[00:20.00]窓の外を眺める\n", "", "")
		a.pl.SetLyrics(lines)
		a.nowPlaying, a.npPane = true, paneLyrics
		a.pl.Hold(14 * time.Second)
		tt := ui.NewTester(a.view, 1440, 900)
		tt.Frame()
		a.settings.LyricKaraoke, a.settings.NpWholeLines = lk.karaoke, lk.whole
		a.settings.FillNoWords = lk.words
		tt.Advance(time.Second)
		tt.Frame()
		saveFixFrame(t, tt, "fill-"+lk.name+".png")
	}
}
