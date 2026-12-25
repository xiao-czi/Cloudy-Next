package app

import (
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
)

// The row of the dots at a few points of coming in, for the eyes: it opens
// from no height to a line's, the dots rising with it.
func TestInterludeRowShot(t *testing.T) {
	dir := os.Getenv("NM_FIX_FRAMES")
	if dir == "" {
		t.Skip("set NM_FIX_FRAMES")
	}
	a := newTestApp()
	a.settings = defaultSettings()
	st := linesStyle{size: 27, lineHeight: 1.35}
	for _, k := range []float32{0.25, 0.6, 1} {
		f := k
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Fill().Background(ui.RGB(40, 40, 48)).Padding(20).Children(func() {
				ui.Column(c).Gap(10).Children(func() {
					ui.Text(c, "line above").FontSize(27).TextColor(white)
					a.interludeRow(c, f, 0.6, st, false)
					ui.Text(c, "line below").FontSize(27).TextColor(white)
				})
			})
		}, 400, 260)
		tt.Frame()
		saveFixFrame(t, tt, "row-"+map[float32]string{0.25: "25", 0.6: "60", 1: "100"}[k]+".png")
	}
}
