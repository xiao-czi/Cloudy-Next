package app

import (
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// The artist page with what their page says of them: their badge, their
// roles, their followers and their age. NM_FIX_FRAMES names where the frame
// goes.
func TestArtistFactsShot(t *testing.T) {
	dir := os.Getenv("NM_FIX_FRAMES")
	if dir == "" {
		t.Skip("set NM_FIX_FRAMES")
	}
	_ = dir
	birth := time.Date(1994, 10, 1, 0, 0, 0, 0, time.Local).UnixMilli()
	artistFactsOf = func(int64, int64) netease.ArtistFacts {
		return netease.ArtistFacts{
			Identity: "唱作音乐人",
			Roles:    []string{"作词", "作曲"},
			Tags:     []string{"入驻艺人"},
			Fans:     11336349,
			Birthday: birth,
		}
	}
	defer func() { artistFactsOf = netease.ArtistFactsOf }()
	a := newTestApp()
	a.settings = defaultSettings()
	a.pal.accent = ui.Hex("#e8423f")
	a.artists[12138269] = &artistData{profile: &netease.ArtistProfile{
		Artist:    netease.Artist{ID: 12138269, Name: "毛不易"},
		BriefDesc: "毛不易，原名王维家，1994年10月1日出生于黑龙江省齐齐哈尔市泰来县，中国内地流行乐男歌手。",
		MusicSize: 457,
		AlbumSize: 99,
		Songs: []netease.Track{
			{ID: 1, Name: "消愁", Artists: []netease.Artist{{ID: 12138269, Name: "毛不易"}}, Album: netease.Album{Name: "平凡的一天"}, Duration: 273000},
			{ID: 2, Name: "像我这样的人", Artists: []netease.Artist{{ID: 12138269, Name: "毛不易"}}, Album: netease.Album{Name: "平凡的一天"}, Duration: 205000},
		},
	}}
	a.artists[12138269].facts = &netease.ArtistFacts{
		Identity: "唱作音乐人",
		Roles:    []string{"作词", "作曲"},
		Tags:     []string{"入驻艺人"},
		Fans:     11336349,
		Birthday: birth,
	}
	a.route = route{page: pageArtist, id: 12138269}
	tt := ui.NewTester(a.view, 1440, 900)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	saveFixFrame(t, tt, "artist-facts.png")
}
