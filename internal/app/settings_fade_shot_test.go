package app

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// A dialog whose panes are glazed does not fly out of what opened it: a clip
// under a transform is drawn on the CPU, which draws no glass, so the settings
// opening over Now Playing flashed white frame after frame (the user,
// 2026-12-06). It grows out of the gear instead, placed and clipped, which
// keeps the glass; a dialog with no control to come out of, or plain panes,
// still flies.
func TestGlazedDialogsFadeInsteadOfFlying(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.motion = motionFull
	if a.dialogFlies(true) {
		t.Error("a glazed dialog flies, its glass drawn on the CPU as it goes")
	}
	if a.dialogFlies(false) {
		t.Error("a dialog flies without a control to come out of")
	}
	a.settings.GlassPanels = true
	a.settings.GlobalGlass = true
	if a.dialogFlies(true) {
		t.Error("a dialog of glass panes 2 flies")
	}
	// Plain, it flies again.
	a.settings.GlassPanels, a.settings.GlobalGlass = false, false
	if !a.dialogFlies(true) {
		t.Error("a plain dialog does not fly")
	}
	// Under power saving the panes are plain too, however they are chosen.
	a.settings.GlassPanels = true
	a.settings.PowerSaver = true
	if !a.dialogFlies(true) {
		t.Error("a dialog under power saving does not fly")
	}
}

// The settings growing out of the gear over Now Playing: the frame goes from
// the gear's size to the pane's, the glass of the pane all the way, and the
// content sits at its last place from the first frame (the user, 2026-12-06).
func TestSettingsGrowsFromGear(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.motion = motionFull
	a.nowPlaying, a.npPane = true, paneLyrics
	tt := ui.NewTester(a.view, 1440, 900)
	tt.Frame()
	tt.Frame()
	a.growFromRect("settings", ui.Rect{X: 1392, Y: 18, W: 30, H: 30}, 9)
	a.settingsView.open = true
	tt.Advance(16 * time.Millisecond)
	tt.Frame()
	from, k := a.dialogGrowFrom, a.dialogGrowK
	if from.W != 30 || from.H != 30 {
		t.Errorf("the pane grew out of %v, not the gear", from)
	}
	if k >= 1 {
		t.Errorf("the pane is already full at once: k=%v", k)
	}
	target := float32(min(940, 1440-48))
	if w := from.W + (target-from.W)*k; w > 200 {
		t.Errorf("the pane is %v wide at once, not grown out of the gear", w)
	}
	tt.Advance(2 * time.Second)
	tt.Frame()
	// Full, the left column of the settings is drawn, each tab where the
	// pane's size puts it.
	if _, ok := tt.Find("外观"); !ok {
		t.Error("the settings never came to their size")
	}
}

// The settings growing in over Now Playing, a frame at a time: the pane keeps
// its glass and its size at the end, and the content is uncovered from the
// gear out. NM_FIX_FRAMES names where the frames go.
func TestSettingsFadeFrames(t *testing.T) {
	if os.Getenv("NM_FIX_FRAMES") == "" {
		t.Skip("set NM_FIX_FRAMES")
	}
	a := newTestApp()
	a.settings = defaultSettings()
	a.nowPlaying, a.npPane = true, paneLyrics
	tt := ui.NewTester(a.view, 1440, 900)
	tt.Frame()
	tt.Frame()
	a.growFromRect("settings", ui.Rect{X: 1392, Y: 18, W: 30, H: 30}, 9)
	a.settingsView.open = true
	a.settingsView.tab = settingsAppearance
	for i := range 18 {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		if i%6 == 5 {
			saveFixFrame(t, tt, fmt.Sprintf("fade%d.png", i/6))
		}
	}
}
