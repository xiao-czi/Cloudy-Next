package app

import (
	"os"
	"path/filepath"
	"testing"

	"netease-music-mygo/internal/netease"
)

func TestMVOutUniqueName(t *testing.T) {
	dir := t.TempDir()
	first := uniqueMVOut(dir, "A - B (MV)", ".mp4")
	if filepath.Base(first) != "A - B (MV).mp4" {
		t.Fatalf("first = %q", first)
	}
	if err := os.WriteFile(first, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	second := uniqueMVOut(dir, "A - B (MV)", ".mp4")
	if filepath.Base(second) != "A - B (MV) (2).mp4" {
		t.Fatalf("second = %q", second)
	}
	if second == first {
		t.Fatal("second download would overwrite the first")
	}
}

func TestSongMenuOffersMVOnlyWithVideo(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	has := func(groups [][]menuAction, label string) bool {
		for _, g := range groups {
			for _, act := range g {
				if act.label == label {
					return true
				}
			}
		}
		return false
	}
	with := netease.Track{ID: 9, Name: "Stuck with U", Artists: []netease.Artist{{Name: "Ariana Grande"}}, MV: 10934105}
	if got := a.songActions(&with, 0); !has(got, "看 MV") || !has(got, "下载 MV…") {
		t.Fatalf("song with an MV lacks the MV actions")
	}
	without := netease.Track{ID: 10, Name: "No Video", Artists: []netease.Artist{{Name: "Someone"}}}
	if got := a.songActions(&without, 0); has(got, "看 MV") || has(got, "下载 MV…") {
		t.Fatalf("song without an MV offers MV actions")
	}
}
