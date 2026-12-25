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

// The pane's room is the pane's, not the line's: a line already set wider than
// the pane kept its own width and never wrapped (the user, 2026-12-06).
func TestLyricRoomIsThePanes(t *testing.T) {
	view := ui.Rect{W: 613, H: 600}
	if got := lyricRoom(view, linesStyle{}); got != 605 {
		t.Fatalf("room %v, want the pane less its right padding", got)
	}
	turned := linesStyle{arcInset: 125, tilt: 1}
	if got := lyricRoom(view, turned); got != 613-8-125 {
		t.Fatalf("room with the arc %v", got)
	}
	if got := lyricRoom(ui.Rect{}, linesStyle{}); got != 80 {
		t.Fatalf("room of an unlaid pane %v, want the floor", got)
	}
}

// A long line sung from the very first frame, at a pane as narrow as the one in
// the report: it has to break onto a second row rather than run off the pane.
// NM_FIX_FRAMES names the directory of the frames.
func TestSweepFirstFrameWraps(t *testing.T) {
	dir := os.Getenv("NM_FIX_FRAMES")
	if dir == "" {
		t.Skip("set NM_FIX_FRAMES")
	}
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.NpLight = false
	a.settings.LyricKaraoke = true
	a.settings.LyricFill = "sweep"
	a.pal.accent = ui.Hex("#e8423f")
	a.pl.Cue([]netease.Track{{ID: 7, Name: "Try Everything", Artists: []netease.Artist{{Name: "Shakira"}}, Duration: 200000}})
	lrc := "[00:00.00]Oh oh oh oh ooh\n[00:04.00]I messed up tonight, I lost another fight, I lost another fight and I keep on getting up\n[00:20.00]Birds don't just fly they fall down and get up\n"
	lines := lyrics.Build(lrc, "", "")
	for i := range lines {
		lines[i].End = lines[i].At + 8*time.Second
		lines[i].Words = lyrics.SpreadWords(lines[i].Text, lines[i].At, lines[i].End)
	}
	lines[1].Translation = "今晚我又搞砸了，我又输掉一场比赛"
	a.pl.SetLyrics(lines)
	a.nowPlaying = true
	tt := ui.NewTester(a.view, 1270, 760)
	a.pl.Hold(6 * time.Second)
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	saveFixFrame(t, tt, fmt.Sprintf("sweep-narrow.png"))
}

// The glow under letters timed word by word: only the letters sung glow, not
// the word as soon as it begins (the user, 2026-12-06).
func TestGlowLightsLettersSung(t *testing.T) {
	dir := os.Getenv("NM_FIX_FRAMES")
	if dir == "" {
		t.Skip("set NM_FIX_FRAMES")
	}
	line := lyrics.Line{At: 0, End: 8 * time.Second, Text: "Why do the stars", Timed: true,
		Words: []lyrics.Word{
			{Text: "Why do ", Start: 0, End: 2 * time.Second},
			{Text: "the stars", Start: 2 * time.Second, End: 8 * time.Second},
		}}
	a := &app{settings: settings{GlowLevel: 0.8}, glowColor: white}
	a.pal.accent = ui.Hex("#e8423f")
	tt := ui.NewTester(func(c *ui.Context) {
		c.Root().Background(ui.Hex("#101014"))
		ui.Box(c).Absolute().Left(30).Top(40).Width(520).Height(120).Children(func() {
			// The light alone on black, so how far it reaches is what the
			// frame shows; the letters it sits under are the fill, elsewhere.
			a.lineGlow(c, line, 4*time.Second, linesStyle{size: 40, weight: 800, lineHeight: 1.25}, 520)
		})
	}, 620, 200)
	tt.Frame()
	saveFixFrame(t, tt, "glow-letters.png")
}

// The sweep with the light left on: its glow is laid out row by row with the
// letters, so it sits under them rather than over a run wrapped on lines of
// its own (the user, 2026-12-06).
func TestSweepGlowsUnderItsLetters(t *testing.T) {
	dir := os.Getenv("NM_FIX_FRAMES")
	if dir == "" {
		t.Skip("set NM_FIX_FRAMES")
	}
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.NpLight = true
	a.settings.LyricGlowOff = false
	a.settings.GlowLevel = 0.8
	a.settings.LyricKaraoke = true
	a.settings.LyricFill = "sweep"
	a.pal.accent = ui.Hex("#e8423f")
	a.pl.Cue([]netease.Track{{ID: 7, Name: "Try Everything", Artists: []netease.Artist{{Name: "Shakira"}}, Duration: 200000}})
	lrc := "[00:00.00]Oh oh oh oh ooh\n[00:04.00]I messed up tonight, I lost another fight, I lost another fight and I keep on getting up\n[00:20.00]Birds don't just fly they fall down and get up\n"
	lines := lyrics.Build(lrc, "", "")
	for i := range lines {
		lines[i].End = lines[i].At + 8*time.Second
		lines[i].Words = lyrics.SpreadWords(lines[i].Text, lines[i].At, lines[i].End)
	}
	a.pl.SetLyrics(lines)
	a.nowPlaying = true
	tt := ui.NewTester(a.view, 1270, 760)
	a.pl.Hold(6 * time.Second)
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	saveFixFrame(t, tt, "sweep-glow.png")
}

// The same sweep where the lyric times the line whole and gives no words: it
// cuts across the letters rather than falling back to the letter-at-a-time
// fill (the user, 2026-12-06).
func TestSweepWholeLineCuts(t *testing.T) {
	dir := os.Getenv("NM_FIX_FRAMES")
	if dir == "" {
		t.Skip("set NM_FIX_FRAMES")
	}
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.NpLight = false
	a.settings.LyricKaraoke = true
	a.settings.LyricFill = "sweep"
	a.pal.accent = ui.Hex("#e8423f")
	a.pl.Cue([]netease.Track{{ID: 7, Name: "Try Everything", Artists: []netease.Artist{{Name: "Shakira"}}, Duration: 200000}})
	lrc := "[00:00.00]Oh oh oh oh ooh\n[00:04.00]I messed up tonight, I lost another fight, I lost another fight and I keep on getting up\n"
	a.pl.SetLyrics(lyrics.Build(lrc, "", ""))
	a.nowPlaying = true
	tt := ui.NewTester(a.view, 1270, 760)
	a.pl.Hold(6 * time.Second)
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	saveFixFrame(t, tt, "sweep-whole.png")
}
