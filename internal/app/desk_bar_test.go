package app

import (
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// The capsule's bar: how far the song has played along the foot of it, and a
// press or a drag there moving the song (desk_bar.go). NM_FIX_FRAMES names
// where its pictures go.
func TestDeskBarSeeks(t *testing.T) {
	a := deskFillApp("glyph", true)
	a.settings.DeskStyle = "glass"
	a.pl.Hold(3 * time.Second)
	w, h := a.deskSize()
	tt := ui.NewTester(a.deskView, w, h)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if dir := os.Getenv("NM_FIX_FRAMES"); dir != "" {
		saveFixFrame(t, tt, "desk-bar.png")
	}

	// Under the pointer, at the middle of the bar.
	r := a.deskBarRect()
	if r.W <= 0 {
		t.Fatal("the capsule has no bar")
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	if !a.desk.seek.hot {
		t.Error("the pointer on the bar is not on it")
	}
	if dir := os.Getenv("NM_FIX_FRAMES"); dir != "" {
		saveFixFrame(t, tt, "desk-bar-hot.png")
	}

	// Pressed a quarter along it: the song goes there, and the time shows it.
	// The song is 200 s: a quarter along it is 50, to a second.
	tt.Press(r.X+r.W/4, r.Y+r.H/2)
	tt.Advance(60 * time.Millisecond)
	tt.Frame()
	if got := a.desk.seek.v; got < 48 || got > 52 {
		t.Errorf("pressed a quarter along, the bar is at %v s", got)
	}
	tt.Release(r.X+r.W/4, r.Y+r.H/2)
	tt.Frame()
	if pos := a.pl.Position(); pos < 48*time.Second || pos > 52*time.Second {
		t.Errorf("let go a quarter along, the song is at %v", pos)
	}
	// Off the bar, the pointer moves the lyrics again: the press is not a
	// seek.
	tt.Press(4, 4)
	tt.Frame()
	if a.desk.seek.held {
		t.Error("a press off the bar took the song")
	}
	tt.Release(4, 4)
	tt.Frame()
}

// Without a capsule there is no bar: the styles with no fill under the words
// show them as they were.
func TestDeskBarOnlyInCapsules(t *testing.T) {
	a := deskFillApp("glyph", true)
	a.settings.DeskStyle = "outline"
	a.pl.Hold(3 * time.Second)
	tt := ui.NewTester(a.deskView, deskW, a.deskLieH())
	tt.Frame()
	if r := a.deskBarRect(); r.W > 0 {
		t.Errorf("outline lyrics have a bar: %v", r)
	}
}
