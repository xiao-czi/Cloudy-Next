package app

import (
	"math"
	"time"
)

// lyricClock is where the music is, as the lyrics are lit: the player's
// position moves in steps of what the audio output takes at a time — 10 ms
// and, as it wakes, now and then two or three of them at once — so a sweep
// drawn straight from it stood still some frames and jumped on others, and
// on a long word read as stepping along. The clock goes on by the time
// between frames and follows what the player says, taking up a part of the
// difference each frame; it jumps to it when far off, as after a seek, a
// song changing or the output stalling. Paused, it is the player's position.
type lyricClock struct {
	at     time.Time
	shown  time.Duration
	of     lyricSongKey // the song
	before time.Duration
	paused bool // last seen paused, for the step back on resuming
}

type lyricSongKey struct {
	id   int64
	path string
}

// lyricClockJump is how far off the player's position the clock may be and
// still follow it smoothly.
const lyricClockJump = 60 * time.Millisecond

// lyricClockHold is how far behind the clock the player's position may
// fall and the clock wait for it rather than go back: further, it was sent
// back, as by a seek.
const lyricClockHold = 500 * time.Millisecond

// lyricClockCatch is how fast the clock makes up how far off it is: in that
// much time, about two thirds of it.
const lyricClockCatch = 80 * time.Millisecond

// read returns where the music is at now, shift added, as the player is at
// pos.
func (k *lyricClock) read(now time.Time, pos time.Duration, song lyricSongKey, playing bool, speed float64) time.Duration {
	if now.Equal(k.at) && song == k.of {
		return k.shown
	}
	dt := now.Sub(k.at)
	if playing && k.paused && song == k.of && !k.at.IsZero() && dt > 0 {
		// Back from a pause: the output can report a position a little
		// behind where the lyrics were left while it wakes up. Hold the
		// sweep there for those few milliseconds instead of snapping back,
		// unless the listener really seeked back while paused.
		k.paused = false
		if pos < k.shown && k.shown-pos < lyricClockHold {
			// wait for the output to catch up
		} else {
			k.shown = pos
		}
		k.at, k.of = now, song
		return k.shown
	}
	switch {
	case !playing || k.at.IsZero() || song != k.of || dt <= 0 || dt > 250*time.Millisecond:
		k.paused = !playing
		k.shown = pos
	default:
		k.paused = false
		guess := k.shown + time.Duration(float64(dt)*max(speed, 0))
		off := pos - guess
		switch {
		case off < -lyricClockJump && k.shown-pos < lyricClockHold:
			// A little behind: the output not going yet after a seek, or
			// stalled. The clock waits for it where it is rather than step
			// back and forth.
		case off > lyricClockJump || off < -lyricClockJump:
			k.shown = pos
		default:
			take := 1 - math.Exp(-float64(dt)/float64(lyricClockCatch))
			next := guess + time.Duration(float64(off)*take)
			// Only on: a step back of a few milliseconds would be seen.
			k.shown = max(next, k.shown)
		}
	}
	k.at, k.of = now, song
	return k.shown
}

// lyricNow is where the music playing is, as the lyrics are lit, at now.
func (a *app) lyricNow(now time.Time) time.Duration {
	pl := a.pl
	if pl == nil {
		return 0
	}
	pos := pl.Position()
	var key lyricSongKey
	if tr := pl.Current(); tr != nil {
		key = lyricSongKey{id: tr.ID, path: tr.LocalPath}
		pos += a.lyricShift(tr.ID)
	}
	return a.lyricClock.read(now, pos, key, pl.Playing(), pl.Speed())
}
