package app

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/lyrics"
	"netease-music-mygo/internal/netease"
)

// The lyrics in the Windows taskbar: the line sung over its translation, or
// over the line that follows, by the song's cover, in the taskbar's free
// room (taskbar_host_windows.go puts the window there). Over the pointer,
// the song's buttons come in over the words; a click on the cover opens the
// app, a right click its menu, the wheel sets the volume.

// tbState is the taskbar lyrics' window and what places it.
type tbState struct {
	win    *mygo.Window
	scan   *tbScanner
	layout tbLayout // what the scanner last found
	want   float32  // how wide the content would be, in DIPs
	// winW is how wide the window is, in DIPs: as wide as the content at
	// once as it grows, as it shrinks only once it has (tbView).
	winW   float32
	placed tbRect // where the window was put, in the taskbar's pixels
	over   bool   // the pointer is over it
	// widthOf is the song and lyrics want was measured for.
	widthOf tbWidthKey
	swap    tbSwap
	cover   tbCoverSwap
	// How far the line sung and its translation have slid, too long for
	// the room (tbSlide).
	slideMain, slideSub deskSlideState
	gpu                 bool // the lyrics paint on the GPU, to fade the ends of a line sliding
	shape               tbShapeCache
	// watchSeq keeps one watchdog chain alive at a time: every second it
	// puts the window back on top of the taskbar and shows it again if it
	// was hidden or covered, until the lyrics are turned off.
	watchSeq uint64
}

// tbShapeCache is the horizontal hit region last put on the taskbar lyrics
// window: clicks outside it belong to the taskbar's empty area, not Cloudy.
type tbShapeCache struct {
	hwnd  uintptr
	n     int
	spans [2][2]int32
}

// tbSwap is the lines changing: the ones before going up and out as the
// new ones rise in, as the desk lyrics' do.
type tbSwap struct {
	key, main, sub string // what shows
	at             time.Time
	oldMain        string // what showed before, going
	oldSub         string
	// How far the lines had slid, as last drawn, and so as they go: from
	// where they were, not their start. -1 is a line not sliding.
	mainOff, subOff       float32
	oldMainOff, oldSubOff float32
}

// tbCoverSwap is the cover changing with the song: the new one fading in
// over the one before, growing to its size.
type tbCoverSwap struct {
	url, old string
	at       time.Time
}

// How the cover and the width change with the song.
const tbCoverFade = 450 * time.Millisecond

var tbGlide = ui.Animation{Spring: ui.SpringOptions{Duration: 450 * time.Millisecond}}

type tbWidthKey struct {
	id    string
	lines int
}

// How wide the taskbar lyrics may be, in DIPs: the shortest that still
// holds the cover, the buttons and a few words; the longest before a line
// is better cut short than taking the taskbar.
const tbMinW, tbMaxW = 180, 440

// tbWatchEvery is how often the watchdog re-raises the taskbar lyric window
// and shows it again if something took it down, so a right click on the
// taskbar, a flyout or an Explorer reshuffle cannot leave it gone for good.
const tbWatchEvery = time.Second

// tbTrackKey identifies the song for the taskbar lyrics: its id, and where
// a local file is, so that two sources with one id do not look alike.
func tbTrackKey(tr *netease.Track) string {
	if tr == nil {
		return ""
	}
	if tr.LocalPath != "" {
		return fmt.Sprintf("%d|%s", tr.ID, tr.LocalPath)
	}
	return fmt.Sprintf("%d", tr.ID)
}

// applyTaskbarLyrics shows the taskbar lyrics or takes them away, as the
// settings say.
func (a *app) applyTaskbarLyrics() {
	if !tbSupported || a.win == nil {
		return
	}
	t := &a.tb
	if !a.settings.TaskbarLyrics {
		t.watchSeq++
		t.scan.stop()
		t.scan, t.layout = nil, tbLayout{}
		t.placed = tbRect{}
		a.dropFloat(&t.win)
		return
	}
	if t.scan == nil {
		t.scan = startTaskbarScan(func(l tbLayout) {
			a.post(func() {
				a.tb.layout = l
				a.placeTaskbarLyrics()
			})
		})
	}
	a.placeTaskbarLyrics()
}

// toggleTaskbarLyrics turns them on or off, from wherever that is offered.
func (a *app) toggleTaskbarLyrics() {
	a.settings.TaskbarLyrics = !a.settings.TaskbarLyrics
	a.applyTaskbarLyrics()
	a.changed()
}

// placeTaskbarLyrics puts the window in the taskbar's room, as wide as its
// content, or hides it where there is no room or nothing plays.
func (a *app) placeTaskbarLyrics() {
	t := &a.tb
	l := t.layout
	if !a.settings.TaskbarLyrics || a.quitting {
		return
	}
	// One watchdog chain: it re-runs this placement next second, which also
	// re-raises the window over the taskbar's own parts and shows it again
	// if it was hidden behind them or taken down.
	t.watchSeq++
	seq := t.watchSeq
	time.AfterFunc(tbWatchEvery, func() {
		a.post(func() {
			if seq != a.tb.watchSeq || !a.settings.TaskbarLyrics || a.quitting {
				return
			}
			a.placeTaskbarLyrics()
		})
	})
	room, left := l.roomFor(a.settings.TaskbarLyricsSide)
	// No song: nothing to show. A taskbar scan that failed for a moment is
	// not a reason to hide lyrics that are already in place: keep them where
	// they are until the next scan finds the room again.
	if a.pl.Current() == nil {
		if t.win != nil && t.win.IsVisible() {
			t.win.Hide()
		}
		return
	}
	if !l.ok {
		return
	}
	// The lyrics stay while paused, as the desktop lyrics do: pausing is
	// not a reason to take them out of the taskbar. Only having no song, no
	// room or turning them off hides them.
	if room.w() < tbPx(tbMinW, l.dpi) {
		if t.win != nil && t.win.IsVisible() {
			t.win.Hide()
		}
		return
	}
	if t.win == nil {
		a.openTaskbarLyrics()
		if t.win == nil {
			return
		}
	}
	hwnd := t.win.NativeHandle()
	if tbParent(hwnd) != l.taskbar {
		if !tbAttach(hwnd, l.taskbar) {
			a.dropFloat(&t.win)
			return
		}
		t.placed = tbRect{}
	}
	want := t.winW
	if want == 0 {
		want = tbMinW
	}
	if !left {
		// By the tray, as wide as the room, never resized: its right end
		// stays put, and a window resized shows what it drew before by its
		// left end for a frame, the buttons a little off. The lyrics glide
		// in it (tbView).
		want = tbMaxW
	}
	w := min(tbPx(want, l.dpi), room.w())
	x := room.L
	if !left {
		x = room.R - w // by the tray
	}
	r := tbRect{L: x - l.bar.L, R: x - l.bar.L + w, B: l.bar.h()}
	if r != t.placed {
		t.placed = r
		tbMove(hwnd, r.L, r.T, r.w(), r.h())
		tbSetOwn(tbRect{L: x, T: l.bar.T, R: x + w, B: l.bar.B})
	}
	if !t.win.IsVisible() {
		t.win.ShowInactive()
	}
	// Put it over the taskbar's own parts again: right-clicking the tray
	// icon or the lyrics, or closing that menu, can reorder the taskbar's
	// children and leave the lyrics behind them.
	tbRaise(hwnd)
}

// openTaskbarLyrics makes the window: a flyout, which alone shows what is
// behind where it draws nothing, of the tray's icon or else of the main
// window, which never takes the keyboard. Being a child of the taskbar
// once placed, its owner places it again only as it is resized or moves.
func (a *app) openTaskbarLyrics() {
	opts := mygo.FlyoutOptions{Hidden: true, Width: tbMinW, Height: 48, Content: ui.View(a.tbView)}
	if a.tray != nil {
		opts.Tray = a.tray
	} else {
		opts.Parent = a.win
	}
	win := mygo.NewFlyout(opts)
	win.OnClose(func(e *mygo.CloseEvent) {
		if !a.quitting {
			e.PreventDefault() // an Escape: it stays
		}
	})
	// The taskbar went, explorer restarting, and took its children with
	// it: a new window goes in the new taskbar, as the scanner finds it.
	win.OnClosed(func() {
		if a.tb.win == win {
			a.tb.win, a.tb.placed = nil, tbRect{}
		}
	})
	if opts.Parent != nil {
		// Placed again by its owner as that moves: back in the taskbar.
		off := a.win.OnMove(func() { a.tb.placed = tbRect{}; a.placeTaskbarLyrics() })
		win.OnClosed(off)
	}
	a.tb.win = win
}

// tbShown is what the taskbar lyrics show (tbLines).
type tbShown struct {
	main, sub string
	key       string // changes as what shows does, also for a line sung again in the same words
	// line is the line sung, nil for the song; its translation, under it,
	// is sung with it (subSung), to end with it.
	line    *lyrics.Line
	subSung bool
	end     time.Duration
}

// tbLines returns what the taskbar lyrics show: the line sung and its
// translation, or the line after it; the song and its artists before the
// first line, between lines, while paused, or with no lyrics.
func (a *app) tbLines() tbShown {
	tr := a.pl.Current()
	if tr == nil {
		return tbShown{main: mygo.App.Name()}
	}
	id := tbTrackKey(tr)
	song := tbShown{main: tr.Name, sub: tr.ArtistNames(), key: id}
	if !a.pl.Playing() {
		return song
	}
	lines, _ := a.shownLyrics()
	cur := lyrics.Index(lines, a.lyricPos())
	if cur < 0 || lines[cur].Text == "" {
		return song
	}
	l := &lines[cur]
	sh := tbShown{main: l.Text, key: fmt.Sprintf("%s:%d", id, cur), line: l, end: l.End}
	if sh.end <= l.At {
		sh.end = l.At + 4*time.Second
		if cur+1 < len(lines) {
			sh.end = lines[cur+1].At
		}
	}
	switch {
	case l.Translation != "":
		sh.sub, sh.subSung = l.Translation, true
	case cur+1 < len(lines):
		sh.sub = lines[cur+1].Text
	}
	return sh
}

// tbSungAt is the word of words being sung at pos, and how far through it
// the voice is: -1 where none is.
func tbSungAt(words []lyrics.Word, pos time.Duration) (int, float32) {
	for i, w := range words {
		if w.End <= w.Start {
			continue
		}
		if pos < w.Start {
			return -1, 0
		}
		if pos < w.End {
			return i, clamp01(float32((pos - w.Start).Seconds()) / float32((w.End - w.Start).Seconds()))
		}
	}
	return -1, 0
}

// tbSung is how far through the line sung the singing is at pos, from 0
// to 1: through its words as they are sung, else through its time.
func tbSung(sh tbShown, pos time.Duration) float32 {
	l := sh.line
	if i, f := tbSungAt(l.Words, pos); i >= 0 {
		before, all := 0, 0
		for k, w := range l.Words {
			n := len([]rune(w.Text))
			if k < i {
				before += n
			}
			all += n
		}
		if all > 0 {
			n := float32(len([]rune(l.Words[i].Text)))
			return clamp01((float32(before) + n*float32(min(f, 1))) / float32(all))
		}
	}
	if sh.end > l.At {
		return clamp01(float32(pos-l.At) / float32(sh.end-l.At))
	}
	return 0
}

// tbInk is the color of the taskbar lyrics' words: the taskbar's own, light
// on a dark taskbar.
func (a *app) tbInk() ui.Color {
	if a.thumbDark {
		return white
	}
	return ui.RGB(0, 0, 0)
}

const (
	tbCover     = 32 // the cover's size, in DIPs
	tbGap       = 10 // between the cover and the words
	tbPad       = 6  // at either end
	tbMainSize  = 14
	tbSubSize   = 12
	tbButton    = 28 // the song's buttons, over the pointer
	tbButtonGap = 2
)

// tbView is the taskbar lyrics: the cover, the two lines, and over the
// pointer the song's buttons. They keep to the side of the room they
// start from, by the widgets or by the tray: as the song changes and the
// lyrics grow or shrink to it, the cover there and the buttons stay put,
// to be pressed again and again.
func (a *app) tbView(c *ui.Context) {
	a.floatTheme(c)
	c.Root().Font(a.deskFamily())
	a.followCover()
	pl := a.pl
	tr := pl.Current()
	ink := a.tbInk()
	sh := a.tbLines()
	l := a.tb.layout
	room, left := l.roomFor(a.settings.TaskbarLyricsSide)

	root := ui.Row(c.Key("tb")).Fill().AlignItems(ui.Center)
	if !left {
		root.Justify(ui.End) // by the tray
	}

	// As wide as the song's longest line, between the shortest and the
	// longest, gliding there as the song changes; the window, by the
	// widgets, as wide at once as the lyrics grow, and narrower only once
	// they have shrunk (by the tray it holds the room: placeTaskbarLyrics).
	want := a.tbWidth(c)
	a.tb.want = want
	if l.ok && l.dpi > 0 {
		// No wider than the room: the buttons at its end stay in it.
		want = min(want, float32(room.w())*96/float32(l.dpi))
	}
	wide := want
	if a.motion != motionOff {
		wide = root.AnimateTo("w", want, tbGlide)
	} else {
		root.Jump("w", want)
	}
	gliding := math.Abs(float64(wide-want)) > 0.5
	if gliding {
		c.AnimationFrame()
	}
	if want > a.tb.winW+0.5 || (!gliding && math.Abs(float64(a.tb.winW-want)) > 0.5) {
		a.tb.winW = want
		a.post(a.placeTaskbarLyrics)
	}

	// A line too long for the room slides along as it is sung, as the
	// desktop lyrics' do; its translation with it.
	wordsW := wide - 2*tbPad - tbCover - tbGap
	mainOff, subOff := float32(-1), float32(-1)
	if sh.line != nil {
		f := tbSung(sh, a.lyricPos())
		mainOff = a.tbSlide(c, &a.tb.slideMain, sh.main, tbMainSize, 600, f, wordsW)
		if sh.subSung {
			subOff = a.tbSlide(c, &a.tb.slideSub, sh.sub, tbSubSize, 500, f, wordsW)
		}
	}
	in, out := a.tbSwapping(c, sh, mainOff, subOff)
	inAlpha, inY, outAlpha, outY := a.deskSwapPose(in, out)
	mainW, _ := a.tbTextSize(c, sh.main, tbMainSize, 600)
	subW, _ := a.tbTextSize(c, sh.sub, tbSubSize, 500)
	textW := max(mainW, subW)

	root.Children(func() {
		body := ui.Row(c.Key("body")).Width(wide).Shrink(0).FillHeight().AlignItems(ui.Center).Padding(0, tbPad).Gap(tbGap)
		// On the lyrics alone: by the tray, the window holds more than them.
		body.HandleInput(func(ev ui.InputEvent) bool {
			if ev.Kind == ui.InputPointerDown && ev.Button == 1 {
				// The app's menu, where the click is: the tray's own, or with
				// no tray icon the system's.
				if a.tray != nil {
					a.toggleTrayPopup()
				} else if win := a.tb.win; win != nil {
					a.post(func() { a.trayMenu().Popup(win) })
				}
				return true
			}
			return a.scrollVolume(ev)
		})
		over := body.Hovered()
		if over != a.tb.over {
			a.tb.over = over
			if !over {
				a.post(a.placeTaskbarLyrics) // the window sizes again for the room
			}
		}
		shown := body.AnimateTo("over", b2f(over), motionHover)
		if shown > 0 && shown < 1 {
			c.AnimationFrame()
		}
		a.shapeTaskbarLyrics(wide, left, l, room, textW, over)
		body.Children(func() {
			cover := ui.ButtonBase(c.Key("cover")).Size(tbCover, tbCover).Shrink(0).FocusRing(false).
				Cursor(ui.CursorPointer).Label("打开 Cloudy")
			if cover.Clicked() {
				a.showMain()
			}
			cover.Children(func() { a.tbCoverArt(c, tr, ink) })
			words := ui.Box(c.Key("words")).Grow(1).Shrink(1).MinWidth(0).PassThrough()
			if shown > 0 {
				words.Opacity(1 - 0.85*shown)
			}
			words.Children(func() {
				now := a.tbWords(c, "now", sh.main, sh.sub, ink, wordsW, mainOff, subOff)
				if in < 1 {
					now.Opacity(inAlpha).Translate(0, inY)
				}
				if out < 1 {
					s := &a.tb.swap
					a.tbWords(c, "was", s.oldMain, s.oldSub, ink, wordsW, s.oldMainOff, s.oldSubOff).Absolute().Left(0).Right(0).Top(0).
						Opacity(outAlpha).Translate(0, outY)
				}
			})
			if shown > 0 {
				a.tbButtons(c, ink, shown, left)
			}
		})
	})

	// Drawn again as the line changes, not on a clock.
	if pl.Playing() {
		lines, _ := a.shownLyrics()
		pos := a.lyricPos()
		next := time.Second
		if i := lyrics.Index(lines, pos); i+1 < len(lines) {
			next = max(lines[i+1].At-pos, 30*time.Millisecond)
		}
		c.After(next)
	}
}

// tbWords are the two lines, main over sub, in a room so wide: each slid
// off along so far, or with an off of -1, cut short.
func (a *app) tbWords(c *ui.Context, key, main, sub string, ink ui.Color, room, mainOff, subOff float32) ui.Element {
	col := ui.Column(c.Key(key)).Gap(1).MinWidth(0).PassThrough()
	col.Children(func() {
		a.tbText(c, "main", main, tbMainSize, 600, ink, room, mainOff)
		if sub != "" {
			a.tbText(c, "sub", sub, tbSubSize, 500, ink.Alpha(0.7), room, subOff)
		}
	})
	return col
}

// tbText is a line of the taskbar lyrics, slid off along its room, or with
// off -1, or fitting, cut short.
func (a *app) tbText(c *ui.Context, key, text string, size float32, weight int, color ui.Color, room, off float32) {
	w, h := a.tbTextSize(c, text, size, weight)
	if off < 0 || w <= room+0.5 {
		ui.Text(c.Key(key), text).FontSize(size).FontWeight(weight).TextColor(color).SingleLine().Ellipsis("…")
		return
	}
	run := w - room
	off = min(off, run)
	box := ui.Box(c.Key(key)).Width(room).Height(h).ClipX().PassThrough()
	box.Draw(func(p *ui.Painter, _ ui.Rect) { a.tb.gpu = p.Accelerated() })
	if a.tb.gpu {
		// Fading toward the ends it has more past; drawn by the CPU, that
		// is too slow for every frame, and it is cut there only.
		box.Effect(deskScrollEffect(off, run, false, ui.Point{}))
	}
	box.Children(func() {
		// As wide as the whole line: laid out in the room, it was cut short.
		ui.Box(c.Key("slide")).Absolute().Left(-off).Top(0).Width(w + 1).Height(h).PassThrough().Children(func() {
			ui.Text(c.Key("t"), text).FontSize(size).FontWeight(weight).TextColor(color).SingleLine()
		})
	})
}

// tbSlide is how far the line text, at size and weight, slides off along a
// room so wide, f of it sung: -1 as it fits.
func (a *app) tbSlide(c *ui.Context, s *deskSlideState, text string, size float32, weight int, f, room float32) float32 {
	w, _ := a.tbTextSize(c, text, size, weight)
	if w <= room+0.5 {
		*s = deskSlideState{}
		return -1
	}
	off, moving := a.slideOn(s, c, text, w*f-room*deskScrollLead, w-room, room)
	switch {
	case moving:
		c.AnimationFrame()
	case a.pl.Playing() && off < w-room:
		// Nothing else redraws the bar while the line waits to slide (the
		// desk has its fill), so look again soon.
		c.After(100 * time.Millisecond)
	}
	return off
}

// tbTextSize is how large text is, at size and weight, in the lyrics' font.
func (a *app) tbTextSize(c *ui.Context, text string, size float32, weight int) (w, h float32) {
	if text == "" {
		return 0, 0
	}
	return a.widthOf(c, a.deskFamily(), text, size, weight)
}

// tbSwapping notes what shows, by key, and returns how far in the new lines
// are and how far out the ones before, 1 for none changing: on the desk
// lyrics' clock (deskSwapping), the song changing as a line does.
func (a *app) tbSwapping(c *ui.Context, sh tbShown, mainOff, subOff float32) (in, out float32) {
	s := &a.tb.swap
	now := c.Now()
	if sh.key != s.key {
		if s.key != "" && a.motion != motionOff && s.main != "" {
			s.oldMain, s.oldSub, s.at = s.main, s.sub, now
			s.oldMainOff, s.oldSubOff = s.mainOff, s.subOff
		} else {
			s.at = time.Time{}
		}
		s.key = sh.key
	}
	s.main, s.sub, s.mainOff, s.subOff = sh.main, sh.sub, mainOff, subOff
	if s.at.IsZero() {
		return 1, 1
	}
	dur, outDur := deskSwapIn, deskSwapOut
	if a.motion != motionFull {
		dur, outDur = deskSwapLiteIn, deskSwapLiteIn
	}
	gone := now.Sub(s.at)
	if gone >= max(dur, outDur) {
		s.at = time.Time{}
		return 1, 1
	}
	c.AnimationFrame()
	return clamp01(float32(gone) / float32(dur)), clamp01(float32(gone) / float32(outDur))
}

// tbCoverArt is the song's cover, the new one fading in over the one
// before and growing to its size as the song changes.
func (a *app) tbCoverArt(c *ui.Context, tr *netease.Track, ink ui.Color) {
	cv := &a.tb.cover
	url := ""
	if tr != nil {
		url = tr.Album.PicURL
	}
	now := c.Now()
	if url != cv.url {
		if a.motion != motionOff && a.tb.swap.key != "" {
			cv.old, cv.at = cv.url, now
		}
		cv.url = url
	}
	in := float32(1)
	if !cv.at.IsZero() {
		if in = clamp01(float32(now.Sub(cv.at)) / float32(tbCoverFade)); in >= 1 {
			cv.at = time.Time{}
		} else {
			c.AnimationFrame()
		}
	}
	art := func(key, url string) ui.Element {
		box := ui.Box(c.Key(key)).Absolute().Top(0).Left(0).Right(0).Bottom(0)
		box.Children(func() {
			if url != "" {
				a.coverFill(c, url, int(math.Ceil(tbCover*3)), 8)
			} else {
				ui.Box(c).Size(tbCover, tbCover).Radius(8).Background(ink.Alpha(0.12))
			}
		})
		return box
	}
	if in < 1 {
		// Under the new one, whole: never a gap as that one loads.
		art("was", cv.old)
	}
	now1 := art("now", url)
	if in < 1 {
		e := easeOutCubic(in)
		s := 0.86 + 0.14*e
		now1.Opacity(e).TransformOrigin(0.5, 0.5).Scale(s, s)
	}
}

// tbButtons are the song's buttons, over the words, coming in as the
// pointer does: its heart, as the mini player's, then the previous song,
// play or pause, the next. They keep to the side that stays put: by the
// cover on the left, at the end by the tray.
func (a *app) tbButtons(c *ui.Context, ink ui.Color, shown float32, left bool) {
	row := ui.Row(c.Key("buttons")).Absolute().Top(0).Bottom(0).AlignItems(ui.Center).Gap(tbButtonGap).Opacity(shown)
	if left {
		row.Left(tbPad + tbCover + tbGap - (tbButton-16)/2)
	} else {
		row.Right(tbPad)
	}
	row.Children(func() {
		if tr := a.pl.Current(); tr != nil && !heartless(tr) {
			a.heartButton(c.Key("like"), tr, 16, ink, ui.Hex("#ff3b43"), iconHeart, iconHeartFill).Size(tbButton, tbButton)
		} else {
			ui.Box(c.Key("like")).Size(tbButton, tbButton) // the others where they always are
		}
		if iconButton(c.Key("prev"), iconPrev, 16, ink, "上一首").Size(tbButton, tbButton).Clicked() {
			a.pl.Prev()
		}
		if playButton(c.Key("play"), a.pl.Playing(), 18, ink).Size(tbButton, tbButton).Clicked() {
			a.pl.TogglePlay()
		}
		if iconButton(c.Key("next"), iconNext, 16, ink, "下一首").Size(tbButton, tbButton).Clicked() {
			a.pl.Next()
		}
	})
}

// tbShapeRects returns the horizontal spans (DIPs, full height) of the
// taskbar lyrics window that should receive the pointer: the cover and
// current line, and while hovered the whole body so the pointer can cross
// to the buttons. Everything else is left to the taskbar's own menu.
func tbShapeRects(wide float32, left bool, room tbRect, dpi int, textW float32, over bool) [][2]float32 {
	const pad = float32(tbPad)
	textStart := pad + tbCover + tbGap
	wordsW := max(0, wide-2*pad-tbCover-tbGap)
	textShown := min(textW, wordsW)
	buttonsW := float32(4*tbButton + 3*tbButtonGap)
	btnStart := pad + tbCover + tbGap - (tbButton-16)/2
	if left {
		// Content starts at the window's left; the window grows with the
		// lyrics, so nothing empty trails them.
		r := max(textStart+textShown, btnStart+buttonsW) + 4
		return [][2]float32{{0, r}}
	}
	roomDip := float32(room.w()) * 96 / float32(dpi)
	winDip := min(tbMaxW, roomDip)
	bodyLeft := max(0, winDip-wide)
	bodyRight := bodyLeft + wide
	if over {
		return [][2]float32{{bodyLeft, bodyRight}}
	}
	textRight := min(bodyRight, bodyLeft+textStart+textShown+4)
	return [][2]float32{{bodyLeft, textRight}}
}

// shapeTaskbarLyrics limits the taskbar child's window region to the lyrics
// content (cover, current line and the hover buttons), so right-clicking the
// empty taskbar around it reaches the taskbar's own menu instead of Cloudy's.
func (a *app) shapeTaskbarLyrics(wide float32, left bool, l tbLayout, room tbRect, textW float32, over bool) {
	win := a.tb.win
	if win == nil || !l.ok || l.dpi <= 0 || !a.settings.TaskbarLyrics {
		return
	}
	hwnd := win.NativeHandle()
	if hwnd == 0 {
		return
	}
	dpi := l.dpi
	dips := tbShapeRects(wide, left, room, dpi, textW, over)
	var spans [][2]int32
	for _, d := range dips {
		x1, x2 := tbPx(d[0], dpi), tbPx(d[1], dpi)
		if x2 > x1 {
			spans = append(spans, [2]int32{x1, x2})
		}
	}
	if len(spans) == 0 {
		return
	}
	var key [2][2]int32
	copy(key[:], spans)
	c := &a.tb.shape
	if c.hwnd == hwnd && c.n == len(spans) && c.spans == key {
		return
	}
	if tbSetShape(hwnd, spans) {
		c.hwnd, c.n, c.spans = hwnd, len(spans), key
	}
}

// tbWidth is how wide the taskbar lyrics are for the song playing: as its
// longest line and translation, or its name and artists.
func (a *app) tbWidth(c *ui.Context) float32 {
	tr := a.pl.Current()
	lines, _ := a.shownLyrics()
	key := tbWidthKey{lines: len(lines)}
	if tr != nil {
		key.id = tbTrackKey(tr)
	}
	if key == a.tb.widthOf && a.tb.want != 0 {
		return a.tb.want
	}
	a.tb.widthOf = key
	width := func(text string, size float32, weight int) float32 {
		w, _ := a.tbTextSize(c, text, size, weight)
		return w
	}
	var words float32
	if tr != nil {
		words = max(width(tr.Name, tbMainSize, 600), width(tr.ArtistNames(), tbSubSize, 500))
	}
	for i := range lines {
		words = max(words, width(lines[i].Text, tbMainSize, 600), width(lines[i].Translation, tbSubSize, 500))
		if words >= tbMaxW {
			break
		}
	}
	return min(max(tbPad*2+tbCover+tbGap+words+2, tbMinW), tbMaxW)
}
