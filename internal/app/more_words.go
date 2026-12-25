package app

import (
	"context"
	"sync/atomic"
	"time"

	"netease-music-mygo/internal/lyrics"
	"netease-music-mygo/internal/netease"
	"netease-music-mygo/internal/player"
	"netease-music-mygo/internal/wordlyrics"
)

// moreWordsOn is settings.MoreWords where the lyrics are fetched, off the
// main thread.
var moreWordsOn atomic.Bool

// noWordsFillOn is settings.FillNoWords where the lyrics are fetched: with
// the fill off for songs NetEase times only by line, word-timed lyrics found
// elsewhere are not taken either, so that those songs light whole lines as 丝滑
// 滚动 关 does, not letter by letter (the user, 2026-12-15).
var noWordsFillOn atomic.Bool

// findMoreWords is wordlyrics.Find; tests replace it.
var findMoreWords = wordlyrics.Find

// useMediaCover tells the player how large a cover the system's media
// controls get; again, it fetches the cover of what plays at that size.
func (a *app) useMediaCover(again bool) {
	n := a.settings.MediaCover
	switch {
	case n == 0:
		n = 600
	case n < 0:
		n = 0
	}
	if int(player.CoverSize.Load()) == n {
		return
	}
	player.CoverSize.Store(int32(n))
	if again && a.pl != nil {
		a.pl.RefreshCover()
	}
}

// useMoreWords has the player look for word-timed lyrics elsewhere, for
// songs NetEase times only by line, while the setting is on.
func (a *app) useMoreWords() {
	moreWordsOn.Store(a.settings.MoreWords)
	noWordsFillOn.Store(a.settings.FillNoWords)
	player.MoreWords = func(t netease.Track) []lyrics.Line {
		if !moreWordsOn.Load() || !noWordsFillOn.Load() {
			return nil
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var artists []string
		for _, ar := range t.Artists {
			artists = append(artists, ar.Name)
		}
		lines, _ := findMoreWords(ctx, wordlyrics.Song{ID: t.ID, Name: t.Name, Artists: artists, Length: t.Length()})
		return lines
	}
}
