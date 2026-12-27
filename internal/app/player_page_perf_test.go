package app

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// The software path keeps the backdrop canvas tiny and paints the shot
// previews without shaders, so opening Now Playing or its settings page does
// not freeze the UI thread.
func TestCPUPreviewAndBackdropStayLight(t *testing.T) {
	cw, ch := cpuBackdropSize(1440, 900)
	if cw < 2 || ch < 2 || cw*ch > cpuBackdropPixels*2 {
		t.Fatalf("CPU backdrop canvas %dx%d is too large or empty", cw, ch)
	}
	if cw <= ch {
		t.Fatalf("CPU backdrop canvas %dx%d did not keep a landscape shape", cw, ch)
	}

	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.Fog, a.settings.FogStyle = true, "bokeh"
	a.pl.Cue([]netease.Track{{ID: 7, Name: "七", Duration: 200000}})
	tt := ui.NewTester(func(c *ui.Context) { a.nowPlayingPreview(c) }, 600, 240)
	tt.Frame()
	pv := &a.settingsView.preview
	if pv.canvas != nil {
		t.Fatal("CPU preview painted the scene shader into a canvas")
	}
	if pv.at.IsZero() || pv.shown.moving {
		t.Fatalf("CPU preview state: at=%v moving=%v", pv.at, pv.shown.moving)
	}
}

func TestSweepRateCapsAt60AndDropsTo30WhenCovered(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	if got := a.sweepRate(); got != sweepFPS {
		t.Fatalf("uncovered sweep rate = %v, want %v", got, sweepFPS)
	}
	for name, cover := range map[string]func(){
		"settings": func() { a.settingsView.open = true },
		"dialog":   func() { a.dialogsUp = 1 },
		"menu":     func() { a.menu.open = true },
	} {
		wasSettings, wasDialogs, wasMenu := a.settingsView.open, a.dialogsUp, a.menu.open
		cover()
		if got := a.sweepRate(); got != sweepCoveredFPS {
			t.Errorf("%s covered sweep rate = %v, want %v", name, got, sweepCoveredFPS)
		}
		a.settingsView.open, a.dialogsUp, a.menu.open = wasSettings, wasDialogs, wasMenu
	}
	a.settings.PowerSaver = true
	if got := a.sweepRate(); got != sweepCoveredFPS {
		t.Errorf("power saver sweep rate = %v, want %v", got, sweepCoveredFPS)
	}
}
