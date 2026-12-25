package mv

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The watching player streams the video the way an online video site
// does: the mp4 is fetched into the cache in the background while ffmpeg
// reads it through a local proxy that hands out bytes as they arrive and
// waits for the rest, and the sound is cut into raw PCM as it streams, the
// WAV header in front of it made up here from the video's known duration.
// The video starts playing once a little of it is in, with the rest still
// coming, and seeking past what has been fetched waits for it.

// The sound is cut into this shape, the one WAV holds most plainly.
const (
	pcmRate       = 44100
	pcmChannels   = 2
	pcmBits       = 16
	pcmFrameBytes = pcmChannels * pcmBits / 8
)

// GrowingMarker is the file beside path that says a stream is still
// fetching into it; once the fetch is whole the marker goes and path is a
// complete video.
func GrowingMarker(path string) string { return path + ".growing" }

// IsComplete reports whether path is a whole video: there and not still
// being fetched.
func IsComplete(path string) bool {
	st, err := os.Stat(path)
	if err != nil || st.Size() <= 0 {
		return false
	}
	if _, err := os.Stat(GrowingMarker(path)); err == nil {
		return false
	}
	return true
}

// IsGrowing reports whether a stream is fetching into path right now.
func IsGrowing(path string) bool {
	_, err := os.Stat(GrowingMarker(path))
	return err == nil
}

// Stream is a video being fetched into a cache file, and the local HTTP
// server through which the player reads it: reads wait for the download
// to reach them, the way a video site's buffer does.
type Stream struct {
	mu   sync.Mutex
	cond *sync.Cond
	path string

	written int64
	total   int64
	done    bool
	err     error
	closed  bool

	wf  *os.File
	rf  *os.File
	srv *http.Server
	ln  net.Listener
	url string

	cancel   context.CancelFunc
	progress func(downloaded, total int64)
	wg       sync.WaitGroup
	handlers sync.WaitGroup
}

// StartStream starts fetching src into path, unless a complete file is
// there already, and serves it at URL(). progress, when set, is called
// from the download's goroutine as bytes arrive. Close stops the fetch and
// clears away what is not whole.
func StartStream(src, path string, progress func(downloaded, total int64)) (*Stream, error) {
	s := &Stream{path: path, progress: progress}
	s.cond = sync.NewCond(&s.mu)
	if st, err := os.Stat(path); err == nil && st.Size() > 0 && !IsGrowing(path) {
		// Whole already: read it straight from disk.
		s.written, s.total, s.done = st.Size(), st.Size(), true
		s.url = path
		if progress != nil {
			progress(st.Size(), st.Size())
		}
		return s, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	// A partial file left by a run that ended before finishing starts over.
	_ = os.Remove(GrowingMarker(path))
	_ = os.Remove(path)
	wf, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	rf, err := os.Open(path)
	if err != nil {
		wf.Close()
		_ = os.Remove(path)
		return nil, err
	}
	if err := os.WriteFile(GrowingMarker(path), []byte("1"), 0o644); err != nil {
		wf.Close()
		rf.Close()
		_ = os.Remove(path)
		return nil, err
	}
	s.wf, s.rf = wf, rf

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		wf.Close()
		rf.Close()
		_ = os.Remove(path)
		_ = os.Remove(GrowingMarker(path))
		return nil, err
	}
	s.ln = ln
	s.url = "http://" + ln.Addr().String() + "/video"
	s.srv = &http.Server{Handler: http.HandlerFunc(s.serveVideo)}

	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	s.wg.Add(1)
	go s.download(ctx, src)
	go func() { _ = s.srv.Serve(ln) }()
	return s, nil
}

// URL is where the player reads the video: the local proxy while it is
// being fetched, the file itself once it is whole.
func (s *Stream) URL() string { return s.url }

// Path is the cache file the video is fetched into.
func (s *Stream) Path() string { return s.path }

// Stats is how many bytes have arrived, of how many in all (0 if the
// server did not say), whether the fetch is over and whether it failed.
func (s *Stream) Stats() (written, total int64, done bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.written, s.total, s.done, s.err
}

// Close stops the fetch, if it is still going, and the local server. A
// whole file stays; a partial one is cleared away.
func (s *Stream) Close() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	done, err := s.done, s.err
	s.cond.Broadcast()
	s.mu.Unlock()
	if !(done && err == nil) && s.cancel == nil {
		// A whole file read from disk closes nothing.
		return
	}
	if s.cancel != nil {
		s.cancel()
	}
	s.wg.Wait()
	if s.srv != nil {
		_ = s.srv.Close()
	}
	s.handlers.Wait()
	s.mu.Lock()
	if s.rf != nil {
		s.rf.Close()
		s.rf = nil
	}
	if s.wf != nil {
		s.wf.Close()
		s.wf = nil
	}
	s.mu.Unlock()
	if !(done && err == nil) {
		_ = os.Remove(s.path)
		_ = os.Remove(GrowingMarker(s.path))
	}
}

// download fetches src into the cache file, reporting the bytes as they
// are written.
func (s *Stream) download(ctx context.Context, src string) {
	defer s.wg.Done()
	fail := func(err error) {
		s.mu.Lock()
		if s.err == nil {
			s.err = err
		}
		s.done = true
		wf := s.wf
		s.wf = nil
		rf := s.rf
		s.rf = nil
		s.cond.Broadcast()
		s.mu.Unlock()
		if wf != nil {
			wf.Close()
		}
		if rf != nil {
			rf.Close()
		}
		_ = os.Remove(s.path)
		_ = os.Remove(GrowingMarker(s.path))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, src, nil)
	if err != nil {
		fail(err)
		return
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")
	req.Header.Set("Referer", "https://music.163.com/")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		fail(err)
		return
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		fail(fmt.Errorf("mv: http %d", res.StatusCode))
		return
	}
	s.mu.Lock()
	s.total = res.ContentLength
	s.cond.Broadcast()
	s.mu.Unlock()
	buf := make([]byte, 256<<10)
	var off int64
	last := time.Time{}
	for {
		n, rerr := res.Body.Read(buf)
		if n > 0 {
			if _, werr := s.wf.Write(buf[:n]); werr != nil {
				fail(werr)
				return
			}
			off += int64(n)
			s.mu.Lock()
			s.written = off
			total := s.total
			s.cond.Broadcast()
			s.mu.Unlock()
			if s.progress != nil && time.Since(last) >= 100*time.Millisecond {
				last = time.Now()
				s.progress(off, total)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			if ctx.Err() != nil {
				fail(ctx.Err())
			} else {
				fail(rerr)
			}
			return
		}
		if ctx.Err() != nil {
			fail(ctx.Err())
			return
		}
	}
	s.mu.Lock()
	total := s.total
	if total > 0 && off != total {
		s.mu.Unlock()
		fail(fmt.Errorf("mv: download incomplete (%d of %d bytes)", off, total))
		return
	}
	wf := s.wf
	s.wf = nil
	s.done = true
	// The marker goes before done is told, so a look at the file after
	// Stats says done finds it whole.
	_ = os.Remove(GrowingMarker(s.path))
	s.cond.Broadcast()
	s.mu.Unlock()
	if wf != nil {
		wf.Close()
	}
	if s.progress != nil {
		s.progress(off, max(total, off))
	}
}

// serveVideo serves the growing file over HTTP with Range support; a
// request for bytes not yet fetched waits until the download reaches them.
func (s *Stream) serveVideo(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
		return
	}
	s.handlers.Add(1)
	s.mu.Unlock()
	defer s.handlers.Done()
	s.mu.Lock()
	for s.total <= 0 && !s.done && !s.closed && s.err == nil {
		s.cond.Wait()
	}
	total, err, closed, done := s.total, s.err, s.closed, s.done
	s.mu.Unlock()
	if err != nil || closed {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
		return
	}
	if total <= 0 {
		// No length from the server: once it is whole, read it off disk.
		s.mu.Lock()
		total = s.written
		s.mu.Unlock()
		if total <= 0 || !done {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
	}
	start, end := int64(0), total-1
	rangeH := r.Header.Get("Range")
	if rangeH != "" {
		if !strings.HasPrefix(rangeH, "bytes=") {
			http.Error(w, "bad range", http.StatusRequestedRangeNotSatisfiable)
			return
		}
		spec := strings.TrimPrefix(rangeH, "bytes=")
		if i := strings.Index(spec, ","); i >= 0 {
			spec = spec[:i]
		}
		parts := strings.SplitN(strings.TrimSpace(spec), "-", 2)
		if len(parts) != 2 {
			http.Error(w, "bad range", http.StatusRequestedRangeNotSatisfiable)
			return
		}
		a := strings.TrimSpace(parts[0])
		b := strings.TrimSpace(parts[1])
		switch {
		case a == "" && b != "":
			n, perr := strconv.ParseInt(b, 10, 64)
			if perr != nil || n <= 0 {
				http.Error(w, "bad range", http.StatusRequestedRangeNotSatisfiable)
				return
			}
			start = max(0, total-n)
			end = total - 1
		case a != "":
			st, perr := strconv.ParseInt(a, 10, 64)
			if perr != nil || st < 0 {
				http.Error(w, "bad range", http.StatusRequestedRangeNotSatisfiable)
				return
			}
			start = st
			if b != "" {
				en, perr := strconv.ParseInt(b, 10, 64)
				if perr != nil || en < st {
					http.Error(w, "bad range", http.StatusRequestedRangeNotSatisfiable)
					return
				}
				end = min(en, total-1)
			} else {
				end = total - 1
			}
		default:
			http.Error(w, "bad range", http.StatusRequestedRangeNotSatisfiable)
			return
		}
	}
	if start >= total || start > end {
		w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", total))
		http.Error(w, "range", http.StatusRequestedRangeNotSatisfiable)
		return
	}
	// Wait for the first byte asked for before answering, so a seek past
	// what is in waits here, as a player waits on its buffer.
	if !s.waitFor(start + 1) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "video/mp4")
	h.Set("Accept-Ranges", "bytes")
	h.Set("Content-Length", strconv.FormatInt(end-start+1, 10))
	status := http.StatusOK
	if rangeH != "" {
		h.Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, total))
		status = http.StatusPartialContent
	}
	w.WriteHeader(status)
	flusher, _ := w.(http.Flusher)
	buf := make([]byte, 64<<10)
	for off := start; off <= end; {
		if !s.waitFor(off + 1) {
			return
		}
		s.mu.Lock()
		avail, rf, done, err := s.written, s.rf, s.done, s.err
		s.mu.Unlock()
		if err != nil || rf == nil {
			return
		}
		if avail <= off {
			if done {
				return
			}
			continue
		}
		n := int(min(int64(len(buf)), min(end+1, avail)-off))
		if n <= 0 {
			return
		}
		m, rerr := rf.ReadAt(buf[:n], off)
		if m > 0 {
			if _, werr := w.Write(buf[:m]); werr != nil {
				return
			}
			off += int64(m)
			if flusher != nil {
				flusher.Flush()
			}
		}
		if rerr != nil && rerr != io.EOF {
			return
		}
	}
}

// waitFor waits until the download has written at least need bytes, or is
// over: false if it failed or the stream was closed.
func (s *Stream) waitFor(need int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for s.written < need && !s.done && s.err == nil && !s.closed {
		s.cond.Wait()
	}
	return s.err == nil && !s.closed
}

// pcmHeader is the 44-byte WAV header of dataSize bytes of the PCM the
// sound is cut into: stereo, 16-bit, 44100 a second.
func pcmHeader(dataSize int64) [44]byte {
	var h [44]byte
	copy(h[0:], "RIFF")
	binary.LittleEndian.PutUint32(h[4:], uint32(36+dataSize))
	copy(h[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(h[16:], 16)
	binary.LittleEndian.PutUint16(h[20:], 1)
	binary.LittleEndian.PutUint16(h[22:], pcmChannels)
	binary.LittleEndian.PutUint32(h[24:], pcmRate)
	binary.LittleEndian.PutUint32(h[28:], pcmRate*pcmFrameBytes)
	binary.LittleEndian.PutUint16(h[32:], pcmFrameBytes)
	binary.LittleEndian.PutUint16(h[34:], pcmBits)
	copy(h[36:], "data")
	binary.LittleEndian.PutUint32(h[40:], uint32(dataSize))
	return h
}

// PCM is the sound of a video being cut out of it: an io.ReadSeeker of a
// WAV made of a header this side and raw PCM ffmpeg writes as the video
// streams in. Reads wait for the PCM to reach them.
type PCM struct {
	mu   sync.Mutex
	cond *sync.Cond
	path string

	file    *os.File
	written int64
	total   int64 // -1 if unknown
	done    bool
	err     error
	closed  bool
	pos     int64
	header  [44]byte
	cancel  context.CancelFunc
	started bool
}

// StartPCM starts cutting the sound out of src (the same URL or file the
// picture is read from) into raw PCM at path, for a video dur long:
// header gives it the length a WAV needs even before the sound is all
// there. A complete PCM from an earlier time is reused.
func StartPCM(ffmpeg, src string, dur time.Duration, path string) (*PCM, error) {
	p := &PCM{path: path}
	p.cond = sync.NewCond(&p.mu)
	dataSize := int64(-1)
	if dur > 0 {
		frames := int64(dur.Seconds()*pcmRate + 0.5)
		dataSize = frames * pcmFrameBytes
	}
	okPath := path + ".ok"
	if st, err := os.Stat(path); err == nil && st.Size() > 0 {
		if _, merr := os.Stat(okPath); merr == nil {
			p.file, err = os.Open(path)
			if err == nil {
				p.total = st.Size()
				p.written = st.Size()
				p.done = true
				p.header = pcmHeader(st.Size())
				return p, nil
			}
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	_ = os.Remove(okPath)
	f, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	p.file = f
	p.total = dataSize
	if dataSize > 0 {
		p.header = pcmHeader(dataSize)
	} else {
		p.header = pcmHeader(0xffffffff)
	}
	ctx, cancel := context.WithCancel(context.Background())
	p.cancel = cancel
	cmd := exec.CommandContext(ctx, ffmpeg, "-hide_banner", "-loglevel", "error",
		"-i", src, "-vn", "-ac", "2", "-ar", strconv.Itoa(pcmRate), "-f", "s16le", "pipe:1")
	hideProc(cmd)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		f.Close()
		_ = os.Remove(path)
		return nil, err
	}
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		cancel()
		f.Close()
		_ = os.Remove(path)
		return nil, err
	}
	p.started = true
	go func() {
		buf := make([]byte, 64<<10)
		var off int64
		var rerr error
		for {
			n, err := stdout.Read(buf)
			if n > 0 {
				if _, werr := f.Write(buf[:n]); werr != nil {
					rerr = werr
					break
				}
				off += int64(n)
				p.mu.Lock()
				p.written = off
				p.cond.Broadcast()
				p.mu.Unlock()
			}
			if err != nil {
				if err != io.EOF {
					rerr = err
				}
				break
			}
		}
		if rerr != nil {
			// Stop the decoder at once: an unread pipe would keep it blocked
			// and Wait would never return.
			if cmd.Process != nil {
				_ = cmd.Process.Kill()
			}
		}
		werr := cmd.Wait()
		p.mu.Lock()
		if rerr == nil && werr != nil {
			rerr = fmt.Errorf("mv: extract audio: %v: %s", werr, strings.TrimSpace(stderr.String()))
		}
		if rerr == nil && off == 0 {
			rerr = ErrNoAudio
		}
		if rerr != nil {
			p.err = rerr
		} else {
			_ = os.WriteFile(okPath, []byte("1"), 0o644)
			if p.total > 0 && off != p.total {
				// The real sound is a little shorter or longer than the
				// length told: it still plays to its real end.
			}
		}
		p.done = true
		p.cond.Broadcast()
		p.mu.Unlock()
	}()
	return p, nil
}

// Read reads the WAV: the header first, then the PCM, waiting for the
// sound to arrive when it is not all cut yet.
func (p *PCM) Read(b []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return 0, io.EOF
	}
	got := 0
	for len(b) > 0 {
		if p.pos < int64(len(p.header)) {
			n := copy(b, p.header[p.pos:])
			p.pos += int64(n)
			got += n
			b = b[n:]
			continue
		}
		off := p.pos - int64(len(p.header))
		if p.total >= 0 && off >= p.total {
			if got > 0 {
				return got, nil
			}
			return 0, io.EOF
		}
		for p.written <= off && !p.done && p.err == nil && !p.closed {
			p.cond.Wait()
		}
		if p.closed {
			if got > 0 {
				return got, nil
			}
			return 0, io.EOF
		}
		avail := p.written - off
		if avail <= 0 {
			if p.err != nil && got == 0 {
				return 0, p.err
			}
			if got > 0 {
				return got, nil
			}
			return 0, io.EOF
		}
		n := int(min(int64(len(b)), avail))
		if p.total >= 0 {
			n = int(min(int64(n), p.total-off))
		}
		m, err := p.file.ReadAt(b[:n], off)
		if m > 0 {
			p.pos += int64(m)
			got += m
			b = b[m:]
		}
		if err != nil && err != io.EOF {
			if got > 0 {
				return got, nil
			}
			return 0, err
		}
	}
	return got, nil
}

// Seek moves the read position, over the WAV header and data alike.
func (p *PCM) Seek(offset int64, whence int) (int64, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	var pos int64
	switch whence {
	case io.SeekStart:
		pos = offset
	case io.SeekCurrent:
		pos = p.pos + offset
	case io.SeekEnd:
		if p.total < 0 {
			return 0, errors.New("mv: sound length unknown")
		}
		pos = int64(len(p.header)) + p.total + offset
	default:
		return 0, errors.New("mv: bad seek whence")
	}
	if p.total >= 0 {
		pos = min(pos, int64(len(p.header))+p.total)
	}
	if pos < 0 {
		pos = 0
	}
	p.pos = pos
	return pos, nil
}

// Close stops the sound's extraction and lets the file go. Reads waiting
// for sound yet to come return at once.
func (p *PCM) Close() error {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil
	}
	p.closed = true
	cancel := p.cancel
	f := p.file
	p.cond.Broadcast()
	p.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if f != nil {
		f.Close()
	}
	return nil
}