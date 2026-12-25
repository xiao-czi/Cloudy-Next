package app

import (
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestToastLinkShot(t *testing.T) {
	dir := os.Getenv("NM_FIX_FRAMES")
	if dir == "" {
		t.Skip("set NM_FIX_FRAMES")
	}
	a := newTestApp()
	a.settings = defaultSettings()
	a.toast = "歌词视频已保存到 C:\\Users\\austi\\Downloads\\胡夏 - 同桌的你 桌面歌词.mov"
	a.toastAction = "打开文件夹"
	a.toastDo = func() {}
	tt := ui.NewTester(a.view, 1440, 900)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	saveFixFrame(t, tt, "toast-link.png")
	a.nowPlaying = true
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	saveFixFrame(t, tt, "toast-link-np.png")
}
