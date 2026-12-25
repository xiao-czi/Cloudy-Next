package app

import (
	"os"
	"path/filepath"
	"testing"

	"netease-music-mygo/internal/netease"
)

// The quality menu of a song lists what NetEase serves that song at, and
// nothing else, each level with the size of its file (the user, 2026-12-05).
func TestQualityMenuListsWhatTheSongHas(t *testing.T) {
	a := newTestApp()
	a.profile = nil
	tr := &netease.Track{ID: 7}

	// Before NetEase answers: every level, none sized.
	all := a.qualityAction(tr).sub[0]
	if len(all) != len(qualityLevels) {
		t.Fatalf("unanswered: %d rows, want %d", len(all), len(qualityLevels))
	}
	for _, act := range all {
		if act.note != "" {
			t.Errorf("unanswered: %s says %q", act.label, act.note)
		}
	}

	// Answered: the three the song has, each with its size.
	a.qualities = map[int64]map[string]int64{7: {"standard": 5 << 20, "higher": 8 << 20, "exhigh": 12 << 20}}
	rows := a.qualityAction(tr).sub[0]
	want := []struct{ label, note string }{
		{"标准（128k）", "5.0 MB"},
		{"较高（192k）", "8.0 MB"},
		{"极高（320k）", "12.0 MB"},
	}
	if len(rows) != len(want) {
		t.Fatalf("%d rows, want %d: %+v", len(rows), len(want), rows)
	}
	for i, w := range want {
		if rows[i].label != w.label || rows[i].note != w.note {
			t.Errorf("row %d: %q %q, want %q %q", i, rows[i].label, rows[i].note, w.label, w.note)
		}
	}
	for _, act := range rows {
		if act.label == "沉浸环绕声" {
			t.Error("沉浸环绕声 is still offered")
		}
	}
}

// A lossless file of 24 bits is not Hi-Res where the song is served at no
// such level: the menu lists five, none of them Hi-Res, and the badge named
// one the song did not have (the user, 2026-12-06).
func TestHiResBadgeOnlyWhereServed(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]netease.Track{{ID: 7, Name: "My Heart Will Go On", Duration: 200000}})
	// Unanswered: the file's own answer stands.
	if !a.servedHiRes() {
		t.Error("unanswered: not Hi-Res")
	}
	a.qualitiesAsked = map[int64]bool{7: true}
	a.qualities = map[int64]map[string]int64{7: {"lossless": 51 << 20, "jyeffect": 96 << 20}}
	if a.servedHiRes() {
		t.Error("served to 无损 and 高清臻音: Hi-Res")
	}
	a.qualities[7]["hires"] = 60 << 20
	if !a.servedHiRes() {
		t.Error("served at Hi-Res: not Hi-Res")
	}
}

// The level chosen stays checked even where the song has levels it has not:
// set to Hi-Res, a song served to 320k checks none of them, and says
// nothing of what plays in the row of its menu.
func TestQualityMenuKeepsTheChosen(t *testing.T) {
	a := newTestApp()
	a.settings.Quality = "exhigh"
	a.qualities = map[int64]map[string]int64{9: {"standard": 5 << 20, "exhigh": 12 << 20}}
	act := a.qualityAction(&netease.Track{ID: 9})
	if act.note != "极高" {
		t.Errorf("the menu says %q", act.note)
	}
	checked := 0
	for _, row := range act.sub[0] {
		if row.checked {
			checked++
			if row.label != "极高（320k）" {
				t.Errorf("checked %q", row.label)
			}
		}
	}
	if checked != 1 {
		t.Errorf("%d checked", checked)
	}
}

// The row names the level chosen only where the song is served at it: set to
// Hi-Res on a song that stops at 无损, it used to read Hi-Res while the badge
// under the bar said 无损 and no Hi-Res was offered to pick (the user,
// 2026-12-18).
func TestQualityMenuNamesChosenOnlyWhereServed(t *testing.T) {
	a := newTestApp()
	a.settings.Quality = "hires"
	a.qualities = map[int64]map[string]int64{9: {"exhigh": 12 << 20, "lossless": 42 << 20}}
	act := a.qualityAction(&netease.Track{ID: 9})
	if act.note != "" {
		t.Errorf("a song served to 无损 says %q", act.note)
	}
	for _, row := range act.sub[0] {
		if row.checked {
			t.Error("no row is offered at Hi-Res, yet one is checked")
		}
	}
	a.qualities[9]["hires"] = 60 << 20
	if act := a.qualityAction(&netease.Track{ID: 9}); act.note != "Hi-Res" {
		t.Errorf("a song served at Hi-Res says %q", act.note)
	}
}

// A cloud song is served as uploaded, so its menu lists the levels anyway,
// once NetEase has answered, with nothing locked (#253).
func TestQualityMenuCloudSong(t *testing.T) {
	a := newTestApp()
	a.profile = nil
	tr := &netease.Track{ID: 3, Privilege: &netease.Privilege{ID: 3, Cs: true}}
	a.qualities = map[int64]map[string]int64{3: {"exhigh": 12 << 20}}
	rows := a.qualityAction(tr).sub[0]
	if len(rows) != 1 || rows[0].locked != "" || rows[0].tag != "" || rows[0].note != "12.0 MB" {
		t.Fatalf("%+v", rows)
	}
}

// 沉浸环绕声 is gone, and a settings file that still chose it plays the
// lossless it was beside.
func TestQualitySkyGone(t *testing.T) {
	for _, q := range qualityLevels {
		if q.level == "sky" {
			t.Fatal("sky is still a level")
		}
	}
	for _, l := range netease.Levels {
		if l == "sky" {
			t.Fatal("sky is still a stream level")
		}
	}
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"quality":"sky","downloadQuality":"sky"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	s := loadSettingsFrom(path)
	if s.Quality != "lossless" || s.DownloadQuality != "lossless" {
		t.Errorf("quality %q download %q", s.Quality, s.DownloadQuality)
	}
}
