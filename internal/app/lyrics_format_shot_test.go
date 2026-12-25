package app

import (
	"os"
	"testing"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/lyrics"
	"netease-music-mygo/internal/netease"
)

// The formats of the lyrics dialog, LRC, SRT and word-timed 逐字 (the user,
// 2026-12-08). NM_FIX_FRAMES names where the frames go.
func TestLyricDownloadFormatShot(t *testing.T) {
	dir := os.Getenv("NM_FIX_FRAMES")
	if dir == "" {
		t.Skip("set NM_FIX_FRAMES")
	}
	_ = dir
	a := newTestApp()
	a.settings = defaultSettings()
	a.pl.Cue([]netease.Track{{ID: 9, Name: "夜曲", Duration: 200000}})
	a.pl.SetLyrics(lyrics.Build("[00:01]一群嗜血的蚂蚁", "", ""))
	tt := ui.NewTester(a.view, 700, 620)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	settle(tt)
	a.openLyricDownload(netease.Track{ID: 9, Name: "夜曲", Duration: 200000})
	settle(tt)
	if _, ok := tt.Find("逐字"); !ok {
		t.Error("逐字 is not a format of the lyrics dialog")
	}
	saveFixFrame(t, tt, "lyrics-format-lrc.png")
	if err := tt.Click("逐字"); err != nil {
		t.Error(err)
	}
	settle(tt)
	if _, ok := tt.Find("包含翻译"); !ok {
		t.Error("translation options went away for the word-timed file")
	}
	if _, ok := tt.Find("分离翻译"); ok {
		t.Error("分离翻译 stays for the word-timed file, which has no second file")
	}
	saveFixFrame(t, tt, "lyrics-format-yrc.png")
}
