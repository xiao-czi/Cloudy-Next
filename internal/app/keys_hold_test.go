package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// holdProbe stands in for the system and the clock while → is tested: down
// says whether the key is held, and the clock moves only as the test says.
func holdProbe(t *testing.T) (setDown func(bool), advance func(time.Duration)) {
	t.Helper()
	savedDown, savedNow := arrowKeyDown, seekNow
	down := false
	now := time.Unix(1_000_000, 0)
	arrowKeyDown = func() (bool, bool) { return down, true }
	seekNow = func() time.Time { return now }
	t.Cleanup(func() { arrowKeyDown, seekNow = savedDown, savedNow })
	return func(v bool) { down = v }, func(d time.Duration) { now = now.Add(d) }
}

// → held down plays at twice the speed once it has been held a moment, and
// is let go when the key comes up; a tap on it seeks on once, once let go
// (the user, 2026-12-13).
func TestArrowHoldSpeed(t *testing.T) {
	setDown, advance := holdProbe(t)
	a := playerBarLayoutApp()
	a.settings.ArrowHoldSpeed = true
	tt := playerBarTester(a, 1280)
	at := func() time.Duration { return a.pl.Position() }
	tick := func(d time.Duration) {
		advance(d)
		tt.Advance(d)
		tt.Frame()
	}

	// A tap: down, then up before the wait: seeks once, when let go.
	start := at()
	setDown(true)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	tick(arrowHoldPoll)
	if got := at() - start; got != 0 {
		t.Fatalf("while → is only down it moved %v, want nothing yet", got)
	}
	setDown(false)
	tick(arrowHoldPoll)
	if got := at() - start; got != seekStep {
		t.Fatalf("a tap on → moved %v, want %v", got, seekStep)
	}
	if a.pl.HoldSpeed != 0 {
		t.Fatalf("after a tap HoldSpeed is %v, want 0", a.pl.HoldSpeed)
	}
	// The frames after a tap leave playback where it was put.
	tick(arrowHoldPoll)
	tick(arrowHoldPoll)
	if got := at() - start; got != seekStep {
		t.Fatalf("after a tap → moved %v over all, want %v", got, seekStep)
	}

	// A hold: down past the wait, with the repeats the system sends: plays
	// at twice the speed, and never seeks.
	start = at()
	setDown(true)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	for range 10 {
		tick(arrowHoldPoll)
		tt.Key(0, ui.KeyRight) // a repeat of the key held
		tt.Frame()
	}
	if got := at() - start; got != 0 {
		t.Fatalf("a hold on → moved %v, want no seek", got)
	}
	if a.pl.HoldSpeed != arrowHoldSpeed {
		t.Fatalf("held past the wait: HoldSpeed is %v, want %v", a.pl.HoldSpeed, arrowHoldSpeed)
	}
	if !tt.HasText("2x 倍速播放中") {
		t.Fatalf("holding → did not show the speed toast: %q", tt.Texts())
	}
	// Let go: back to the speed it would play at, and the toast goes.
	setDown(false)
	tick(arrowHoldPoll)
	if a.pl.HoldSpeed != 0 {
		t.Fatalf("let go: HoldSpeed is %v, want 0", a.pl.HoldSpeed)
	}
	tick(arrowHoldPoll)
	if tt.HasText("2x 倍速播放中") {
		t.Fatalf("letting go did not close the speed toast: %q", tt.Texts())
	}
	tick(arrowHoldPoll)
	if got := at() - start; got != 0 {
		t.Fatalf("a hold on → moved %v in all, want no seek", got)
	}

	// With the switch off, → goes on as it always has, at once.
	a.settings.ArrowHoldSpeed = false
	start = at()
	setDown(true)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if got := at() - start; got != seekStep {
		t.Fatalf("switch off: → moved %v, want %v at once", got, seekStep)
	}
	if a.pl.HoldSpeed != 0 {
		t.Fatalf("switch off: HoldSpeed is %v, want 0", a.pl.HoldSpeed)
	}
	setDown(false)
	tick(arrowHoldPoll)
}
