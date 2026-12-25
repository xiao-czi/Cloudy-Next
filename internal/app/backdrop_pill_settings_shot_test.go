package app

import (
	"os"
	"testing"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// The slider of the exported capsule's opacity, under 歌词视频 (the user,
// 2026-12-06). NM_FIX_FRAMES names where the frame goes.
func TestPillAlphaSliderShot(t *testing.T) {
	dir := os.Getenv("NM_FIX_FRAMES")
	if dir == "" {
		t.Skip("set NM_FIX_FRAMES")
	}
	_ = dir
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.Fog, a.settings.FogStyle = true, "cover"
	a.settings.VideoPill = true
	a.pl.Cue([]netease.Track{{ID: 1, Name: "Seven", Duration: 180000}})
	a.pl.SetLyrics(nil)
	tt := ui.NewTester(a.view, 1200, 900)
	settle(tt)
	a.settingsView.open, a.settingsView.tab = true, settingsLyrics
	settle(tt)
	settle(tt)
	if _, ok := tt.Find("胶囊不透明度"); !ok {
		t.Error("胶囊不透明度 is not under 歌词视频")
	}
	if _, ok := tt.Find("字的不透明度"); !ok {
		t.Error("字的不透明度 is not under 歌词视频")
	}
	saveFixFrame(t, tt, "settings-pill-alpha.png")
}
