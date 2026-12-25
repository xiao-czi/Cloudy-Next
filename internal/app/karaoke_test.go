package app

import (
	"testing"
	"time"

	"netease-music-mygo/internal/lyrics"
)

// The fill runs from word to word as they are sung, and stops inside the
// one being sung.
func TestKaraokeReach(t *testing.T) {
	words := []lyrics.Word{
		{Text: "一", Start: 0, End: time.Second},
		{Text: "二", Start: time.Second, End: 2 * time.Second},
		{Text: "三", Start: 2 * time.Second, End: 3 * time.Second},
	}
	widths := []float32{10, 20, 30}
	cases := []struct {
		at   time.Duration
		want float32
	}{
		{-time.Second, 0},
		{0, 0},
		{500 * time.Millisecond, 5},
		{time.Second, 10},
		{1500 * time.Millisecond, 20},
		{2 * time.Second, 30},
		{2500 * time.Millisecond, 45},
		{4 * time.Second, 60},
	}
	for _, c := range cases {
		if got := karaokeReach(widths, words, c.at); got != c.want {
			t.Errorf("at %v: reach %v, want %v", c.at, got, c.want)
		}
	}
}

// A line's lit part is cut where the voice is, of its whole width.
func TestKaraokeClip(t *testing.T) {
	if got := karaokeClip(100, 25); got != 75 {
		t.Errorf("clip %v, want 75", got)
	}
	if got := karaokeClip(100, 140); got != 0 {
		t.Errorf("clip %v, want 0", got)
	}
}
