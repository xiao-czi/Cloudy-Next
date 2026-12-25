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

// The song just begun, its first line the one sung: the list cannot scroll it
// down any further, and it used to sit on the pane's top edge, faded there.
// NM_FIX_FRAMES names the frames it saves.
func TestFirstLineTopShot(t *testing.T) {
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
	a.pl.Cue([]netease.Track{{ID: 12, Name: "小寒", Artists: []netease.Artist{{Name: "音频怪物"}}, Duration: 200000}})
	lrc := ""
	for i := range 20 {
		lrc += fmt.Sprintf("[%02d:%02d.00]Line number %d of the song\n", i*5/60, i*5%60, i+1)
	}
	a.pl.SetLyrics(lyrics.Build(lrc, "", ""))
	a.nowPlaying = true
	a.pl.Hold(time.Second)
	tt := ui.NewTester(a.view, 1440, 900)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	saveFixFrame(t, tt, "first-line.png")
	a.pl.Hold(12 * time.Second)
	tt.Advance(1200 * time.Millisecond)
	tt.Frame()
	saveFixFrame(t, tt, "third-line.png")
}
