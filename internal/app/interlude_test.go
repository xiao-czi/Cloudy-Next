package app

import (
	"testing"
	"time"

	"netease-music-mygo/internal/lyrics"
)

// Where an interlude is, the dots come in after a while, not at its first
// beat; where the lines run on, they do not come at all.
func TestInterludeWhen(t *testing.T) {
	lines := []lyrics.Line{
		{At: 0, End: 4 * time.Second, Text: "I used to rule the world"},
		{At: 4 * time.Second, End: 14 * time.Second, Text: "Seas would rise"},
		{At: 18 * time.Second, End: 22 * time.Second, Text: "Now in the morning I sleep alone"},
	}
	if _, _, ok := interludeK(lines, 1, 5*time.Second); ok {
		t.Error("the dots came in at the first beat of the silence")
	}
	if k, through, ok := interludeK(lines, 1, 10*time.Second); !ok || k < 0.99 || through <= 0 || through >= 1 {
		t.Errorf("into the silence: %v, %v, %v", k, through, ok)
	}
	if _, _, ok := interludeK(lines, 0, 1*time.Second); ok {
		t.Error("the dots came where the next line follows at once")
	}
	if k, _, ok := interludeK(lines, 1, 17800*time.Millisecond); !ok || k > 0.99 {
		t.Errorf("as the next line comes: %v, %v", k, ok)
	}
	if k, _, _ := interludeK(lines, 1, 17950*time.Millisecond); k >= 1 {
		t.Errorf("the dots did not go as it came: %v", k)
	}
}

// A song's opening runs long more often than the silence between two lines:
// eight seconds of it want the dots, where between lines ten do (the user,
// 2026-12-07; eight, not seven, 2026-12-08).
func TestInterludeInTheOpening(t *testing.T) {
	long := []lyrics.Line{{At: 8 * time.Second, Text: "first"}}
	if k, _, ok := interludeK(long, -1, 4*time.Second); !ok || k < 0.99 {
		t.Errorf("in an opening of eight seconds, at four: %v, %v", k, ok)
	}
	short := []lyrics.Line{{At: 7500 * time.Millisecond, Text: "first"}}
	if _, _, ok := interludeK(short, -1, 2*time.Second); ok {
		t.Error("the dots came in an opening of seven and a half seconds")
	}
}

// The dots before the first line are for an opening with nothing in it: the
// credits hidden, they come; the credits shown, they keep away, for the
// opening is theirs (the user, 2026-12-08).
func TestIntroDotsOnlyWithCreditsHidden(t *testing.T) {
	shown := &app{settings: settings{HideCredits: false}}
	if shown.introDots() {
		t.Error("the dots came over the credits")
	}
	hidden := &app{settings: settings{HideCredits: true}}
	if !hidden.introDots() {
		t.Error("no dots in an opening with nothing in it")
	}
}

// The dots breathe as the rhythm page's do: steadily, all of them together,
// by a tenth either way.
func TestInterludeBreath(t *testing.T) {
	start := time.Unix(0, 0)
	lo, hi := float32(2), float32(0)
	for i := range 300 {
		b := interludeBreath(start.Add(time.Duration(i) * 20 * time.Millisecond))
		lo, hi = min(lo, b), max(hi, b)
	}
	if lo > 0.89 || hi < 1.11 {
		t.Errorf("the dots breathed %v to %v", lo, hi)
	}
}
