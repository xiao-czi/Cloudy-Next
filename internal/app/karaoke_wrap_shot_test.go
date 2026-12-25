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

// A line sung, one row and two, with the fill and without: where a line that
// wraps shows doubled is where it shows. NM_FIX_FRAMES names the directory.
func TestKaraokeWrappedFrame(t *testing.T) {
	dir := os.Getenv("NM_FIX_FRAMES")
	if dir == "" {
		t.Skip("set NM_FIX_FRAMES")
	}
	texts := []string{
		"You know that I hate to admit it",
		"You know that I hate to admit it but I can't help myself from falling for you every single time",
	}
	for ti, text := range texts {
		for _, karaoke := range []bool{true, false} {
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.NpLight = true
			a.pal.accent = ui.Hex("#e8423f")
			a.pl.Cue([]netease.Track{{ID: 7, Name: "If I Can't Have You", Artists: []netease.Artist{{Name: "Shawn Mendes"}}, Duration: 200000}})
			lrc := fmt.Sprintf("[00:00.00]I know, that you're the feeling I'm missing\n[00:10.00]%s\n[00:20.00]But everything means nothing\n", text)
			lines := lyrics.Build(lrc, "", "")
			for i := range lines {
				lines[i].End = lines[i].At + 8*time.Second
				lines[i].Words = lyrics.SpreadWords(lines[i].Text, lines[i].At, lines[i].End)
			}
			lines[1].Translation = "你知道 我并不想承认这一切"
			a.pl.SetLyrics(lines)
			a.nowPlaying = true
			a.pl.Hold(14 * time.Second)
			tt := ui.NewTester(a.view, 1440, 900)
			tt.Frame()
			a.settings.LyricKaraoke = karaoke
			tt.Advance(time.Second)
			tt.Frame()
			saveFixFrame(t, tt, fmt.Sprintf("wrap%d-%s.png", ti, map[bool]string{true: "karaoke", false: "plain"}[karaoke]))
			// As after the settings view closes: the pane laid out anew.
			a.settingsView.open = true
			tt.Frame()
			a.settingsView.open = false
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			saveFixFrame(t, tt, fmt.Sprintf("wrap%d-%s-reflow.png", ti, map[bool]string{true: "karaoke", false: "plain"}[karaoke]))
		}
	}
}
