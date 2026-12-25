package app

import (
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/lyrics"
	"netease-music-mygo/internal/netease"
)

// A frame of the lyrics with the comments out, for the eyes: the line sung
// is a backdrop then, no brighter than the rest. NM_FIX_FRAMES names the
// directory the frame goes in.
func TestCommentsMuteFrames(t *testing.T) {
	dir := os.Getenv("NM_FIX_FRAMES")
	if dir == "" {
		t.Skip("set NM_FIX_FRAMES")
	}
	_ = dir
	for _, out := range []bool{false, true} {
		a := newTestApp()
		a.settings = defaultSettings()
		a.settings.LyricKaraoke = true
		a.pl.Cue([]netease.Track{{ID: 7, Name: "Viva La Vida", Artists: []netease.Artist{{Name: "Coldplay"}}, Duration: 200000}})
		lines := lyrics.Build("[00:00.00]I used to rule the world\n[00:10.00]Seas would rise when I gave the word\n[00:20.00]Now in the morning I sleep alone\n", "", "")
		for i := range lines {
			lines[i].End = lines[i].At + 8*time.Second
			lines[i].Words = lyrics.SpreadWords(lines[i].Text, lines[i].At, lines[i].End)
		}
		a.pl.SetLyrics(lines)
		a.nowPlaying, a.npPane = true, paneLyrics
		a.pl.Hold(13 * time.Second)
		tt := ui.NewTester(a.view, 1440, 900)
		tt.Frame()
		a.npComments = out
		tt.Advance(2200 * time.Millisecond)
		tt.Frame()
		name := "comments-off.png"
		if out {
			name = "comments-on.png"
		}
		saveFixFrame(t, tt, name)
	}
}
