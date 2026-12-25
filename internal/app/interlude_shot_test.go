package app

import (
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/lyrics"
	"netease-music-mygo/internal/netease"
)

// The play page over a long silence between two lines, as the dots come in:
// NM_FIX_FRAMES names where the frames go.
func TestInterludeDotsShot(t *testing.T) {
	dir := os.Getenv("NM_FIX_FRAMES")
	if dir == "" {
		t.Skip("set NM_FIX_FRAMES")
	}
	_ = dir
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.NpLight = true
	a.pal.accent = ui.Hex("#e8423f")
	a.pl.Cue([]netease.Track{{ID: 7, Name: "Viva La Vida", Artists: []netease.Artist{{Name: "Coldplay"}}, Duration: 240000}})
	// A silence of sixteen seconds: the dots are for long ones (8s and more).
	lrc := "[00:00.00]I used to rule the world\n[00:04.00]Seas would rise\n[00:20.00]Now in the morning I sleep alone\n"
	// With a translation under the line, as most songs have: the dots go in
	// the gap under both (the user, 2026-12-06).
	tr := "[00:00.00]我曾主宰世界\n[00:04.00]海水会涨起\n[00:20.00]如今清晨我独自入眠\n"
	lines := lyrics.Build(lrc, tr, "")
	a.pl.SetLyrics(lines)
	a.nowPlaying = true
	tt := ui.NewTester(a.view, 1440, 900)
	tt.Frame()
	for n, at := range []time.Duration{6000, 12000, 19000} {
		a.pl.Hold(at * time.Millisecond)
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		saveFixFrame(t, tt, "interlude-"+string(rune('0'+n))+".png")
	}
}
