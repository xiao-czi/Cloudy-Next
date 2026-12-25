package app

import (
	"testing"
	"time"

	"netease-music-mygo/internal/netease"
)

// A song cached at a level better than the one chosen says so, once a song,
// and a song at the chosen level or below says nothing.
func TestCachedQualityHint(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.Quality = "exhigh"
	a.pl.Cue([]netease.Track{{ID: 7, Name: "一", Duration: 200000}})
	a.pl.Hold(3 * time.Second)
	for _, c := range []struct {
		level string
		want  bool
	}{{"standard", false}, {"exhigh", false}, {"lossless", true}} {
		a.toast, a.cacheHint = "", 0
		a.pl.SetStream(&netease.Stream{Level: c.level})
		a.noteCachedQuality()
		if got := a.toast != ""; got != c.want {
			t.Errorf("cached %s: told %v, want %v", c.level, a.toast, c.want)
		}
		if c.want && a.cacheHint != 7 {
			t.Errorf("cached %s: kept %d as told", c.level, a.cacheHint)
		}
	}
	// The same song again keeps quiet.
	a.toast = ""
	a.pl.SetStream(&netease.Stream{Level: "lossless"})
	a.noteCachedQuality()
	if a.toast != "" {
		t.Errorf("told again of the same song: %q", a.toast)
	}
	// A song not playing says nothing.
	a.cacheHint, a.toast = 0, ""
	a.pl.Cue([]netease.Track{{ID: 8, Name: "二", Duration: 200000}})
	a.pl.SetStream(&netease.Stream{Level: "hires"})
	a.pl.SetPlaying(false)
	a.noteCachedQuality()
	if a.toast != "" {
		t.Errorf("told of a song not playing: %q", a.toast)
	}
}

// The levels are ordered as the menus list them, and named without their sizes.
func TestLevelNames(t *testing.T) {
	if levelRank("standard") >= levelRank("exhigh") || levelRank("lossless") >= levelRank("hires") {
		t.Error("levels out of order")
	}
	if levelRank("nonsense") != -1 {
		t.Error("a level not listed ranked")
	}
	for level, want := range map[string]string{
		"standard": "标准", "lossless": "无损", "hires": "Hi-Res", "jymaster": "超清母带",
	} {
		if got := levelName(level); got != want {
			t.Errorf("%s: %q, want %q", level, got, want)
		}
	}
}
