package app

import (
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/lyrics"
	"netease-music-mygo/internal/netease"
)

// The pointer resting on a line of the lyrics with the comments out marks it
// with the card round it, but lifts neither the line nor its sharpness: the
// lyrics are a backdrop then (the user, 2026-12-05 and 2026-12-06).
// NM_FIX_FRAMES names where the frames go.
func TestCommentsHoverFrames(t *testing.T) {
	dir := os.Getenv("NM_FIX_FRAMES")
	if dir == "" {
		t.Skip("set NM_FIX_FRAMES")
	}
	_ = dir
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.LyricKaraoke = true
	a.pl.Cue([]netease.Track{{ID: 7, Name: "Be What You Wanna Be", Artists: []netease.Artist{{Name: "Darin"}}, Duration: 200000}})
	lines := lyrics.Build("[00:00.00]you can be just the one you wanna be\n[00:10.00]doctor, actor, lawyer or a singer\n[00:20.00]why not something like your old man\n", "", "")
	for i := range lines {
		lines[i].End = lines[i].At + 8*time.Second
		lines[i].Words = lyrics.SpreadWords(lines[i].Text, lines[i].At, lines[i].End)
	}
	a.pl.SetLyrics(lines)
	a.nowPlaying, a.npPane = true, paneLyrics
	a.pl.Hold(13 * time.Second)
	tt := ui.NewTester(a.view, 1440, 900)
	tt.Frame()
	a.npComments = true
	tt.Advance(2200 * time.Millisecond)
	tt.Frame()
	// The pointer over the line after the one sung.
	if r, ok := tt.Find("doctor, actor, lawyer or a singer"); ok {
		tt.Move(r.X+r.W/2, r.Y+r.H/2)
		tt.Advance(200 * time.Millisecond)
		tt.Frame()
		saveFixFrame(t, tt, "comments-hover.png")
		return
	}
	t.Fatal("the lyric line is not laid out")
}
