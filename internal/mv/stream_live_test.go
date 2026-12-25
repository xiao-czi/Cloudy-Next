package mv

import (
	"image"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

// A video still coming over a slow connection plays as it arrives: the
// proxy hands ffmpeg what is there and waits for the rest, the sound is
// cut as it streams, and the video starts before the fetch is whole.
func TestStreamPlaysWhileDownloading(t *testing.T) {
	ff, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("no ffmpeg")
	}
	dir := t.TempDir()
	sample := filepath.Join(dir, "sample.mp4")
	gen := exec.Command(ff, "-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "testsrc=size=640x360:rate=30",
		"-f", "lavfi", "-i", "sine=frequency=440:sample_rate=44100",
		"-t", "15", "-c:v", "libx264", "-preset", "ultrafast", "-b:v", "800k", "-pix_fmt", "yuv420p", "-g", "30",
		"-c:a", "aac", "-b:a", "96k", "-movflags", "+faststart", sample)
	if out, err := gen.CombinedOutput(); err != nil {
		t.Skipf("cannot make a sample video: %v: %s", err, out)
	}
	data, err := os.ReadFile(sample)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) < 1<<20 {
		t.Fatalf("sample too small: %d", len(data))
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", itoa(len(data)))
		w.WriteHeader(http.StatusOK)
		for off := 0; off < len(data); {
			n := min(32<<10, len(data)-off)
			if _, err := w.Write(data[off : off+n]); err != nil {
				return
			}
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
			off += n
			time.Sleep(40 * time.Millisecond)
		}
	}))
	defer srv.Close()

	cache := filepath.Join(dir, "mv.mp4")
	st, err := StartStream(srv.URL, cache, nil)
	if err != nil {
		t.Fatal(err)
	}
	// Start once a little is in, before the fetch is whole.
	for {
		w, _, done, err := st.Stats()
		if err != nil {
			t.Fatal(err)
		}
		if w >= 512<<10 || done {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if _, _, done, _ := st.Stats(); done {
		t.Fatal("download finished before playback started; cannot test streaming")
	}
	p, err := OpenStream(ff, st, 15*time.Second, 320)
	if err != nil {
		t.Fatal(err)
	}
	var frames atomic.Int32
	var firstWhileFetching atomic.Bool
	p.SetOnFrame(func(img *image.RGBA) {
		if frames.Add(1) == 1 {
			if _, _, done, _ := st.Stats(); !done {
				firstWhileFetching.Store(true)
			}
		}
	})
	p.Play()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) && frames.Load() < 15 {
		time.Sleep(20 * time.Millisecond)
	}
	if frames.Load() < 15 {
		t.Fatalf("only %d frames shown", frames.Load())
	}
	if !firstWhileFetching.Load() {
		t.Fatal("the first frame came only after the whole download")
	}
	if p.Duration() <= 0 {
		t.Fatalf("duration %v", p.Duration())
	}
	// Seeking to a later part waits for the fetch to reach it, then plays on.
	p.Seek(8 * time.Second)
	before := frames.Load()
	deadline = time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) && frames.Load() < before+10 {
		time.Sleep(20 * time.Millisecond)
	}
	if frames.Load() < before+10 {
		t.Fatalf("no frames after seeking while downloading (%d)", frames.Load()-before)
	}
	if pos := p.Position(); pos < 7*time.Second {
		t.Fatalf("position after seek = %v", pos)
	}
	// Let the fetch finish, then closing keeps the whole file.
	for {
		_, _, done, err := st.Stats()
		if err != nil {
			t.Fatal(err)
		}
		if done {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !IsComplete(cache) {
		t.Fatal("whole download is not a complete cache file")
	}
	p.Close()
	if !IsComplete(cache) {
		t.Fatal("closing a player on a whole file removed it")
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}