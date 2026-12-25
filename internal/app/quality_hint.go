package app

import "strings"

// levelRank orders the levels a song is served at, from the lowest: -1 for
// one the list does not name.
func levelRank(level string) int {
	for i, q := range qualityLevels {
		if q.level == level {
			return i
		}
	}
	return -1
}

// levelName names a level as the menus do, without its size.
func levelName(level string) string {
	for _, q := range qualityLevels {
		if q.level == level {
			if i := strings.IndexAny(q.label, "（("); i > 0 {
				return q.label[:i]
			}
			return q.label
		}
	}
	return level
}

// noteCachedQuality tells the listener, once a song, that it plays at a
// better level than the one chosen: the cache keeps the level a song was
// saved at, and the better file plays rather than the one asked (the user,
// 2026-12-06).
func (a *app) noteCachedQuality() {
	tr, st := a.pl.Current(), a.pl.Stream()
	if tr == nil || st == nil || !a.pl.Playing() || a.cacheHint == tr.ID {
		return
	}
	chosen, playing := levelRank(a.settings.Quality), levelRank(st.Level)
	if chosen < 0 || playing <= chosen {
		return
	}
	a.cacheHint = tr.ID
	a.toast = "缓存里是" + levelName(st.Level) + "，比所选音质更好，已直接用它播放"
}
