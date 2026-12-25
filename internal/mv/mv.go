// Package mv plays a music video in the app: ffmpeg decodes the mp4's
// picture to raw frames through a pipe, the sound out of a WAV ffmpeg cut
// from it plays through mygo's audio, and the audio's own clock paces the
// frames, so the picture follows the sound and a pause, a seek or a replay
// move both together.
package mv

import (
	"context"
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/audio"
)

// FPS is the rate the picture is decoded at: 30 frames a second is smooth
// enough for a music video and keeps the pipe's traffic modest.
const FPS = 30

// ErrNoAudio is a video whose sound ffmpeg could not cut out.
var ErrNoAudio = errors.New("mv: no audio track")

var sizeRe = regexp.MustCompile(`(\d{2,5})x(\d{2,5})`)

// ProbeSize reads the video's own pixel size out of ffmpeg's report of it;
// 0, 0 if it cannot tell.
func ProbeSize(ffmpeg, video string) (w, h int) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, ffmpeg, "-hide_banner", "-i", video)
	hideProc(cmd)
	out, _ := cmd.CombinedOutput()
	for _, line := range strings.Split(string(out), "\n") {
		if !strings.Contains(line, "Video:") {
			continue
		}
		if m := sizeRe.FindStringSubmatch(line); m != nil {
			pw, _ := strconv.Atoi(m[1])
			ph, _ := strconv.Atoi(m[2])
			if pw > 0 && ph > 0 {
				return pw, ph
			}
		}
	}
	return 0, 0
}

// ExtractAudio cuts the video's sound into a WAV file at wavOut, for the
// audio player to play and to clock the frames by.
func ExtractAudio(ctx context.Context, ffmpeg, video, wavOut string) error {
	cmd := exec.CommandContext(ctx, ffmpeg, "-hide_banner", "-loglevel", "error", "-y",
		"-i", video, "-vn", "-ac", "2", "-ar", "44100", "-c:a", "pcm_s16le", wavOut)
	hideProc(cmd)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("mv: extract audio: %s", msg)
	}
	if st, err := os.Stat(wavOut); err != nil || st.Size() <= 44 {
		return ErrNoAudio
	}
	return nil
}

// Player plays one video at up to width pixels wide, its height following
// the video's own shape (rounded to even). Create it with Open; call Play
// to start. Its methods may be called from any goroutine.
type Player struct {
	ffmpeg string
	video  string
	fps    float64
	w, h   int

	// knownDur is the video's length as the server knows it, for a
	// streamed sound whose own length is not known yet.
	knownDur time.Duration
	pcm      *PCM
	stream   *Stream

	auc *audio.Player

	mu      sync.Mutex
	gen     int
	base    time.Duration
	paused  bool
	ended   bool
	closed  bool
	cancel  context.CancelFunc
	onFrame func(*image.RGBA)
	onState func()
}

// Open prepares the player of video at wav (the WAV ExtractAudio cut) at
// most width pixels wide. It starts paused.
func Open(ffmpeg, video, wav string, width int) (*Player, error) {
	if width <= 0 {
		width = 960
	}
	vw, vh := ProbeSize(ffmpeg, video)
	h := 0
	switch {
	case vw > 0 && vh > 0:
		h = int(float64(width)*float64(vh)/float64(vw) + 0.5)
	default:
		h = width * 9 / 16
	}
	h = max(2, h&^1)
	f, err := os.Open(wav)
	if err != nil {
		return nil, err
	}
	auc, err := audio.OpenStream(f)
	if err != nil {
		f.Close()
		return nil, err
	}
	p := &Player{ffmpeg: ffmpeg, video: video, fps: FPS, w: width, h: h, auc: auc, paused: true}
	p.auc.OnEnd(func() {
		p.mu.Lock()
		if p.closed {
			p.mu.Unlock()
			return
		}
		p.ended = true
		p.paused = true
		p.mu.Unlock()
		p.notify()
	})
	return p, nil
}

// OpenStream prepares the player of a video streamed through st (started
// with StartStream): its picture is decoded from st's address, its sound
// cut into PCM as the video comes in, the sound's WAV header made from the
// video's known length dur. It starts paused and owns st: Close closes it.
func OpenStream(ffmpeg string, st *Stream, dur time.Duration, width int) (*Player, error) {
	if width <= 0 {
		width = 960
	}
	src := st.URL()
	vw, vh := ProbeSize(ffmpeg, src)
	h := 0
	switch {
	case vw > 0 && vh > 0:
		h = int(float64(width)*float64(vh)/float64(vw) + 0.5)
	default:
		h = width * 9 / 16
	}
	h = max(2, h&^1)
	pcmPath := strings.TrimSuffix(st.Path(), ".mp4") + ".pcm"
	pcm, err := StartPCM(ffmpeg, src, dur, pcmPath)
	if err != nil {
		return nil, err
	}
	auc, err := audio.OpenStream(pcm)
	if err != nil {
		pcm.Close()
		return nil, err
	}
	p := &Player{ffmpeg: ffmpeg, video: src, fps: FPS, w: width, h: h, auc: auc, paused: true, knownDur: dur, pcm: pcm, stream: st}
	p.auc.OnEnd(func() {
		p.mu.Lock()
		if p.closed {
			p.mu.Unlock()
			return
		}
		p.ended = true
		p.paused = true
		p.mu.Unlock()
		p.notify()
	})
	return p, nil
}

// FrameSize is the size of the frames the player decodes.
func (p *Player) FrameSize() (w, h int) { return p.w, p.h }

// SetOnFrame sets what is called with each frame as it is due, on a
// goroutine of the player's own. It blocks the player until it returns: the
// app hands the frame to its window inside it. The frame belongs to the
// callback; the player makes a new one for the next.
func (p *Player) SetOnFrame(fn func(*image.RGBA)) {
	p.mu.Lock()
	p.onFrame = fn
	p.mu.Unlock()
}

// SetOnState sets what is called when playing pauses, resumes or reaches
// the end, on a goroutine of the player's own.
func (p *Player) SetOnState(fn func()) {
	p.mu.Lock()
	p.onState = fn
	p.mu.Unlock()
}

func (p *Player) notify() {
	p.mu.Lock()
	fn := p.onState
	p.mu.Unlock()
	if fn != nil {
		fn()
	}
}

// Play plays from where the player is, or from the start if it ended.
func (p *Player) Play() {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	wasEnded := p.ended
	p.ended = false
	p.paused = false
	if wasEnded {
		p.auc.Seek(0)
		p.restartLocked(0)
	} else if p.cancel == nil {
		p.restartLocked(p.auc.Position())
	}
	p.mu.Unlock()
	p.auc.Play()
	p.notify()
}

// SetSpeed plays the sound at s times its own pace (2 for twice as fast);
// the picture follows it, as the sound's clock paces the frames.
func (p *Player) SetSpeed(s float64) {
	if s <= 0 {
		s = 1
	}
	p.mu.Lock()
	closed := p.closed
	auc := p.auc
	p.mu.Unlock()
	if closed || auc == nil {
		return
	}
	auc.SetSpeed(s)
}

// Pause pauses the player where it is.
func (p *Player) Pause() {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	p.paused = true
	p.mu.Unlock()
	p.auc.Pause()
	p.notify()
}

// Playing reports whether the player is playing.
func (p *Player) Playing() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return !p.closed && !p.paused && !p.ended
}

// Ended reports whether the video played to its end.
func (p *Player) Ended() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.ended
}

// Position is where the sound is, and so the picture: of how much is heard.
func (p *Player) Position() time.Duration {
	p.mu.Lock()
	closed := p.closed
	p.mu.Unlock()
	if closed {
		return 0
	}
	return p.auc.Position()
}

// Duration is how long the video's sound is.
func (p *Player) Duration() time.Duration {
	p.mu.Lock()
	closed := p.closed
	p.mu.Unlock()
	if closed {
		return 0
	}
	if d := p.auc.Duration(); d > 0 {
		return d
	}
	return p.knownDur
}

// Seek moves the video to d from its start, its picture and sound alike,
// keeping whether it was playing.
func (p *Player) Seek(d time.Duration) {
	dur := p.Duration()
	if d < 0 {
		d = 0
	}
	if dur > 0 && d > dur {
		d = dur
	}
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	p.ended = false
	p.restartLocked(d)
	p.mu.Unlock()
	p.auc.Seek(d)
	p.notify()
}

// Close stops the player and lets its sound go. It may be called more than
// once.
func (p *Player) Close() {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	p.closed = true
	p.ended = true
	p.gen++
	if p.cancel != nil {
		p.cancel()
		p.cancel = nil
	}
	auc := p.auc
	pcm := p.pcm
	st := p.stream
	p.mu.Unlock()
	// The sound's source goes first: a decoder waiting on a stalled stream is
	// let go before the player is closed.
	if pcm != nil {
		pcm.Close()
	}
	if auc != nil {
		auc.Stop()
		auc.Close()
	}
	if st != nil {
		st.Close()
	}
}

// restartLocked stops the decoder of the picture and starts it again at at,
// as the generation gen. p.mu is held; the old decoder is left to notice
// and go, its frames dropped for the new generation's.
func (p *Player) restartLocked(at time.Duration) {
	if p.cancel != nil {
		p.cancel()
		p.cancel = nil
	}
	p.base = at
	p.gen++
	gen := p.gen
	ctx, cancel := context.WithCancel(context.Background())
	p.cancel = cancel
	args := []string{"-hide_banner", "-loglevel", "error"}
	if at > 0 {
		args = append(args, "-ss", strconv.FormatFloat(at.Seconds(), 'f', 3, 64))
	}
	args = append(args, "-i", p.video, "-an",
		"-vf", fmt.Sprintf("fps=%s,scale=%d:%d", strconv.FormatFloat(p.fps, 'f', -1, 64), p.w, p.h),
		"-f", "rawvideo", "-pix_fmt", "rgba", "-")
	cmd := exec.CommandContext(ctx, p.ffmpeg, args...)
	hideProc(cmd)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return
	}
	cmd.Stderr = io.Discard
	if err := cmd.Start(); err != nil {
		return
	}
	go p.pump(ctx, gen, stdout, cmd)
}

// recoverDecoder restarts the picture's decoder at where the sound is
// when the decoder stopped before the video had played out. It does
// nothing when the player is closing, was superseded, or reached the end.
func (p *Player) recoverDecoder(ctx context.Context, gen int) {
	if ctx.Err() != nil {
		return
	}
	p.mu.Lock()
	if p.closed || p.gen != gen || p.ended {
		p.mu.Unlock()
		return
	}
	pos := p.auc.Position()
	dur := p.auc.Duration()
	if dur <= 0 {
		dur = p.knownDur
	}
	p.mu.Unlock()
	if dur > 0 && pos >= dur-800*time.Millisecond {
		return
	}
	time.Sleep(250 * time.Millisecond)
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed || p.gen != gen || p.ended {
		return
	}
	at := p.auc.Position()
	if at < 0 {
		at = 0
	}
	p.restartLocked(at)
}

// pump reads the frames of one decoder generation and shows each when the
// sound has reached it.
func (p *Player) pump(ctx context.Context, gen int, stdout io.ReadCloser, cmd *exec.Cmd) {
	defer func() {
		// Close the pipe first, so a decoder blocked writing to it can go,
		// then stop the process and reap it, so no ffmpeg is left behind.
		stdout.Close()
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		_ = cmd.Wait()
		// A decoder that stopped short of the end (a stream connection
		// dropped, a partial read) took the picture with it while the sound
		// played on: start it again where the sound has got to.
		p.recoverDecoder(ctx, gen)
	}()
	frame := image.NewRGBA(image.Rect(0, 0, p.w, p.h))
	idx := 0
	for {
		if _, err := io.ReadFull(stdout, frame.Pix); err != nil {
			return
		}
		p.mu.Lock()
		stale := p.closed || p.gen != gen
		base := p.base
		p.mu.Unlock()
		if stale {
			return
		}
		target := base + time.Duration(float64(idx)*float64(time.Second)/p.fps)
		idx++
		// Wait for the sound to come to the frame: paused, it stands still;
		// ended or superseded, the decoder goes.
		for {
			if ctx.Err() != nil {
				return
			}
			p.mu.Lock()
			stale = p.closed || p.gen != gen
			paused, ended := p.paused, p.ended
			p.mu.Unlock()
			if stale || ended {
				return
			}
			if paused {
				time.Sleep(10 * time.Millisecond)
				continue
			}
			if p.auc.Position() >= target {
				break
			}
			time.Sleep(2 * time.Millisecond)
		}
		p.mu.Lock()
		fn := p.onFrame
		ok := !p.closed && p.gen == gen && !p.ended
		p.mu.Unlock()
		if ok && fn != nil {
			fn(frame)
		}
		// The frame handed over belongs to the callback now: a new one for
		// the next, which the bitmap may keep without a copy.
		frame = image.NewRGBA(image.Rect(0, 0, p.w, p.h))
	}
}
