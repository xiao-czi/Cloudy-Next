package app

import (
	"context"
	"errors"
	"fmt"
	"image"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/download"
	"netease-music-mygo/internal/lyricvideo"
	"netease-music-mygo/internal/mv"
	"netease-music-mygo/internal/netease"
)

// The song's MV, watched in a dialog over the app or downloaded to the
// video folder (the user, 2026-12-23). NetEase serves the video as an mp4
// at a handful of resolutions: watching picks one of them, downloads it
// into the app's cache and plays it there (internal/mv); downloading
// saves the mp4 itself, at the resolution chosen.
//
// mvState is the dialog's own: what it shows (watch or download), the
// song's MV detail with the addresses of its resolutions, the player of
// the picture and sound, and how the download is doing.
type mvState struct {
	open  bool
	mode  string // "watch" or "download"
	track netease.Track
	mvid  int64

	detail     *netease.MVDetail
	detailBusy bool
	detailErr  string
	detailGen  int

	qualities []int
	quality   int

	// watch
	watchGen     int
	watchStop    chan struct{}
	pl           *mv.Player
	bmp          *ui.Bitmap
	hasFrame     bool
	stage        string // "prep" while the video buffers and finds its shape, "play" once the player runs
	fileProgress float32
	buffered     float32 // how much of the video has been fetched, for the seek bar
	watchSpeed   float64 // bytes a second the video is coming in at
	full         bool    // the window is full screen for the video
	fullPrev     bool    // was the window full screen before that
	playErr      string
	scrub        scrubState

	// → held down: when it came and whether the video plays fast now.
	holdAt    time.Time
	holdLast  time.Time
	holdOn    bool
	holdArmed bool

	// download (in the dialog)
	dlBusy     bool
	dlQ        int
	dlProgress float32
	dlOut      string
	dlErr      string
	dlDone     bool
	dlGen      int
}

// mvMenus are 看 MV and 下载 MV in a song's menu, for a song NetEase has a
// video of.
func (a *app) mvMenus(song netease.Track) []menuAction {
	if song.MVid() == 0 {
		return nil
	}
	return []menuAction{
		{label: "看 MV", icon: iconVideo, do: func() { a.openMV(song, "watch") }},
		{label: "下载 MV…", icon: iconDownload, do: func() { a.openMV(song, "download") }},
	}
}

// openMV opens the MV dialog of song: watching it, or downloading it.
func (a *app) openMV(tr netease.Track, mode string) {
	id := tr.MVid()
	if id == 0 {
		a.toast = "这首歌没有 MV"
		a.redraw()
		return
	}
	a.closeMV()
	m := &a.mv
	m.open = true
	m.mode = mode
	m.track = tr
	m.mvid = id
	// One sound at a time: the song pauses while its video takes over.
	if a.pl != nil {
		a.pl.SetPlaying(false)
	}
	a.loadMVDetail()
	a.redraw()
}

// closeMV ends watching or downloading an MV and lets its player go.
func (a *app) closeMV() {
	m := &a.mv
	a.stopMVPlayer()
	a.releaseMVHold()
	if m.full {
		a.setMVFull(false)
	}
	m.detailGen++
	m.watchGen++
	m.dlGen++
	m.open = false
	m.mode = ""
	m.track = netease.Track{}
	m.mvid = 0
	m.detail = nil
	m.detailBusy = false
	m.detailErr = ""
	m.qualities = nil
	m.quality = 0
	m.fileProgress = 0
	m.buffered = 0
	m.watchSpeed = 0
	m.full = false
	m.playErr = ""
	m.bmp = nil
	m.hasFrame = false
	m.dlBusy = false
	m.dlQ = 0
	m.dlProgress = 0
	m.dlDone = false
	m.dlOut = ""
	m.dlErr = ""
}

// stopMVPlayer stops the MV's sound and picture, leaving the dialog's
// other state as it was.
func (a *app) stopMVPlayer() {
	m := &a.mv
	m.watchGen++
	if m.watchStop != nil {
		close(m.watchStop)
		m.watchStop = nil
	}
	if m.pl != nil {
		p := m.pl
		m.pl = nil
		p.Close()
	}
	m.stage = ""
	m.buffered = 0
	m.watchSpeed = 0
	m.holdOn = false
	m.holdArmed = false
	m.holdAt = time.Time{}
}

// loadMVDetail asks NetEase for the MV's detail, with the addresses of its
// resolutions, and then starts watching if that is what the dialog is for.
func (a *app) loadMVDetail() {
	m := &a.mv
	id := m.mvid
	m.detailGen++
	gen := m.detailGen
	m.detailBusy = true
	m.detailErr = ""
	go func() {
		d, err := netease.MVDetailOf(id)
		a.post(func() {
			if !m.open || m.mvid != id || m.detailGen != gen {
				return
			}
			m.detailBusy = false
			if err != nil {
				m.detailErr = "获取 MV 信息失败，请检查网络后重试"
				a.redraw()
				return
			}
			m.detail = d
			m.qualities = d.Qualities()
			if len(m.qualities) == 0 {
				m.detailErr = "这首歌的 MV 暂时没有可播放的清晰度"
				a.redraw()
				return
			}
			if m.quality == 0 || d.URLFor(m.quality) == "" {
				m.quality = m.qualities[0]
			}
			if m.mode == "watch" {
				a.startMVWatch()
			}
			a.redraw()
		})
	}()
}

// startMVWatch streams the MV at the resolution chosen from NetEase the
// way a video site does: the file comes into the cache in the background,
// the player starts once a few seconds of it are in and reads the rest as
// it arrives, and the seek bar shows how much has been fetched. The frame
// takes over the dialog as the player shows it.
func (a *app) startMVWatch() {
	m := &a.mv
	d := m.detail
	if d == nil {
		return
	}
	url := d.URLFor(m.quality)
	if url == "" {
		m.playErr = "这个清晰度暂时不可用，换一个试试"
		a.redraw()
		return
	}
	a.stopMVPlayer()
	m.watchGen++
	stop := make(chan struct{})
	m.watchStop = stop
	m.stage = "prep"
	m.fileProgress = 0
	m.buffered = 0
	m.watchSpeed = 0
	m.playErr = ""
	m.bmp = nil
	m.hasFrame = false
	m.scrub = scrubState{}
	ff, ferr := lyricvideo.FFmpeg()
	if ferr != nil {
		m.watchStop = nil
		m.stage = ""
		m.playErr = "看 MV 需要 ffmpeg，请先安装 ffmpeg 再试"
		a.redraw()
		return
	}
	r, mvid := m.quality, m.mvid
	dur := time.Duration(d.Duration) * time.Millisecond
	mp4 := a.mvFile(mvid, r)
	a.redraw()
	go func() {
		aborted := func() bool {
			select {
			case <-stop:
				return true
			default:
				return false
			}
		}
		fail := func(msg string) {
			a.post(func() {
				if m.watchStop != stop {
					return
				}
				m.stage = ""
				m.playErr = msg
				a.redraw()
			})
		}
		// How fast it is coming in: bytes a second over the last moment.
		var lastT time.Time
		var lastBytes int64
		var speed float64
		st, err := mv.StartStream(url, mp4, func(done, total int64) {
			now := time.Now()
			switch {
			case lastT.IsZero():
				lastT, lastBytes = now, done
			case now.Sub(lastT) >= 250*time.Millisecond:
				speed = float64(done-lastBytes) / now.Sub(lastT).Seconds()
				lastT, lastBytes = now, done
			}
			if total <= 0 {
				return
			}
			f := float32(done) / float32(total)
			a.post(func() {
				if m.watchStop != stop {
					return
				}
				m.fileProgress = f
				m.buffered = f
				if speed > 0 {
					m.watchSpeed = speed
				}
				a.redraw()
			})
		})
		if err != nil {
			fail("MV 加载失败，请检查网络后重试")
			return
		}
		// A little of the video in hand starts it: the moov at its front
		// and a few seconds of picture, as a video site's buffer would.
		for {
			if aborted() {
				st.Close()
				return
			}
			written, total, done, serr := st.Stats()
			if serr != nil {
				st.Close()
				fail("MV 加载失败，请检查网络后重试")
				return
			}
			need := int64(512 << 10)
			if total > 0 && dur > 0 {
				need = max(need, int64(float64(total)/dur.Seconds()*3))
			}
			if total > 0 {
				need = min(need, total)
			}
			if done || written >= need {
				break
			}
			time.Sleep(30 * time.Millisecond)
		}
		if aborted() {
			st.Close()
			return
		}
		p, oerr := mv.OpenStream(ff, st, dur, 960)
		if oerr != nil {
			st.Close()
			fail("MV 播放失败，请重试")
			return
		}
		if aborted() {
			p.Close()
			return
		}
		a.post(func() {
			if m.watchStop != stop {
				p.Close()
				return
			}
			m.pl = p
			m.stage = "play"
			p.SetOnFrame(func(img *image.RGBA) {
				// The player's goroutine waits for the main thread to take the frame,
				// which is what paces it: no frame is read ahead of the one shown.
				mygo.RunOnMain(func() {
					if m.pl != p {
						return
					}
					if m.bmp == nil {
						m.bmp = ui.NewBitmap(img)
					} else if w, h := m.bmp.Size(); w != img.Rect.Dx() || h != img.Rect.Dy() {
						m.bmp = ui.NewBitmap(img)
					} else {
						m.bmp.Update(img)
					}
					m.hasFrame = true
					a.redraw()
				})
			})
			p.SetOnState(func() {
				a.post(func() {
					if m.pl == p {
						a.redraw()
					}
				})
			})
			if f, t, done, _ := st.Stats(); done && t > 0 {
				m.buffered = float32(f) / float32(t)
			}
			p.Play()
			a.redraw()
		})
	}()
}

// startMVDownload saves the MV at resolution q into the video folder: the
// file comes from the cache if watching already fetched it, or is fetched
// there first, so a second download of the same video is a copy.
func (a *app) startMVDownload(q int) {
	m := &a.mv
	d := m.detail
	if d == nil || m.dlBusy {
		return
	}
	url := d.URLFor(q)
	if url == "" {
		m.dlErr = "这个清晰度暂时不可用，换一个试试"
		a.redraw()
		return
	}
	dir := a.videoFolder()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		m.dlErr = "下载文件夹写不进去（" + dir + "）"
		a.redraw()
		return
	}
	base := strings.TrimSuffix(download.FileName(m.track, "mp4"), ".mp4") + " (MV)"
	out := uniqueMVOut(dir, base, ".mp4")
	m.dlGen++
	gen := m.dlGen
	m.dlBusy = true
	m.dlDone = false
	m.dlErr = ""
	m.dlOut = out
	m.dlQ = q
	m.dlProgress = 0
	mvid, title := m.mvid, m.track.Name
	mp4 := a.mvFile(mvid, q)
	a.redraw()
	go func() {
		ctx := context.Background()
		err := ensureMVFile(ctx, url, mp4, func(f float32) {
			a.post(func() {
				if m.open && m.dlGen == gen && m.dlBusy {
					m.dlProgress = f * 0.95
					a.redraw()
				}
			})
		})
		if err == nil {
			part := out + ".part"
			_ = os.Remove(part)
			err = copyFileProgress(mp4, part, func(f float32) {
				a.post(func() {
					if m.open && m.dlGen == gen && m.dlBusy {
						m.dlProgress = 0.95 + f*0.05
						a.redraw()
					}
				})
			})
			if err == nil {
				if rerr := os.Rename(part, out); rerr != nil {
					_ = os.Remove(part)
					err = rerr
				}
			} else {
				_ = os.Remove(part)
			}
		}
		a.post(func() {
			if !m.open || m.dlGen != gen {
				return
			}
			m.dlBusy = false
			if err != nil {
				m.dlErr = "MV 下载失败，请检查网络或磁盘空间后重试"
				a.redraw()
				return
			}
			m.dlProgress = 1
			m.dlDone = true
			a.toast = fmt.Sprintf("已下载 MV「%s」", title)
			a.toastAction = "打开文件夹"
			a.toastDo = func() { mygo.Shell.ShowItemInFolder(out) }
			a.redraw()
		})
	}()
}

// mvCacheDir is where the videos watched are kept, inside the app's other
// cache beside the covers, or a folder of the system's temp.
func (a *app) mvCacheDir() string {
	dir := otherCacheDir(a.settings.CacheFolder)
	if dir == "" {
		dir = filepath.Join(os.TempDir(), "cloudy-mv")
	} else {
		dir = filepath.Join(dir, "MV")
	}
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

// mvFile is the cached file of an MV at a resolution.
func (a *app) mvFile(mvid int64, r int) string {
	return filepath.Join(a.mvCacheDir(), fmt.Sprintf("mv-%d-%d.mp4", mvid, r))
}

// mvWavOf is the WAV of an MV's cached mp4, beside it.
func mvWavOf(mp4 string) string { return strings.TrimSuffix(mp4, ".mp4") + ".wav" }

// uniqueMVOut is dir/base.ext, or the first numbered name beside a file of
// that name already there, so a download never overwrites another.
func uniqueMVOut(dir, base, ext string) string {
	out := filepath.Join(dir, base+ext)
	for i := 2; i < 1000; i++ {
		if _, err := os.Stat(out); errors.Is(err, os.ErrNotExist) {
			return out
		}
		out = filepath.Join(dir, fmt.Sprintf("%s (%d)%s", base, i, ext))
	}
	return out
}

// The files being fetched now, by path, so watching and downloading the
// same video at once fetch it once.
var (
	mvFetchesMu sync.Mutex
	mvFetches   = map[string]chan struct{}{}
)

// ensureMVFile fetches url into path, at progress of it, unless a complete
// file is there already.
func ensureMVFile(ctx context.Context, url, path string, progress func(float32)) error {
	if mv.IsComplete(path) {
		if progress != nil {
			progress(1)
		}
		return nil
	}
	// Watching the same video streams it into this very file: wait for it
	// to be whole rather than fetch it twice.
	for mv.IsGrowing(path) {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(150 * time.Millisecond):
		}
		if mv.IsComplete(path) {
			if progress != nil {
				progress(1)
			}
			return nil
		}
	}
	mvFetchesMu.Lock()
	if ch, ok := mvFetches[path]; ok {
		mvFetchesMu.Unlock()
		select {
		case <-ch:
		case <-ctx.Done():
			return ctx.Err()
		}
		if mv.IsComplete(path) {
			if progress != nil {
				progress(1)
			}
			return nil
		}
		return ensureMVFile(ctx, url, path, progress)
	}
	ch := make(chan struct{})
	mvFetches[path] = ch
	mvFetchesMu.Unlock()
	err := fetchMVFile(ctx, url, path, progress)
	mvFetchesMu.Lock()
	delete(mvFetches, path)
	close(ch)
	mvFetchesMu.Unlock()
	return err
}

// fetchMVFile downloads url into path through a .part beside it, which
// becomes path only whole.
func fetchMVFile(ctx context.Context, url, path string, progress func(float32)) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")
	req.Header.Set("Referer", "https://music.163.com/")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("mv: http %d", res.StatusCode)
	}
	part := path + ".part"
	_ = os.Remove(part)
	f, err := os.Create(part)
	if err != nil {
		return err
	}
	buf := make([]byte, 256<<10)
	total := res.ContentLength
	var done int64
	last := time.Time{}
	for {
		n, rerr := res.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				f.Close()
				_ = os.Remove(part)
				return werr
			}
			done += int64(n)
			if progress != nil && total > 0 && (time.Since(last) >= 100*time.Millisecond || done == total) {
				last = time.Now()
				progress(float32(done) / float32(total))
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close()
			_ = os.Remove(part)
			return rerr
		}
		if ctx.Err() != nil {
			f.Close()
			_ = os.Remove(part)
			return ctx.Err()
		}
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(part)
		return err
	}
	if total > 0 && done != total {
		_ = os.Remove(part)
		return fmt.Errorf("mv: download incomplete (%d of %d bytes)", done, total)
	}
	if err := os.Rename(part, path); err != nil {
		_ = os.Remove(part)
		return err
	}
	if progress != nil {
		progress(1)
	}
	return nil
}

// copyFileProgress copies src to dst, at progress of its bytes.
func copyFileProgress(src, dst string, progress func(float32)) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	total := int64(0)
	if st, err := in.Stat(); err == nil {
		total = st.Size()
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	buf := make([]byte, 256<<10)
	var done int64
	last := time.Time{}
	for {
		n, rerr := in.Read(buf)
		if n > 0 {
			if _, werr := out.Write(buf[:n]); werr != nil {
				out.Close()
				return werr
			}
			done += int64(n)
			if progress != nil && total > 0 && (time.Since(last) >= 100*time.Millisecond || done == total) {
				last = time.Now()
				progress(float32(done) / float32(total))
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			out.Close()
			return rerr
		}
	}
	if err := out.Close(); err != nil {
		return err
	}
	if progress != nil {
		progress(1)
	}
	return nil
}

// setMVFull takes the whole window in and out of full screen for the MV,
// putting the window back as it was when it leaves. While it is in full
// screen the system's title bar and its three buttons are gone and the
// video is centred on the whole screen.
func (a *app) setMVFull(v bool) {
	m := &a.mv
	if m.full == v {
		return
	}
	if v {
		m.fullPrev = a.npFull
		m.full = true
		a.setNpFull(true)
	} else {
		m.full = false
		a.setNpFull(m.fullPrev)
	}
	a.redraw()
}

// mvSeekBy moves the MV by d, within its length: back before its start is
// its start, and on past its end stops short of it.
func (a *app) mvSeekBy(d time.Duration) {
	m := &a.mv
	if m.pl == nil {
		return
	}
	dur := m.pl.Duration()
	to := max(m.pl.Position()+d, 0)
	if dur > 0 {
		to = min(to, max(dur-time.Second, 0))
	}
	m.pl.Seek(to)
	a.redraw()
}

// releaseMVHold puts the MV back at its own speed once → is let go.
func (a *app) releaseMVHold() {
	m := &a.mv
	if !m.holdOn {
		return
	}
	m.holdOn = false
	if m.pl != nil {
		m.pl.SetSpeed(1)
	}
}

// mvArrowRight plays the MV at twice the speed while → is held, and seeks
// on by seekStep on a tap, the same way the song's → does.
func (a *app) mvArrowRight() {
	m := &a.mv
	if m.pl == nil {
		return
	}
	if _, known := arrowKeyDown(); known {
		if !a.settings.ArrowHoldSpeed {
			m.holdArmed = false
			a.mvSeekBy(seekStep)
			return
		}
		if m.holdArmed {
			// A repeat of the key held: mvHoldTick is looking in on it.
			return
		}
		now := seekNow()
		m.holdArmed, m.holdOn = true, false
		m.holdAt, m.holdLast = now, now
		a.redraw()
		return
	}
	if !a.settings.ArrowHoldSpeed {
		a.mvSeekBy(seekStep)
		return
	}
	now := seekNow()
	switch {
	case m.holdAt.IsZero() || now.Sub(m.holdLast) > arrowHoldLull:
		a.releaseMVHold()
		m.holdAt = now
	case !m.holdOn && now.Sub(m.holdAt) >= arrowHoldWait:
		m.holdOn = true
		if !m.pl.Playing() {
			m.pl.Play()
		}
		m.pl.SetSpeed(arrowHoldSpeed)
		a.showHoldSpeedToast()
	}
	m.holdLast = now
	if !m.holdOn {
		a.mvSeekBy(seekStep)
	}
	a.redraw()
}

// mvHoldTick watches → while the MV is watched: a tap seeks when let go
// before arrowHoldWait, a hold plays the video at arrowHoldSpeed once it
// has been held that long, and either way it stops when → is up again.
func (a *app) mvHoldTick(c *ui.Context) {
	m := &a.mv
	if !m.open || m.mode != "watch" || m.pl == nil {
		return
	}
	if _, known := arrowKeyDown(); known {
		if !m.holdArmed {
			return
		}
		down, _ := arrowKeyDown()
		switch {
		case !a.settings.ArrowHoldSpeed || !down:
			m.holdArmed = false
			if m.holdOn {
				a.releaseMVHold()
			} else if !down {
				a.mvSeekBy(seekStep)
			}
			a.redraw()
		default:
			if !m.holdOn && seekNow().Sub(m.holdAt) >= arrowHoldWait {
				m.holdOn = true
				if !m.pl.Playing() {
					m.pl.Play()
				}
				m.pl.SetSpeed(arrowHoldSpeed)
				a.showHoldSpeedToast()
				a.redraw()
			}
			c.After(arrowHoldPoll)
		}
		return
	}
	if !m.holdOn {
		return
	}
	if a.settings.ArrowHoldSpeed && seekNow().Sub(m.holdLast) < arrowHoldLull {
		c.After(arrowHoldPoll)
		return
	}
	a.releaseMVHold()
	a.redraw()
}

// mvTogglePlay plays or pauses the MV watched: what Space does while the
// MV dialog is open.
func (a *app) mvTogglePlay() {
	m := &a.mv
	if m.pl == nil {
		return
	}
	if m.pl.Playing() {
		m.pl.Pause()
	} else {
		m.pl.Play()
	}
	a.redraw()
}

// mvDialog is the dialog of the MV: watching it, with its resolution
// picker and controls, or choosing the resolution to download it at.
func (a *app) mvDialog(c *ui.Context) {
	m := &a.mv
	if !m.open && m.stage == "" && m.pl == nil && m.bmp == nil {
		return
	}
	was := m.open
	ink := a.inkOn(false)
	w, h := c.Size()
	pw := min(920, w-80)
	edge := float32(40)
	if m.mode == "watch" && m.full {
		// Full screen: the window itself takes the whole screen, and the
		// dialog spreads over it with no margin rounding.
		pw = w
		edge = 0
	}
	if m.mode == "download" {
		pw = min(580, w-80)
	}
	if m.open && (m.stage == "prep" || m.dlBusy || m.detailBusy || (m.pl != nil && m.pl.Playing())) {
		// Keeps the progress and the clock moving between frames.
		c.After(100 * time.Millisecond)
	}
	a.dialog(c, "mv", 0.55, &m.open, func(panel ui.Element) {
		panel.Width(pw).MaxHeight(h - edge).TextColor(ink.text)
		radius := float32(26)
		if m.mode == "watch" && m.full {
			radius = 0
		}
		a.dialogPane(panel, radius, false)
		if m.mode == "watch" && m.open {
			// Keep the keyboard on the dialog itself rather than on the
			// button last pressed: Space and the arrows belong to the video
			// even after a click on play, a resolution or full screen.
			panel.Focusable()
			if !panel.Focused() {
				panel.Focus()
			}
		}
		panel.Children(func() {
			title := "看 MV"
			if m.mode == "download" {
				title = "下载 MV"
			}
			dialogHeader(c, ink, title, strings.TrimSpace(m.track.Name+" - "+m.track.ArtistNames()), func() { m.open = false })
			ui.Column(c.Key("mv-body")).Padding(0, 24, 8, 24).Gap(12).Children(func() {
				switch {
				case m.detailBusy:
					ui.Row(c).Justify(ui.Center).Padding(24, 0, 24, 0).Children(func() {
						ui.Text(c, "正在获取 MV 信息…").FontSize(13.5).TextColor(ink.muted)
					})
				case m.detailErr != "":
					ui.Text(c, m.detailErr).FontSize(13.5).TextColor(ink.muted)
					ui.Row(c).Children(func() {
						if settingButton(c.Key("mv-detail-retry"), ink, "重试", iconRefresh, false, false).Clicked() {
							a.loadMVDetail()
						}
					})
				case m.mode == "watch":
					a.mvWatchBody(c, m, ink, pw, h)
				default:
					a.mvDownloadBody(c, m, ink, pw)
				}
			})
			a.mvDialogFooter(c, m, ink)
		})
	})
	if was && !m.open {
		a.closeMV()
	}
}

// mvDialogFooter is the dialog's buttons: downloading the MV at the
// resolution chosen, and closing.
func (a *app) mvDialogFooter(c *ui.Context, m *mvState, ink paneInk) {
	dialogFooter(c, func() {
		if m.detail != nil && len(m.qualities) > 0 && m.detailErr == "" {
			label := "下载 " + netease.MVQualityLabel(m.quality)
			if m.dlBusy {
				label = fmt.Sprintf("正在下载 %d%%", int(m.dlProgress*100+0.5))
			}
			if m.mode == "download" {
				if primaryButton(c.Key("mv-download-go"), label, iconDownload, a.pal, m.dlBusy).Clicked() {
					a.startMVDownload(m.quality)
				}
			} else if settingButton(c.Key("mv-download"), ink, label, iconDownload, m.dlBusy, false).Clicked() {
				a.startMVDownload(m.quality)
			}
		}
		if settingButton(c.Key("mv-close"), ink, "关闭", nil, false, false).Clicked() {
			m.open = false
		}
	})
}

// mvSpeedText is how fast the video is coming in, as a short phrase.
func mvSpeedText(bps float64) string {
	if bps <= 0 {
		return ""
	}
	if bps >= 1<<20 {
		return fmt.Sprintf("%.1f MB/s", bps/(1<<20))
	}
	return fmt.Sprintf("%.0f KB/s", bps/(1<<10))
}

// mvWatchBody is the watching dialog's body: the picture in a 16:9 frame
// (or how far the loading or buffering has got, before a frame shows),
// the seek bar and play button, the resolution pills, the full screen
// button and the download's progress.
func (a *app) mvWatchBody(c *ui.Context, m *mvState, ink paneInk, pw, winH float32) {
	pal := a.pal
	vw := pw - 48
	if m.full {
		vw = pw - 24
		if maxH := winH - 24 - 210; maxH > 180 && vw*9/16 > maxH {
			vw = maxH * 16 / 9
		}
	} else if maxH := winH - 48 - 280; maxH > 220 && vw*9/16 > maxH {
		vw = maxH * 16 / 9
	}
	vh := vw * 9 / 16

	var dur, pos time.Duration
	playing, ended := false, false
	if m.pl != nil {
		dur = m.pl.Duration()
		pos = m.pl.Position()
		playing = m.pl.Playing()
		ended = m.pl.Ended()
	}
	// Buffering: playing has caught up with what has been fetched and
	// waits for more to arrive.
	buffering := false
	if m.hasFrame && playing && m.buffered < 0.999 && dur > 0 {
		if pos.Seconds() >= dur.Seconds()*float64(m.buffered)-0.4 {
			buffering = true
		}
	}
	screen := ui.Box(c.Key("mv-screen")).Width(vw).Height(vh).Radius(14).Background(ui.RGBA(0, 0, 0, 0.92)).Clip()
	screen.Children(func() {
		if m.hasFrame && m.bmp != nil {
			ui.Image(c, m.bmp).Size(vw, vh).Fit(ui.Contain)
		}
		if (m.hasFrame && !buffering) || (m.playErr != "" && !m.hasFrame && m.stage != "prep") {
			return
		}
		if m.hasFrame {
			// The picture, dimmed under the buffering word.
			ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Background(ui.RGBA(0, 0, 0, 0.45))
		}
		ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Center().Children(func() {
			ui.Column(c).Gap(14).AlignItems(ui.Center).Children(func() {
				speed := mvSpeedText(m.watchSpeed)
				switch {
				case m.playErr != "":
					ui.Text(c, m.playErr).FontSize(14).FontWeight(600).TextColor(white).TextAlign(ui.Center)
				case m.stage == "prep" && m.fileProgress > 0 && m.fileProgress < 1:
					ui.Text(c, fmt.Sprintf("正在加载 %s… %d%%", netease.MVQualityLabel(m.quality), int(m.fileProgress*100+0.5))).
						FontSize(14).FontWeight(600).TextColor(white)
					if speed != "" {
						ui.Text(c, "下载速度 "+speed).FontSize(12.5).TextColor(white.Alpha(0.7))
					}
					a.mvBar(c, vw*0.5, m.fileProgress, white.Alpha(0.25), white)
				case buffering:
					ui.Text(c, "正在缓冲…").FontSize(14).FontWeight(600).TextColor(white)
					if speed != "" {
						ui.Text(c, "下载速度 "+speed).FontSize(12.5).TextColor(white.Alpha(0.7))
					}
					a.mvBar(c, vw*0.5, m.buffered, white.Alpha(0.25), white)
				case m.stage == "play" && !m.hasFrame:
					ui.Text(c, "正在缓冲画面…").FontSize(14).FontWeight(600).TextColor(white)
					if speed != "" {
						ui.Text(c, "下载速度 "+speed).FontSize(12.5).TextColor(white.Alpha(0.7))
					}
				default:
					ui.Text(c, "正在准备画面…").FontSize(14).FontWeight(600).TextColor(white)
				}
			})
		})
	})

	ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
		pb := playButton(c, playing, 34, ink.text)
		if pb.Clicked() && m.pl != nil {
			if m.pl.Playing() {
				m.pl.Pause()
			} else {
				m.pl.Play()
			}
			a.redraw()
		}
		a.mvSeekBar(c, m, dur.Seconds(), ink.press, pal.accent)
		ui.Text(c, clock(pos)+" / "+clock(dur)).FontSize(12.5).TextColor(ink.muted).SingleLine()
		if ended {
			ui.Text(c, "已播完").FontSize(12.5).TextColor(ink.muted).SingleLine()
		}
		// Full screen, as a video player's own button.
		fi, ftip := iconFullScreen, "全屏观看 (F11)"
		if m.full {
			fi, ftip = iconLeaveFull, "退出全屏 (F11)"
		}
		fb := iconButton(c.Key("mv-full"), fi, 17, ink.muted, ftip)
		fb.Tooltip(ftip)
		if fb.Clicked() {
			a.setMVFull(!m.full)
		}
	})
	if m.playErr != "" && !m.hasFrame && m.stage != "prep" {
		ui.Row(c).Children(func() {
			if settingButton(c.Key("mv-watch-retry"), ink, "重试", iconRefresh, false, false).Clicked() {
				a.startMVWatch()
			}
		})
	}
	a.mvQualityPills(c, m, ink, true)
	a.mvDownloadStatus(c, m, ink)
}

// mvDownloadBody is the downloading dialog's body: the resolutions to
// choose from, how the download is doing, and where it is saved.
func (a *app) mvDownloadBody(c *ui.Context, m *mvState, ink paneInk, pw float32) {
	ui.Text(c, "选择清晰度").FontSize(13).FontWeight(600).TextColor(ink.muted)
	a.mvQualityPills(c, m, ink, false)
	a.mvDownloadStatus(c, m, ink)
	ui.Text(c, "保存到："+a.videoFolder()).FontSize(12).TextColor(ink.faint).SingleLine()
}

// mvQualityPills is the row of resolutions the video is served in, the
// one chosen filled in the accent; picking another switches the stream
// watching plays, or redoes nothing for a download beyond the next press.
func (a *app) mvQualityPills(c *ui.Context, m *mvState, ink paneInk, watch bool) {
	pal := a.pal
	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		if watch {
			ui.Text(c, "清晰度").FontSize(12.5).TextColor(ink.muted)
		}
		for _, q := range m.qualities {
			on := q == m.quality
			bg, fg := ink.hover, ink.text
			if on {
				bg, fg = pal.accent, pal.onAccent
			}
			if pillButton(c.Key(fmt.Sprintf("mv-q-%d", q)), nil, netease.MVQualityLabel(q), bg, fg).Clicked() && !on {
				m.quality = q
				if watch {
					a.startMVWatch()
				}
				a.redraw()
			}
		}
	})
}

// mvDownloadStatus shows how the MV's download is doing, if it is: its
// progress, its failure, or where it was saved, with a way to the folder.
func (a *app) mvDownloadStatus(c *ui.Context, m *mvState, ink paneInk) {
	pal := a.pal
	switch {
	case m.dlBusy:
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Text(c, fmt.Sprintf("正在下载 %s… %d%%", netease.MVQualityLabel(m.dlQ), int(m.dlProgress*100+0.5))).
				FontSize(12.5).TextColor(ink.muted).SingleLine()
			a.mvBar(c, 200, m.dlProgress, ink.press, pal.accent)
		})
	case m.dlErr != "":
		ui.Text(c, m.dlErr).FontSize(12.5).TextColor(dangerColor)
	case m.dlDone:
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "已保存："+filepath.Base(m.dlOut)).FontSize(12.5).TextColor(ink.muted).SingleLine().Grow(1)
			if settingButton(c.Key("mv-open-folder"), ink, "打开文件夹", iconFolder, false, false).Clicked() {
				mygo.Shell.ShowItemInFolder(m.dlOut)
			}
		})
	}
}

// mvSeekBar is the MV's progress bar: it shows where the video is and
// moves it there when dragged or clicked.
func (a *app) mvSeekBar(c *ui.Context, m *mvState, dur float64, track, fill ui.Color) {
	st := &m.scrub
	if !st.active && !st.held {
		if m.pl != nil {
			st.v = m.pl.Position().Seconds()
		} else {
			st.v = 0
		}
	}
	s := ui.SliderBase(c.Key("mv-seek"), &st.v, 0, max(dur, 1)).Height(22).Grow(1).
		FocusRing(false).Label("MV 进度").Cursor(ui.CursorPointer)
	s.HandleInput(func(ev ui.InputEvent) bool {
		switch ev.Kind {
		case ui.InputPointerDown:
			st.held = ev.Button == 0
		case ui.InputPointerUp:
			st.held = false
		}
		return false
	})
	pressed := st.held
	seek := func(to float64) {
		if m.pl != nil {
			m.pl.Seek(secs(max(0, to)))
		}
	}
	switch {
	case pressed:
		st.active = true
	case st.active:
		st.active = false
		seek(min(st.v, max(0, dur-0.5)))
	case s.Changed():
		seek(min(st.v, max(0, dur-0.5)))
	}
	hot := s.Hovered() || pressed
	thick := float32(4)
	if hot {
		thick = 6
	}
	thick = s.AnimateTo("mv-thick", thick, ui.Snappy)
	s.Draw(func(p *ui.Painter, r ui.Rect) {
		at := st.v
		if !st.active && m.pl != nil {
			at = m.pl.Position().Seconds()
		}
		frac := float32(0)
		if dur > 0 {
			frac = float32(min(1, max(0, at/dur)))
		}
		y := r.Y + (r.H-thick)/2
		head := r.X + r.W*frac
		p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: thick}, track, thick/2)
		// The part already fetched, lighter than the rest, as a video
		// site's bar shows its buffer.
		if buf := min(1, max(0, m.buffered)); buf > 0 {
			p.Fill(ui.Rect{X: r.X, Y: y, W: max(thick, r.W*buf), H: thick}, ui.RGBA(255, 255, 255, 0.24), thick/2)
		}
		p.Fill(ui.Rect{X: r.X, Y: y, W: max(thick, head-r.X), H: thick}, fill, thick/2)
		if hot {
			k := float32(12)
			p.Fill(ui.Rect{X: head - k/2, Y: r.Y + (r.H-k)/2, W: k, H: k}, solid(fill), k/2)
		}
		p.After(100 * time.Millisecond)
	})
}

// mvBar is a thin progress bar, of f from 0 to 1.
func (a *app) mvBar(c *ui.Context, w float32, f float32, track, fill ui.Color) {
	f = min(1, max(0, f))
	ui.Box(c).Width(w).Height(6).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, track, r.H/2)
		if f > 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.H, r.W*f), H: r.H}, fill, r.H/2)
		}
	})
}
