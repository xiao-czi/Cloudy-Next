package app

import (
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// The lyrics page of the settings and its desktop-lyric styles: 律动 has no
// switch, and 跟随系统 is one of the styles (the user, 2026-12-05).
// NM_FIX_FRAMES names where the frames go.
func TestLyricSettingsFrames(t *testing.T) {
	dir := os.Getenv("NM_FIX_FRAMES")
	if dir == "" {
		t.Skip("set NM_FIX_FRAMES")
	}
	_ = dir
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.DeskLyrics = true
	a.settings.DeskStyle = "auto"
	a.pl.Cue([]netease.Track{{ID: 1, Name: "Seven", Duration: 180000}})
	a.pl.SetLyrics(nil)
	tt := ui.NewTester(a.view, 1200, 800)
	settle(tt)
	a.settingsView.open, a.settingsView.tab = true, settingsLyrics
	settle(tt)
	settle(tt)
	if _, shown := tt.Find("律动"); shown {
		t.Error("律动 is still a switch in the settings")
	}
	if _, shown := tt.Find("丝滑滚动"); !shown {
		t.Error("the lyrics page is not showing")
	}
	saveFixFrame(t, tt, "settings-lyrics.png")
	// The styles, opened from the row.
	if _, ok := tt.Find("跟随系统"); !ok {
		t.Fatal("跟随系统 is not the style chosen")
	}
	if err := tt.Click("样式"); err == nil {
		tt.Advance(700 * time.Millisecond)
		tt.Frame()
		saveFixFrame(t, tt, "settings-desk-styles.png")
	}
}
