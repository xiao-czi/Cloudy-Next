package app

import (
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/lyrics"
	"netease-music-mygo/internal/netease"
)

// The sweep on a long English line that wraps, at a scale that shows a cut
// drifting: NM_FIX_FRAMES names where the frames go.
func TestSweepCutShot(t *testing.T) {
	dir := os.Getenv("NM_FIX_FRAMES")
	if dir == "" {
		t.Skip("set NM_FIX_FRAMES")
	}
	_ = dir
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.LyricKaraoke = true
	a.settings.LyricFill = "sweep"
	a.settings.NpLight = true
	a.pal.accent = ui.Hex("#e8423f")
	a.pl.Cue([]netease.Track{{ID: 7, Name: "Galway Girl", Artists: []netease.Artist{{Name: "Ed Sheeran"}}, Duration: 200000}})
	lrc := "[00:00.00]But she fell in love with an English man\n[00:20.00]And I want something just like this\n"
	lines := lyrics.Build(lrc, "", "")
	for i := range lines {
		lines[i].End = lines[i].At + 12*time.Second
		lines[i].Words = lyrics.SpreadWords(lines[i].Text, lines[i].At, lines[i].End)
	}
	a.pl.SetLyrics(lines)
	a.nowPlaying, a.npPane = true, paneLyrics
	a.pl.Hold(8 * time.Second)
	tt := ui.NewTester(a.view, 1100, 800)
	tt.SetScale(1.8)
	tt.Frame()
	a.settings.LyricKaraoke = true
	a.settings.LyricFill = "sweep"
	tt.Advance(time.Second)
	tt.Frame()
	saveFixFrame(t, tt, "sweep-cut.png")
	a.pl.Hold(11500 * time.Millisecond)
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	saveFixFrame(t, tt, "sweep-cut-late.png")
}
