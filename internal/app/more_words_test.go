package app

import (
	"context"
	"testing"

	"netease-music-mygo/internal/lyrics"
	"netease-music-mygo/internal/netease"
	"netease-music-mygo/internal/player"
	"netease-music-mygo/internal/wordlyrics"
)

// With the fill off for songs NetEase times only by line, word-timed lyrics
// found elsewhere are not taken either: those songs light whole lines, not
// letter by letter (the user, 2026-12-15).
func TestMoreWordsFollowTheNoWordsFill(t *testing.T) {
	old := findMoreWords
	defer func() { findMoreWords = old; player.MoreWords = nil }()
	asked := 0
	findMoreWords = func(context.Context, wordlyrics.Song) ([]lyrics.Line, string) {
		asked++
		return []lyrics.Line{{At: 0, End: 1, Text: "a", Timed: true}}, "AMLL"
	}
	a := newTestApp()
	a.settings = defaultSettings()

	a.settings.FillNoWords = false
	a.useMoreWords()
	if got := player.MoreWords(netease.Track{ID: 7, Name: "灰色と青"}); got != nil {
		t.Fatalf("found %d lines of words with the fill off", len(got))
	}
	if asked != 0 {
		t.Fatalf("asked elsewhere %d times with the fill off", asked)
	}

	a.settings.FillNoWords = true
	a.useMoreWords()
	if got := player.MoreWords(netease.Track{ID: 7, Name: "灰色と青"}); len(got) != 1 {
		t.Fatalf("found %d lines of words with the fill on", len(got))
	}
}