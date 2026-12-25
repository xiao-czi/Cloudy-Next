package player

import (
	"math"
	"sync/atomic"
	"time"
)

// beatTracking keeps the lightweight beat follower running outside the
// analysis pane, so smart mix can use it without measuring the full spectrum
// display.
var beatTracking atomic.Bool

// SetBeatTracking turns the background tempo/beat follower on or off.
func SetBeatTracking(on bool) { beatTracking.Store(on) }

// BeatTracking reports whether the background beat follower is on.
func BeatTracking() bool { return beatTracking.Load() }

// smartOverlap snaps the requested crossfade to whole bars of the beats heard
// in the current and (when ready) next track. It is the cheap, built-in
// counterpart of the downloadable full automix model: no extra model file, no
// hundreds of megabytes of memory.
func (p *Player) smartOverlap(d time.Duration) time.Duration {
	if d <= 0 || p.stream == nil {
		return d
	}
	_, cur := p.stream.source()
	if cur == nil {
		return d
	}
	bpm, conf, ok := cur.tempo()
	if !ok || conf < 0.15 || bpm < 40 || bpm > 220 {
		return d
	}
	if p.pre != nil && p.pre.ready() && p.pre.s != nil {
		if _, next := p.pre.s.source(); next != nil {
			if nb, nc, nok := next.tempo(); nok && nc >= 0.15 && nb >= 40 && nb <= 220 {
				// Fold half/double time tempos into the current track's octave
				// before deciding whether they agree.
				for nb < bpm*0.7 {
					nb *= 2
				}
				for nb > bpm*1.4 {
					nb /= 2
				}
				if math.Abs(nb-bpm)/bpm <= 0.08 {
					bpm = (bpm + nb) / 2
				}
			}
		}
	}
	beat := time.Duration(60 / bpm * float64(time.Second))
	if beat < 200*time.Millisecond || beat > 2*time.Second {
		return d
	}
	bar := 4 * beat
	bars := int(math.Round(float64(d) / float64(bar)))
	if bars < 1 {
		bars = 1
	}
	if bars > 8 {
		bars = 8
	}
	out := time.Duration(bars) * bar
	if out > 16*time.Second {
		out = 16 * time.Second
	}
	// Never squeeze the fade to the point the song just cuts.
	if out < beat*2 && d >= beat*2 {
		out = 2 * beat
	}
	return out
}