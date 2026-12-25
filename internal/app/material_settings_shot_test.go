package app

import (
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// The materials are 纯色 and 封面色, and no 全局液态玻璃 switch is under them:
// the window is the cover's colors with a glass bar and glass panels (the
// user, 2026-12-06). NM_FIX_FRAMES names where the frame goes.
func TestMaterialSettingsFrames(t *testing.T) {
	if os.Getenv("NM_FIX_FRAMES") == "" {
		t.Skip("set NM_FIX_FRAMES")
	}
	a := newTestApp()
	a.settings = defaultSettings()
	a.settingsView.open, a.settingsView.tab = true, settingsAppearance
	tt := ui.NewTester(a.view, 1440, 900)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	for range 3 {
		tt.Frame()
	}
	if got := a.settings.material(); got != materialCover {
		t.Errorf("material %d, want 封面色", got)
	}
	for _, label := range []string{"纯色", "封面色"} {
		if _, ok := tt.Find(label); !ok {
			t.Errorf("%s card missing", label)
		}
	}
	if _, ok := tt.Find("切换全局液态玻璃"); ok {
		t.Error("the global glass switch is still offered")
	}
	if _, ok := tt.Find("无视系统透明效果设置"); ok {
		t.Error("the system transparency switch is still offered")
	}
	saveFixFrame(t, tt, "material.png")
	// Windows's transparency effects off: the glass is still there.
	a.sysOpaque = true
	tt.Frame()
	saveFixFrame(t, tt, "material-opaque.png")
	a.sysOpaque = false
	tt.Frame()
	if pane, ok := tt.Find("外观设置项"); ok {
		tt.Scroll(pane.X+50, pane.Y+pane.H/2, 0, 900)
		tt.Advance(time.Second)
		tt.Frame()
		// The sliders under the glass keep their say with the switch gone.
		for _, label := range []string{"玻璃透明度", "折射强度"} {
			if _, ok := tt.Find(label); !ok {
				t.Errorf("%s is gone", label)
			}
		}
		saveFixFrame(t, tt, "material-rows.png")
	}
}
