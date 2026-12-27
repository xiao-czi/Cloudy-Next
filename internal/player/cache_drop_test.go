package player

import (
	"os"
	"path/filepath"
	"testing"

	"netease-music-mygo/internal/netease"
)

func TestDropSongRemovesCachedCopiesAndSkipsKeeping(t *testing.T) {
	dir := t.TempDir()
	c := NewCache(dir, 1<<30)
	for _, name := range []string{"7-exhigh.mp3", "7-exhigh.json", "7-lossless.flac", "7-lossless.json", "17-exhigh.mp3", "17-exhigh.json"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	c.DropSong(7)
	for _, name := range []string{"7-exhigh.mp3", "7-exhigh.json", "7-lossless.flac", "7-lossless.json"} {
		if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Errorf("cached file %s still exists", name)
		}
	}
	for _, name := range []string{"17-exhigh.mp3", "17-exhigh.json"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("another song's cache %s was removed: %v", name, err)
		}
	}

	st := &netease.Stream{Level: "exhigh", Type: "mp3"}
	f := c.part(st)
	f.Write(make([]byte, 10))
	f.Close()
	if path, kept := c.keep(7, st, f.Name(), 10); kept || path != f.Name() {
		t.Fatalf("dropped song was cached again: path=%q kept=%v", path, kept)
	}
	os.Remove(f.Name())

	c.ResumeSong(7)
	f = c.part(st)
	f.Write(make([]byte, 10))
	f.Close()
	if path, kept := c.keep(7, st, f.Name(), 10); !kept {
		t.Fatalf("song was not cached after its download was deleted: path=%q", path)
	} else {
		c.remove(path)
	}
}
