package app

import (
	"context"
	"testing"

	"netease-music-mygo/internal/lyrics"
	"netease-music-mygo/internal/netease"
	"netease-music-mygo/internal/player"
	"netease-music-mygo/internal/wordlyrics"
)

// 无逐字歌词时仍填充 is forced off, but 其他来源逐字歌词 still looks for
// word-timed lyrics while its own switch is on.
func TestMoreWordsIndependentOfNoWordsFill(t *testing.T) {
	old := findMoreWords
	defer func() { findMoreWords = old; player.MoreWords = nil }()
	asked := 0
	findMoreWords = func(context.Context, wordlyrics.Song) ([]lyrics.Line, string) {
		asked++
		return []lyrics.Line{{At: 0, End: 1, Text: "a", Timed: true}}, "AMLL"
	}
	a := newTestApp()
	a.settings = defaultSettings()

	a.settings.MoreWords = false
	a.useMoreWords()
	if got := player.MoreWords(netease.Track{ID: 7, Name: "灰色と青"}); got != nil {
		t.Fatalf("found %d lines of words with the switch off", len(got))
	}
	if asked != 0 {
		t.Fatalf("asked elsewhere %d times with the switch off", asked)
	}

	a.settings.MoreWords = true
	a.useMoreWords()
	if got := player.MoreWords(netease.Track{ID: 7, Name: "灰色と青"}); len(got) != 1 {
		t.Fatalf("found %d lines of words with the switch on", len(got))
	}
}
