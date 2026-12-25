package app

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/lyrics"
)

// The three dots of an interlude (the user, 2026-12-05): a long stretch with
// nothing to sing shows the next line coming, and, a moment in, three dots
// breathing where the words would be, as Apple Music's lyrics do. They come
// in only once the silence has lasted: at the first beat of it the line just
// sung still holds the eye.

const (
	// interludeGap is the silence that counts as an interlude — a long one,
	// ten seconds and more, as it takes the dots to be worth their while (the
	// user, 2026-12-06: six was too short) — and interludeWait how much of it
	// passes before the dots come in.
	interludeGap  = 10 * time.Second
	interludeWait = 500 * time.Millisecond
	// interludeIntroGap is the silence that counts before a song's first line:
	// its opening runs long often enough, and eight seconds of it already want
	// the dots (the user, 2026-12-07; eight, not seven, 2026-12-08).
	interludeIntroGap = 8 * time.Second
	// interludeFade is how long they take to come in and go out, the lines
	// below sliding down as the row opens and back up as it closes.
	interludeFade = 320 * time.Millisecond
)

// singingEnd is when a line is over: its last word's end where the lyric
// times the words, and otherwise as long as its words take at a singer's pace
// — the line lyrics give only a start to runs on till the next one, and an
// interlude is exactly the stretch it does not fill.
func singingEnd(l lyrics.Line) time.Duration {
	// A line the lyric times word by word ends with its last word. One it
	// only breaks into words, untimed, says nothing of where the voice stops:
	// that is measured instead, or every line would run on to the next and no
	// silence would ever count.
	if len(l.Words) > 0 && karaokeTimed(l.Words) {
		return lineSungEnd(l)
	}
	rate := float32(len([]rune(l.Text))) / 4.5
	end := l.At + time.Duration(float32(time.Second)*rate)
	if end < l.At+1500*time.Millisecond {
		end = l.At + 1500*time.Millisecond
	}
	if l.End > l.At && end > l.End-500*time.Millisecond {
		end = max(l.At+1200*time.Millisecond, l.End-500*time.Millisecond)
	}
	return end
}

// interludeK is how far the dots have come in at pos, over the line i — or
// before the first, i of -1, for the intro of a song that starts late — how
// far through the silence that is, 0 to 1, and false where there is no
// interlude there.
func interludeK(lines []lyrics.Line, i int, pos time.Duration) (k, through float32, ok bool) {
	if i+1 >= len(lines) || i < -1 {
		return 0, 0, false
	}
	var from time.Duration
	gap := interludeGap
	if i >= 0 {
		from = singingEnd(lines[i])
	} else {
		// Before the first line it is the song's opening that is long.
		gap = interludeIntroGap
	}
	to := lines[i+1].At
	if to-from < gap {
		return 0, 0, false
	}
	through = clamp01(float32((pos - from).Seconds() / (to - from).Seconds()))
	at := pos - from - interludeWait
	if at < 0 {
		return 0, through, false
	}
	// Gone a little before the next line comes, so that it does not come in
	// through them.
	if left := to - pos; left < interludeFade {
		return clamp01(float32(left) / float32(interludeFade)), through, true
	}
	return clamp01(float32(at) / float32(interludeFade)), through, true
}

// introDots reports whether a long opening gets the three dots: only where
// the credits are hidden. With them left in, that opening shows the names of
// who made the song, and dots standing over them read as a song not begun
// (the user, 2026-12-08).
func (a *app) introDots() bool { return a.settings.HideCredits }

// interludeBreath is how the dots breathe at now: the rhythm page's three
// dots, a little larger and smaller together, which is what the lyrics'
// wanted to be (the user, 2026-12-06: lighting one after another there read
// as jumping).
func interludeBreath(now time.Time) float32 {
	return 1 + 0.12*float32(math.Sin(float64(now.UnixMilli())/420))
}

// interludeOpen is how far the row has opened at p, 0 to 1 of the way through
// the slide: a damped spring's step, quick off the mark and easing into its
// place, as the lines are carried (lyricGlide), rather than a curve of one
// pace through (the user, 2026-12-06: the slide was stiff).
func interludeOpen(p float32) float32 {
	if p <= 0 {
		return 0
	}
	if p >= 1 {
		return 1
	}
	const decay, freq = 5.0, 4.2
	e := math.Exp(-decay * float64(p))
	open := 1 - e*(math.Cos(freq*float64(p))+decay/freq*math.Sin(freq*float64(p)))
	return float32(max(0, min(1.04, open)))
}

// interludeRow keeps a row's room for the three dots of an interlude and
// draws them in it: a long silence shows as a line of its own, the dots
// where its words would be, as Apple Music's lyrics do (the user, 2026-12-06),
// rather than squeezed into the air under the line sung. The room is kept
// only while the dots are there: at the first beat of the silence the line
// just sung still holds the eye.
func (a *app) interludeRow(c *ui.Context, k, through float32, st linesStyle, tucked bool) {
	if k <= 0 {
		return
	}
	breath := interludeBreath(c.Now())
	// A row of the list's own, as tall as one line of the lyrics and inset as
	// they are, so that it reads as the line the silence would have had. The
	// dots sit a little lower where the line above ends with its translation,
	// which hugs the bottom of its box (the user, 2026-12-06).
	top := float32(4)
	if tucked {
		top = 9
	}
	// The room opens and closes with the dots, rather than being there or not:
	// the lines below slide down as the silence shows and back up as it ends,
	// where the list used to jump a line at a time (the user, 2026-12-06). It
	// goes in on a spring, as the lines are carried to the one sung, rather
	// than at one pace through (the user, 2026-12-06: the slide was stiff).
	open := interludeOpen(k)
	row := ui.Box(c.Key("interlude")).Height(st.size * st.lineHeight * open).Opacity(clamp01(k * 1.6)).Clip()
	row.Children(func() {
		// Set in from the row's edge as the words are, so that the dots start
		// where the line above them starts.
		ui.Row(c.Key("dots")).Absolute().Left(17).Top(top).Bottom(0).AlignItems(ui.Center).Gap(14).Children(func() {
			for i := range 3 {
				// The rhythm page's three dots: all of them breathing
				// together, and lightening along the row as the silence runs
				// out, rather than one flashing white at a time (the user,
				// 2026-12-06).
				lit := clamp01(through*3 - float32(i))
				ui.Box(c.Key(i)).Size(12, 12).Radius(999).
					Background(white.Alpha(0.2+0.7*lit)).Scale(breath, breath)
			}
		})
	})
	// And the frames they move in, while the song runs: a paused song keeps
	// them where they are rather than redrawing the page for them. The slide
	// asks for a frame each the display draws, the breathing for one at the
	// rate chosen: the row opening at thirty frames read as steps (the user,
	// 2026-12-06).
	if a.pl.Playing() {
		if k < 0.999 {
			a.animationFrame(c)
		} else {
			c.After(33 * time.Millisecond)
		}
	}
}
