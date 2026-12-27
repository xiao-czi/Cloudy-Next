package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"netease-music-mygo/internal/download"
	"netease-music-mygo/internal/netease"
	"netease-music-mygo/internal/player"
)

func TestDownloadFinishesDropsSongCacheAndPlaysDownloadedFile(t *testing.T) {
	a := testDownloadApp(t)
	cacheDir := t.TempDir()
	a.pl.Cache = player.NewCache(cacheDir, 1<<30)
	for _, name := range []string{"7-exhigh.mp3", "7-exhigh.json"} {
		if err := os.WriteFile(filepath.Join(cacheDir, name), []byte("cached"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	other := filepath.Join(cacheDir, "8-exhigh.mp3")
	if err := os.WriteFile(other, []byte("other"), 0o600); err != nil {
		t.Fatal(err)
	}
	dir := a.downloadFolder()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "七.mp3")
	if err := os.WriteFile(path, []byte("downloaded"), 0o600); err != nil {
		t.Fatal(err)
	}
	tr := netease.Track{ID: 7, Name: "七", Artists: []netease.Artist{{Name: "歌手"}}, Duration: 200000}
	a.finishDownload(download.Item{Track: tr, Path: path}, nil)

	deadline := time.Now().Add(2 * time.Second)
	for {
		_, err := os.Stat(filepath.Join(cacheDir, "7-exhigh.mp3"))
		if os.IsNotExist(err) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("cache of the downloaded song was not dropped")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if _, err := os.Stat(filepath.Join(cacheDir, "7-exhigh.json")); !os.IsNotExist(err) {
		t.Fatal("cache metadata of the downloaded song was not dropped")
	}
	if _, err := os.Stat(other); err != nil {
		t.Fatalf("another song's cache was removed: %v", err)
	}
	if got := a.localFileFor(tr); got != path {
		t.Fatalf("downloaded song plays from %q, want %q", got, path)
	}
}
