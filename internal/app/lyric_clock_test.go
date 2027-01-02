package app

import (
	"testing"
	"time"
)

// Seeked to the start of a line, the player's position stands still a while
// before the output goes: the clock waits for it rather than running ahead
// and snapping back each time it was 60 ms off, which stepped the singing
// back and forth. Sent back further, as by a seek, it follows.
func TestLyricClockNeverStepsBackAfterASeek(t *testing.T) {
	var k lyricClock
	song := lyricSongKey{id: 1}
	now := time.Unix(1000, 0)
	frame := 16 * time.Millisecond
	at := 30 * time.Second
	last := k.read(now, at, song, true, 1)
	// 300 ms of the output not going yet, then going.
	for i := 1; i < 60; i++ {
		now = now.Add(frame)
		pos := at
		if gone := time.Duration(i)*frame - 300*time.Millisecond; gone > 0 {
			pos += gone
		}
		got := k.read(now, pos, song, true, 1)
		if got < last {
			t.Fatalf("frame %d: the lyrics went back from %v to %v", i, last, got)
		}
		if got-pos > 2*lyricClockJump {
			t.Fatalf("frame %d: %v ahead of the music at %v", i, got, pos)
		}
		last = got
	}
	// A seek back two seconds is followed at once.
	now = now.Add(frame)
	if got := k.read(now, last-2*time.Second, song, true, 1); got != last-2*time.Second {
		t.Fatalf("after a seek back: %v, want %v", got, last-2*time.Second)
	}
}

// Between two steps of the player's position, sixteen milliseconds apart,
// the clock still moves on every frame rather than holding still and then
// jumping: that stepping is what a long word's sweep showed.
func TestLyricClockMovesBetweenPlayerSteps(t *testing.T) {
	var k lyricClock
	song := lyricSongKey{id: 2}
	now := time.Unix(2000, 0)
	pos := 10 * time.Second
	last := k.read(now, pos, song, true, 1)
	frame := 16 * time.Millisecond
	moved := 0
	for i := 1; i <= 4; i++ {
		now = now.Add(frame)
		if i%2 == 0 {
			pos += 32 * time.Millisecond // the player's own step, every other frame
		}
		got := k.read(now, pos, song, true, 1)
		if got > last {
			moved++
		}
		if got < last {
			t.Fatalf("frame %d went back from %v to %v", i, last, got)
		}
		last = got
	}
	if moved < 4 {
		t.Fatalf("the clock moved on %d of 4 frames between the player's steps, want all 4", moved)
	}
}

// Paused, the clock is exactly the player's position, with no running on.
func TestLyricClockPausedIsThePlayersPosition(t *testing.T) {
	var k lyricClock
	song := lyricSongKey{id: 3}
	now := time.Unix(3000, 0)
	if got := k.read(now, 5*time.Second, song, false, 1); got != 5*time.Second {
		t.Fatalf("paused: %v, want 5s", got)
	}
	now = now.Add(100 * time.Millisecond)
	if got := k.read(now, 5*time.Second, song, false, 1); got != 5*time.Second {
		t.Fatalf("paused later: %v, want 5s", got)
	}
}

// Resuming after a pause must not drag the sweep back a few milliseconds
// while the audio output wakes up and catches up; a real seek back while
// paused still follows.
func TestLyricClockResumeDoesNotStepBack(t *testing.T) {
	var k lyricClock
	song := lyricSongKey{id: 4}
	now := time.Unix(4000, 0)
	const at = 5 * time.Second
	if got := k.read(now, at, song, true, 1); got != at {
		t.Fatalf("playing: %v, want %v", got, at)
	}
	now = now.Add(16 * time.Millisecond)
	if got := k.read(now, at, song, false, 1); got != at {
		t.Fatalf("paused: %v, want %v", got, at)
	}
	now = now.Add(2 * time.Second)
	// The output reports itself just behind the point it paused at.
	got := k.read(now, at-40*time.Millisecond, song, true, 1)
	if got != at {
		t.Fatalf("resumed: %v, want the sweep to stay at %v", got, at)
	}
	now = now.Add(16 * time.Millisecond)
	got = k.read(now, at-24*time.Millisecond, song, true, 1)
	if got < at {
		t.Fatalf("next frame went back to %v from %v", got, at)
	}
	// Seeked back while paused, resuming follows at once.
	now = now.Add(16 * time.Millisecond)
	if got := k.read(now, at, song, false, 1); got != at {
		t.Fatalf("paused again: %v, want %v", got, at)
	}
	now = now.Add(time.Second)
	if got := k.read(now, 2*time.Second, song, true, 1); got != 2*time.Second {
		t.Fatalf("after a paused seek: %v, want 2s", got)
	}
}
