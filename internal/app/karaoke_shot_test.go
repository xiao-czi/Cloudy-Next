package app

import (
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/lyrics"
	"netease-music-mygo/internal/netease"
)

// A frame of the stage with the karaoke fill, and one without, for the
// eyes: NM_FIX_FRAMES names the directory they go in.
func TestKaraokeFrames(t *testing.T) {
	dir := os.Getenv("NM_FIX_FRAMES")
	if dir == "" {
		t.Skip("set NM_FIX_FRAMES")
	}
	for _, karaoke := range []bool{true, false} {
		a := newTestApp()
		a.settings = defaultSettings()
		a.settings.LyricKaraoke = karaoke
		a.pl.Cue([]netease.Track{{ID: 7, Name: "夜空中最亮的星", Artists: []netease.Artist{{Name: "逃跑计划"}}, Duration: 200000}})
		lines := lyrics.Build("[00:00.00]夜空中最亮的星\n[00:10.00]能否听清\n[00:20.00]那仰望的人\n", "", "")
		for i := range lines {
			lines[i].End = lines[i].At + 8*time.Second
			lines[i].Words = lyrics.SpreadWords(lines[i].Text, lines[i].At, lines[i].End)
		}
		a.pl.SetLyrics(lines)
		a.nowPlaying, a.npPane = true, paneLyrics
		a.pl.Hold(13 * time.Second)
		tt := ui.NewTester(a.view, 1440, 900)
		tt.Frame()
		// Settings may be read from disk as the first frame is built.
		a.settings.LyricKaraoke = karaoke
		tt.Advance(time.Second)
		tt.Frame()
		name := "lyrics-plain.png"
		if karaoke {
			name = "lyrics-karaoke.png"
		}
		saveFixFrame(t, tt, name)

		a.npPane = paneStage
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		name = "stage-plain.png"
		if karaoke {
			name = "stage-karaoke.png"
		}
		saveFixFrame(t, tt, name)

		if karaoke {
			a.nowPlaying = false
			a.settingsView.open, a.settingsView.tab = true, settingsLyrics
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			saveFixFrame(t, tt, "settings-lyrics.png")
		}
	}
}
