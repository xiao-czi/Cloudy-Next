package player

import (
	"testing"
	"time"

	"netease-music-mygo/internal/netease"
)

func TestPrevRestoresSpotAfterNext(t *testing.T) {
	p := &Player{
		at:    0,
		queue: []netease.Track{{ID: 1, Duration: 200000}, {ID: 2, Duration: 200000}},
		order: []int{0, 1},
	}
	p.track = &p.queue[0]
	p.pending = 40 * time.Second
	p.rememberPrev()
	p.at = 1
	p.track = &p.queue[1]

	if got := p.prevFrom(0); got != 40*time.Second {
		t.Fatalf("saved spot = %v, want 40s", got)
	}
	if got := p.prevFrom(1); got != 0 {
		t.Fatalf("other track spot = %v, want 0", got)
	}
	p.prev.when = time.Now().Add(-prevSpotWindow - time.Second)
	if got := p.prevFrom(0); got != 0 {
		t.Fatalf("expired spot = %v, want 0", got)
	}
}

func TestPrevSpotRestoresAfterMistakenPrev(t *testing.T) {
	p := &Player{
		at:    1,
		queue: []netease.Track{{ID: 1, Duration: 200000}, {ID: 2, Duration: 200000}},
		order: []int{0, 1},
	}
	p.track = &p.queue[1]
	p.pending = 50 * time.Second
	// Prev leaves track 2 and remembers where it was, just like Next does.
	p.rememberPrev()
	p.at = 0
	p.track = &p.queue[0]
	if got := p.prevFrom(1); got != 50*time.Second {
		t.Fatalf("spot after mistaken Prev = %v, want 50s", got)
	}
	if got := p.prevFrom(0); got != 0 {
		t.Fatalf("other track spot = %v, want 0", got)
	}
}

func TestPrevSpotIgnoresNearEnd(t *testing.T) {
	p := &Player{
		at:    0,
		queue: []netease.Track{{ID: 1, Duration: 200000}, {ID: 2, Duration: 200000}},
		order: []int{0, 1},
	}
	p.track = &p.queue[0]
	p.pending = 180 * time.Second // 90%
	p.rememberPrev()
	if p.prev.track != 0 {
		t.Fatalf("saved %+v at 90%%", p.prev)
	}
	p.pending = 179 * time.Second
	p.rememberPrev()
	if got := p.prevFrom(0); got != 179*time.Second {
		t.Fatalf("spot below 90%% = %v", got)
	}
}
