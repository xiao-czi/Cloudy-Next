package app

import (
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// The 关于 page keeps the update rows that matter, without 发布渠道 and 下载源,
// and the 播放页 page offers 歌词柔光 (the user, 2026-12-06). NM_FIX_FRAMES
// names where the frames go.
func TestAboutAndGlowSettings(t *testing.T) {
	dir := os.Getenv("NM_FIX_FRAMES")
	if dir == "" {
		t.Skip("set NM_FIX_FRAMES")
	}
	_ = dir
	a := newTestApp()
	a.settings = defaultSettings()
	a.updates = true
	tt := ui.NewTester(a.view, 1200, 800)
	settle(tt)
	a.settingsView.open, a.settingsView.tab = true, settingsAbout
	settle(tt)
	settle(tt)
	for _, gone := range []string{"发布渠道", "下载源"} {
		if _, shown := tt.Find(gone); shown {
			t.Errorf("%s is still a row in 关于", gone)
		}
	}
	for _, kept := range []string{"提醒新版本", "自动安装更新"} {
		if _, shown := tt.Find(kept); !shown {
			t.Errorf("%s is gone from 关于", kept)
		}
	}
	saveFixFrame(t, tt, "settings-about.png")
	a.settingsView.tab = settingsNowPlaying
	settle(tt)
	pane, ok := tt.Find("播放页设置项")
	if !ok {
		t.Fatal("settings viewport missing")
	}
	tt.Scroll(pane.X+50, pane.Y+pane.H/2, 0, 1200)
	tt.Advance(time.Second)
	tt.Frame()
	settle(tt)
	if _, shown := tt.Find("歌词柔光"); !shown {
		t.Error("歌词柔光 is not offered in 播放页")
	}
	saveFixFrame(t, tt, "settings-playback.png")
}
