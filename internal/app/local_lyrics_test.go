package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
	"netease-music-mygo/internal/player"
)

func localSong(name, artist string, ms int64) netease.Track {
	return netease.Track{ID: downloadFileID(`D:\Music\` + name + ".mp3"), Name: name,
		Artists: []netease.Artist{{Name: artist}}, Duration: ms, LocalPath: `D:\Music\` + name + ".mp3"}
}

// A name and artist alike, and a length within a second: taken at once. A
// name less alike with a length near: asked about. Neither: left.
func TestLocalLyricsPick(t *testing.T) {
	sure := localLyricsMatch{Track: netease.Track{ID: 1}, Name: 0.95, Artist: 0.9, Diff: 400}
	ask := localLyricsMatch{Track: netease.Track{ID: 2}, Name: 0.5, Artist: 0.4, Diff: 2200}
	far := localLyricsMatch{Track: netease.Track{ID: 3}, Name: 0.1, Artist: 0.1, Diff: 40000}
	if m, tier := localLyricsPick([]localLyricsMatch{far, ask, sure}); tier != localLyricsTake || m.Track.ID != 1 {
		t.Fatalf("sure: %v %d", m.Track.ID, tier)
	}
	if m, tier := localLyricsPick([]localLyricsMatch{far, ask}); tier != localLyricsAsk || m.Track.ID != 2 {
		t.Fatalf("ask: %v %d", m.Track.ID, tier)
	}
	if _, tier := localLyricsPick([]localLyricsMatch{far}); tier != localLyricsNone {
		t.Fatalf("far: %d", tier)
	}
	// A length not known is never taken at once.
	unknown := localLyricsMatch{Track: netease.Track{ID: 4}, Name: 1, Artist: 1, Diff: -1}
	if _, tier := localLyricsPick([]localLyricsMatch{unknown}); tier != localLyricsNone {
		t.Fatalf("unknown length: %d", tier)
	}
}

// Titles fold past their asides and their punctuation; names are alike by
// the letters they share.
func TestLyricTitlesAlike(t *testing.T) {
	for _, c := range []struct{ a, b string }{
		{"晴天", "晴天"},
		{"Espresso (Live)", "Espresso"},
		{"ＷＯＮＤＥＲ", "wonder"},
		{"Hello, World!", "hello world"},
	} {
		if got := lyricAlike(lyricTitleFold(c.a), lyricTitleFold(c.b)); got < 0.999 {
			t.Errorf("%q and %q alike %.2f", c.a, c.b, got)
		}
	}
	if got := lyricAlike(lyricTitleFold("晴天"), lyricTitleFold("夜曲")); got > 0.2 {
		t.Errorf("different titles alike %.2f", got)
	}
	if got := lyricAlike(lyricTitleFold("The Scientist"), lyricTitleFold("Scientist")); got < 0.7 {
		t.Errorf("a title within a title alike %.2f", got)
	}
}

// A search keeps the songs, likeliest first, and the length each is from.
func TestSearchLocalLyrics(t *testing.T) {
	old := searchNeteaseSongs
	defer func() { searchNeteaseSongs = old }()
	var asked string
	searchNeteaseSongs = func(q string, n int) ([]netease.Track, error) {
		asked = q
		return []netease.Track{
			{ID: 9, Name: "晴天 (Live)", Artists: []netease.Artist{{Name: "周杰伦"}}, Duration: 271000},
			{ID: 8, Name: "晴天", Artists: []netease.Artist{{Name: "周杰伦"}}, Duration: 269500},
			{ID: 7, Name: "夜的第七章", Artists: []netease.Artist{{Name: "周杰伦"}}, Duration: 269000},
		}, nil
	}
	song := localSong("晴天", "周杰伦", 269000)
	matches, err := searchLocalLyrics(song)
	if err != nil || len(matches) != 3 {
		t.Fatalf("matches %d, %v", len(matches), err)
	}
	if asked != "晴天 周杰伦" {
		t.Errorf("asked %q", asked)
	}
	best, tier := localLyricsPick(matches)
	if tier != localLyricsTake || best.Track.ID != 8 {
		t.Fatalf("took %d, tier %d, first %d", best.Track.ID, tier, matches[0].Track.ID)
	}
	if matches[1].Track.ID != 9 || matches[1].Diff != 2000 {
		t.Errorf("live take: %+v", matches[1])
	}
}

// The lyrics taken are kept beside the settings, and the player's own lyrics
// are them; removing them remembers that they are not wanted again.
func TestBorrowedLyricsKept(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.path = filepath.Join(t.TempDir(), "settings.json")
	song := localSong("晴天", "周杰伦", 269000)
	found := netease.Track{ID: 8, Name: "晴天", Artists: []netease.Artist{{Name: "周杰伦"}}, Duration: 269500}
	if !a.storeBorrowedLyrics(song, found, netease.LyricTexts{LRC: "[00:01.00]故事的小黄花\n[00:05.00]从出生那年就飘着\n"}) {
		t.Fatal("nothing kept")
	}
	if !a.hasBorrowedLyrics(song) {
		t.Fatal("not kept")
	}
	old := player.OwnLyrics
	defer func() { player.OwnLyrics = old }()
	a.useOwnLyrics()
	if lines := player.OwnLyrics(song); len(lines) != 2 || lines[0].Text != "故事的小黄花" {
		t.Fatalf("own lyrics %+v", lines)
	}
	// Another file of the same name is not given them.
	other := localSong("晴天", "周杰伦", 300000)
	other.LocalPath = `D:\Music\晴天 (Live).mp3`
	if lines := player.OwnLyrics(other); len(lines) != 0 {
		t.Fatalf("another file took %d lines", len(lines))
	}
	a.dropBorrowedLyrics(song)
	if a.hasBorrowedLyrics(song) || !a.borrowedLyricsDeclined(song) {
		t.Fatal("removed but not remembered")
	}
	if _, err := os.Stat(filepath.Join(a.netLyricsDir(), "declined.json")); err != nil {
		t.Fatalf("nothing remembered on disk: %v", err)
	}
}

// The menu offers the songs of the listener's own a way to NetEase's
// lyrics, and once taken, the way back.
func TestNetLyricsMenu(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.path = filepath.Join(t.TempDir(), "settings.json")
	song := localSong("晴天", "周杰伦", 269000)
	acts := a.netLyricsActions(song)
	if len(acts) != 1 || acts[0].label != "使用网易云音乐歌词" {
		t.Fatalf("actions %+v", acts)
	}
	if got := a.netLyricsActions(netease.Track{ID: 8, Name: "晴天", LocalPath: `C:\m\8.mp3`}); len(got) != 0 {
		t.Fatalf("a NetEase song was offered lyrics of another: %+v", got)
	}
	a.storeBorrowedLyrics(song, netease.Track{ID: 8, Name: "晴天"}, netease.LyricTexts{LRC: "[00:01.00]一\n"})
	acts = a.netLyricsActions(song)
	if len(acts) != 1 || acts[0].label != "移除网易云歌词" {
		t.Fatalf("actions after taking %+v", acts)
	}
}

// The question names the file and the song, and says how far apart they run.
func TestLocalLyricsDialogFrames(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.path = filepath.Join(t.TempDir(), "settings.json")
	a.localLyrics.ask = localLyricsQuestion{open: true, auto: true,
		local: localSong("晴天", "周杰伦", 269000),
		found: netease.Track{ID: 8, Name: "晴天", Artists: []netease.Artist{{Name: "周杰伦"}}, Duration: 272000},
		diff:  3000}
	tt := ui.NewTester(a.view, 1200, 780)
	tt.Frame()
	for _, want := range []string{"使用网易云音乐歌词", "晴天 - 周杰伦", "比本地长 3 秒"} {
		if !tt.HasText(want) {
			t.Errorf("no %q", want)
		}
	}
	song := a.localLyrics.ask.local
	if err := tt.Click("不用"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.localLyrics.ask.open {
		t.Error("the question stayed")
	}
	if !a.borrowedLyricsDeclined(song) {
		t.Error("asked again next time")
	}
}
