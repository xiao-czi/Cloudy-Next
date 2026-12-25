package app

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/lyrics"
)

// The karaoke fill (settings.LyricKaraoke, 丝滑滚动 in the settings): a line
// of lyrics fills with light as it is sung, a sweep running along it from its
// first word to its last, as QQ Music's lyrics do, rather than each word
// turning bright at once.

// karaokeWidths measures each word of a line, in the size and weight it
// shows at, for the light to stop inside the one being sung.
func karaokeWidths(c *ui.Context, words []lyrics.Word, size float32, weight int) []float32 {
	out := make([]float32, len(words))
	for i, w := range words {
		out[i], _ = c.MeasureText(0, ui.Span{Text: w.Text, Size: size, Weight: weight})
	}
	return out
}

// widthKey is what a measurement depends on: the words, the type they are
// set in, and the font of the face they are set in.
type widthKey struct {
	font   string
	text   string
	size   float32
	weight int
}

// widthOf is how wide text measures in a face, kept from frame to frame:
// a line drawn filling is shaped twice a frame, and the width of every word
// must not be measured again each time (the first frames of a song, when
// they all are, are where that showed).
func (a *app) widthOf(c *ui.Context, font, text string, size float32, weight int) (float32, float32) {
	k := widthKey{font: font, text: text, size: size, weight: weight}
	if m, ok := a.widths[k]; ok {
		return m[0], m[1]
	}
	w, h := c.MeasureText(0, ui.Span{Text: text, Font: font, Size: size, Weight: weight})
	if a.widths == nil || len(a.widths) > 4096 {
		a.widths = make(map[widthKey][2]float32, 512)
	}
	a.widths[k] = [2]float32{w, h}
	return w, h
}

// widthsOf is karaokeWidths, in the face font, measured once a word.
func (a *app) widthsOf(c *ui.Context, font string, words []lyrics.Word, size float32, weight int) []float32 {
	out := make([]float32, len(words))
	for i, w := range words {
		out[i], _ = a.widthOf(c, font, w.Text, size, weight)
	}
	return out
}

// karaokeLineWidth is how wide a line is across, the sum of its words'.
func karaokeLineWidth(widths []float32) float32 {
	var w float32
	for _, x := range widths {
		w += x
	}
	return w
}

// karaokeReach is how far along a line the light has got at pos, in its own
// width: the words done, and the part of the one being sung.
func karaokeReach(widths []float32, words []lyrics.Word, pos time.Duration) float32 {
	var reach float32
	for i, w := range words {
		lit := wordLit(w, pos)
		if lit <= 0 {
			break
		}
		if i >= len(widths) {
			break
		}
		if lit >= 1 {
			reach += widths[i]
			continue
		}
		reach += widths[i] * lit
		break
	}
	return reach
}

// karaokeReachAcross is the cut at one pace over the whole line, total wide:
// from its first word's moment to its last, or over the line's own span where
// the lyric gives no word times. Per word, the cut raced through the words
// sung quickly and crawled through the slow ones (the user, 2026-12-06).
func karaokeReachAcross(total float32, l lyrics.Line, pos time.Duration) float32 {
	from, to := l.At, l.End
	if len(l.Words) > 0 && karaokeTimed(l.Words) {
		from, to = l.Words[0].Start, l.Words[len(l.Words)-1].End
	}
	if to <= from {
		return total
	}
	return total * clamp01(float32((pos-from).Seconds())/float32((to-from).Seconds()))
}

// karaokeClip is the room a line's lit part keeps: from its left edge to
// reach, of its whole width.
func karaokeClip(width, reach float32) (right float32) {
	return max(0, width-reach)
}

// karaokeWipe lays what body draws over the text under it, in key, cut
// where the voice has got to: reach of width across, the whole of it drawn
// beyond the cut and hidden by the box's edge.
func karaokeWipe(c *ui.Context, key any, width, height, reach float32, body func()) {
	if reach <= 0 {
		return
	}
	ui.Box(c.Key(key)).Absolute().Left(0).Top(0).Width(min(width, reach)).Height(height).ClipX().
		PassThrough().Children(func() {
		ui.Box(c.Key([2]any{"full", key})).Absolute().Left(0).Top(0).Width(width).PassThrough().Children(body)
	})
}

// lyricFill is how the line sung fills, as the settings offer it: "sweep", a
// cut running along it as the desktop lyrics run; "glyph", a letter at a
// time; "words", a word at a time and no fill; or "off", the whole line at
// once (the user, 2026-12-05).
func (a *app) lyricFill() string {
	if !a.settings.LyricKaraoke {
		if a.settings.NpWholeLines {
			return "off"
		}
		return "words"
	}
	if a.settings.LyricFill == "glyph" {
		return "glyph"
	}
	return "sweep"
}

// noWordsFill says whether a line the lyric gives no word times for fills as
// it is sung: 丝滑滚动 fills such a line letter by letter, unless the listener
// turns the fill off for lyrics that come whole lines at a time, which then
// light at once as with 丝滑滚动 关 (the user, 2026-12-13).
func (a *app) noWordsFill() bool {
	if a.lyricFill() == "off" {
		return false
	}
	return a.settings.FillNoWords
}

// lineSungEnd is when a line's last word is sung: the line is over then, not
// where the next begins, which in word-timed lyrics may be before it.
func lineSungEnd(l lyrics.Line) time.Duration {
	end := l.End
	if end < l.At {
		end = l.At
	}
	for _, w := range l.Words {
		end = max(end, w.End)
	}
	return end
}

// karaokeTimed says whether a line's words are given times: without any, the
// light would cross the whole line the moment it began.
func karaokeTimed(words []lyrics.Word) bool {
	for _, w := range words {
		if w.End > w.Start {
			return true
		}
	}
	return false
}

// glyphInk is how a line's letters are set and lit, a letter at a time: the
// face, the size, and the color of those sung and those to come.
type glyphInk struct {
	font       string
	size       float32
	weight     int
	lineHeight float32
	// spacing is the letters' spacing, as the line it lights is set.
	spacing  float32
	dim, lit ui.Color
}

// lyricInk is the play page's letters: the accent's white, dim where unsung.
func lyricInk(a *app, st linesStyle) glyphInk {
	return glyphInk{font: a.lyricFamily(), size: st.size, weight: st.weight, lineHeight: st.lineHeight,
		spacing: -0.4, dim: white.Alpha(0.38), lit: white}
}

// sweepSpacing is the letters' spacing the play page's lines are set with.
const sweepSpacing = -0.4

// drawnWidths is how wide each word of a line shows, as the line is drawn:
// there the words run into one another, set with their spacing, so a word's
// own width is the width of the line up to it less the width up to the word
// before it. Measured on its own, a word came out wider than it shows, and
// the cut ran ahead of the letters it was meant to follow (the user,
// 2026-12-06: the front of a word lit at once, the rest crawled).
func (a *app) drawnWidths(c *ui.Context, font string, words []lyrics.Word, size float32, weight int) []float32 {
	out := make([]float32, len(words))
	var text string
	var prev float32
	for i, w := range words {
		text += w.Text
		wide, _ := a.widthOf(c, font, text, size, weight)
		out[i] = wide - prev + sweepSpacing*float32(len([]rune(w.Text)))
		prev = wide
	}
	return out
}

// karaokeEdge is how far along a line, in the width it shows at, the light
// has got at pos: the words sung, and the part of the one being sung, at
// that word's own pace. A line the lyric gives no word times for runs at one
// pace over its own span.
func karaokeEdge(drawn []float32, l lyrics.Line, pos time.Duration) float32 {
	if !karaokeTimed(l.Words) {
		var total float32
		for _, d := range drawn {
			total += d
		}
		return karaokeReachAcross(total, l, pos)
	}
	var x float32
	for i, w := range l.Words {
		lit := wordLit(w, pos)
		if lit <= 0 || i >= len(drawn) {
			break
		}
		if lit >= 1 {
			x += drawn[i]
			continue
		}
		x += drawn[i] * lit
		break
	}
	return x
}

// karaokeSweep draws a line as the desktop lyrics run: a cut along it, at
// whatever width it takes, each word at its own pace. A line too wide for one
// row is broken here, in our own rows, so that the cut can follow it onto the
// next row — the engine lays out its own rows, so it cannot be cut where it
// wraps (the user, 2026-12-05).
func (a *app) karaokeSweep(c *ui.Context, l lyrics.Line, st linesStyle, room float32, pos time.Duration, glow bool) bool {
	if len(l.Words) == 0 || room <= 0 {
		return false
	}
	font := a.lyricFamily()
	drawn := a.drawnWidths(c, font, l.Words, st.size, st.weight)
	rows, rowW, h := a.sweepRows(c, font, l.Words, drawn, st, room)
	if len(rows) == 0 {
		return false
	}
	edge := karaokeEdge(drawn, l, pos)
	ink := lyricInk(a, st)
	// The cut, row by row: where the light has got to, less what the rows
	// before this one take up — both in the width the words show at, so the
	// cut sits on the letter the voice is on. The row is set once, dark, and
	// lit again over it clipped to the cut, both runs laid out at the row's
	// own width: colored letter by letter instead, the cut turned a letter's
	// whole box bright at once and the sweep read as the letter-at-a-time
	// fill (the user, 2026-12-06). What drifted before was a copy laid out at
	// a width of its own (the glow), not the run clipped here.
	var before float32
	ui.Column(c.Key("sweep")).AlignItems(ui.Start).Children(func() {
		for ri, idx := range rows {
			r := ri
			cut := min(max(edge-before, 0), rowW[ri])
			words := make([]lyrics.Word, len(idx))
			widths := make([]float32, len(idx))
			for j, wi := range idx {
				words[j], widths[j] = l.Words[wi], drawn[wi]
				before += drawn[wi]
			}
			// A row as tall as the line itself sets it: the type's own height
			// ran taller than the line's, and the air between the line sung
			// and its translation grew with the fill switched to the sweep
			// (the user, 2026-12-06).
			ui.Box(c.Key([2]int{0, r})).Width(rowW[ri]).Height(h).Children(func() {
				if glow {
					a.sweepGlow(c, [2]int{3, r}, l, idx, cut, ink)
				}
				a.karaokeRowRun(c, [2]int{1, r}, words, rowW[ri], h, cut, ink)
			})
		}
	})
	return true
}

// sweepGlow sets the light of one row of a line sung, behind its words: the
// same run again, lit as far as cut has got across the row. Laid out here, row
// by row, it sits under the letters exactly. Laid out by the engine instead it
// wrapped on lines of its own, over a sweep broken at other cuts, and the same
// letters showed twice (which is why the sweep used to be left without a glow
// at all).
func (a *app) sweepGlow(c *ui.Context, key any, l lyrics.Line, idx []int, cut float32, ink glyphInk) {
	aura := lineAura * a.glowGain()
	if aura <= 0.01 || len(idx) == 0 {
		return
	}
	var text string
	for _, wi := range idx {
		text += l.Words[wi].Text
	}
	a.glowCut(c, key, text, cut, ink, aura).Absolute().Top(0).Left(0).PassThrough()
}

// karaokeRowRun sets one row of a line sung: its words dark, and again lit,
// clipped to cut of the width they show at.
func (a *app) karaokeRowRun(c *ui.Context, key any, words []lyrics.Word, width, height, cut float32, ink glyphInk) {
	run := func(k any, col ui.Color) {
		ui.RichText(c.Key(k)).NoWrap().FontSize(ink.size).FontWeight(ink.weight).LineHeight(ink.lineHeight).
			LetterSpacing(ink.spacing).Children(func() {
			for wi, wd := range words {
				ui.Text(c.Key(wi), wd.Text).TextColor(col)
			}
		})
	}
	run("dim", ink.dim)
	karaokeWipe(c, "lit", width, height, cut, func() { run("full", ink.lit) })
}

// sweepRows breaks a line into the rows it shows at, room across: the words
// that fit on each, and how wide each row is and how tall its letters. The
// words run into one another as drawn, so no gap is counted between them.
func (a *app) sweepRows(c *ui.Context, font string, words []lyrics.Word, drawn []float32, st linesStyle, room float32) ([][]int, []float32, float32) {
	_, h := a.widthOf(c, font, " ", st.size, st.weight)
	if h <= 0 {
		h = st.size * 1.2
	}
	var (
		rows [][]int
		rowW []float32
		cur  []int
		used float32
	)
	flush := func() {
		if len(cur) == 0 {
			return
		}
		var text string
		for _, wi := range cur {
			text += words[wi].Text
		}
		if _, hh := a.widthOf(c, font, text, st.size, st.weight); hh > h {
			h = hh
		}
		rows, rowW = append(rows, cur), append(rowW, used)
		cur, used = nil, 0
	}
	for i := range words {
		if len(cur) > 0 && used+drawn[i] > room {
			flush()
		}
		cur, used = append(cur, i), used+drawn[i]
	}
	flush()
	return rows, rowW, h
}

// karaokeSweepText draws a line the lyric gives no words for as the sweep
// draws one it has: the letters set row by row at room across, dark, and lit
// again clipped to the cut the voice has made over the line's own span. Those
// lines used to fall back to the letter-at-a-time fill, so the sweep was not
// there where the lyric timed whole lines only (the user, 2026-12-06).
func (a *app) karaokeSweepText(c *ui.Context, l lyrics.Line, st linesStyle, room float32, pos time.Duration, glow bool) bool {
	if room <= 0 || l.Text == "" {
		return false
	}
	ink := lyricInk(a, st)
	font := a.lyricFamily()
	_, h := a.widthOf(c, font, " ", st.size, st.weight)
	if h <= 0 {
		h = st.size * 1.2
	}
	type sweepRow struct {
		text string
		w    float32
	}
	var (
		rows []sweepRow
		cur  []rune
		used float32
	)
	flush := func() {
		if len(cur) == 0 {
			return
		}
		t := string(cur)
		if _, hh := a.widthOf(c, font, t, st.size, st.weight); hh > h {
			h = hh
		}
		rows = append(rows, sweepRow{t, used})
		cur, used = nil, 0
	}
	// Each letter's width across the row as the row is set: measured one at a
	// time a space came out as nothing, and the cut and the light of the row
	// after it ran on ahead of the letters it was meant for (the user,
	// 2026-12-17).
	_, widths := a.rowPen(c, l.Text, ink)
	for i, r := range []rune(l.Text) {
		rw := widths[i]
		if len(cur) > 0 && used+rw > room {
			flush()
		}
		cur, used = append(cur, r), used+rw
	}
	flush()
	if len(rows) == 0 {
		return false
	}
	var total float32
	for _, r := range rows {
		total += r.w
	}
	edge := karaokeReachAcross(total, l, pos)
	var before float32
	ui.Column(c.Key("sweep")).AlignItems(ui.Start).Children(func() {
		for ri, r := range rows {
			row := r
			run := func(k any, col ui.Color) {
				ui.RichText(c.Key(k)).NoWrap().FontSize(ink.size).FontWeight(ink.weight).LineHeight(ink.lineHeight).
					LetterSpacing(ink.spacing).Children(func() {
					ui.Text(c.Key(0), row.text).TextColor(col)
				})
			}
			cut := min(max(edge-before, 0), row.w)
			before += row.w
			ui.Box(c.Key(ri)).Width(row.w).Height(h).Children(func() {
				if glow {
					if aura := lineAura * a.glowGain(); aura > 0.01 {
						a.glowCut(c, [2]any{"glow", ri}, row.text, cut, ink, aura).
							Absolute().Top(0).Left(0).PassThrough()
					}
				}
				run("dim", ink.dim)
				karaokeWipe(c, "lit", row.w, h, cut, func() { run("full", ink.lit) })
			})
		}
	})
	return true
}

// karaokeGlyphs draws a line of words lit as the voice crosses it, a glyph at
// a time, each letter fading in over its own width: the other fill the
// settings offer (the user, 2026-12-05).
func (a *app) karaokeGlyphs(c *ui.Context, words []lyrics.Word, widths []float32, reach float32, st linesStyle) {
	a.karaokeGroups(c, words, widths, reach, lyricInk(a, st))
}

// karaokeGlyphsOf draws a line the lyric gives no words for, its letters lit
// as the line is sung: without them the line showed whole the moment it
// began, which is no fill at all.
func (a *app) karaokeGlyphsOf(c *ui.Context, text string, width, reach float32, st linesStyle) {
	a.karaokeText(c, text, width, reach, lyricInk(a, st))
}

// glyphKey is what a line laid out for the fill depends on: its words, the
// type they are set in, and the face.
type glyphKey struct {
	font   string
	text   string
	size   float32
	weight int
	groups int
}

// glyphLine is a line of the lyrics laid out for filling: its letters, how
// wide each one shows, and how wide each word's letters run, kept from frame
// to frame. A line of Japanese, its words short and many, was split and
// shaped anew every frame, and the page stuttered as it filled (the user,
// 2026-12-13).
type glyphLine struct {
	letters []rune    // the line's letters, in the order the words go
	widths  []float32 // and how wide each shows
	stride  []float32 // how wide each word's letters run
	starts  []int     // where each word's letters begin in letters
	total   float32   // the line's letters across
}

// glyphLineOf lays a line out for the fill, or takes the one kept for it.
func (a *app) glyphLineOf(c *ui.Context, words []lyrics.Word, text string, ink glyphInk) *glyphLine {
	var b strings.Builder
	for _, w := range words {
		b.WriteString(w.Text)
	}
	if len(words) == 0 {
		b.WriteString(text)
	}
	key := glyphKey{font: ink.font, text: b.String(), size: ink.size, weight: ink.weight, groups: len(words)}
	if gl, ok := a.glyphs[key]; ok {
		return gl
	}
	gl := &glyphLine{}
	if len(words) == 0 {
		gl.starts = []int{0}
		gl.add(a, c, text, ink)
		gl.stride = []float32{gl.total}
	} else {
		for _, w := range words {
			gl.starts = append(gl.starts, len(gl.letters))
			before := gl.total
			gl.add(a, c, w.Text, ink)
			gl.stride = append(gl.stride, gl.total-before)
		}
	}
	if a.glyphs == nil || len(a.glyphs) > 512 {
		a.glyphs = make(map[glyphKey]*glyphLine, 64)
	}
	a.glyphs[key] = gl
	return gl
}

// add appends the letters of text to the line, with how wide each shows.
func (gl *glyphLine) add(a *app, c *ui.Context, text string, ink glyphInk) {
	for _, r := range text {
		w := a.glyphWidth(c, r, ink)
		gl.letters = append(gl.letters, r)
		gl.widths = append(gl.widths, w)
		gl.total += w
	}
}

// karaokeGroups lights each word's letters, the light reaching across them in
// the order the words go. The reach comes in over the words; here it is taken
// into the letters, word by word, so that the run keeps its own widths — the
// words of the desktop lyrics carry the gap after them, and letters scaled to
// those ran out along the line from the words under them.
func (a *app) karaokeGroups(c *ui.Context, words []lyrics.Word, widths []float32, reach float32, ink glyphInk) {
	gl := a.glyphLineOf(c, words, "", ink)
	a.karaokeLine(c, gl, glyphLetterReach(gl, words, widths, reach), ink)
}

// glyphLetterReach is how far the light has got across a line's letters,
// from reach across its words: the words of the desktop lyrics carry the
// gap after them, and letters scaled to those ran out along the line from
// the words under them.
func glyphLetterReach(gl *glyphLine, words []lyrics.Word, widths []float32, reach float32) float32 {
	letterReach := reach
	if len(widths) == len(words) && len(gl.stride) == len(words) {
		var before, letters float32
		for i := range words {
			w := max(widths[i], 0.01)
			if reach >= before+w {
				before += w
				letters += gl.stride[i]
				letterReach = letters
				continue
			}
			letterReach = letters + (reach-before)*gl.stride[i]/w
			break
		}
	}
	return letterReach
}

// karaokeText lights a line's letters across a width known for the whole.
func (a *app) karaokeText(c *ui.Context, text string, width, reach float32, ink glyphInk) {
	gl := a.glyphLineOf(c, nil, text, ink)
	if gl.total > 0 && width > 0 {
		reach = reach * gl.total / width
	}
	a.karaokeLine(c, gl, reach, ink)
}

// karaokeLight is how far into the light a letter at reach is, over wide: one
// already sung, one to come, or the part of the one the light is on, in steps
// of a twelfth — fine enough to fade smoothly, coarse enough that letters lit
// alike share a run.
func karaokeLight(reach, wide float32) float32 {
	if wide <= 0 {
		return 1
	}
	return min(float32(int(clamp01(reach/wide)*12+0.5))/12, 1)
}

// glyphRun is letters of a line lit alike, drawn as one span.
type glyphRun struct {
	text string
	lit  float32
}

// glyphRuns splits gl into the runs it shows at, lit at reach: a run to a
// letter is hundreds of nodes laid out anew every frame, which is where
// Japanese lyrics, their lines many short words, stuttered (the user,
// 2026-12-13). The glow of the line is cut into the same runs, so it is laid
// out as the letters are.
func glyphRuns(gl *glyphLine, reach float32) []glyphRun {
	var runs []glyphRun
	var run []rune
	lit := float32(-1)
	flush := func() {
		if len(run) == 0 {
			return
		}
		runs = append(runs, glyphRun{string(run), lit})
		run = run[:0]
	}
	x := float32(0)
	for i, r := range gl.letters {
		at := karaokeLight(reach-x, gl.widths[i])
		if at != lit {
			flush()
			lit = at
		}
		run = append(run, r)
		x += gl.widths[i]
	}
	flush()
	return runs
}

// karaokeLine lights a line laid out for filling, each letter fading in over
// its own width, letters lit alike in one run.
func (a *app) karaokeLine(c *ui.Context, gl *glyphLine, reach float32, ink glyphInk) {
	rt := ui.RichText(c.Key("glyphs")).FontSize(ink.size).FontWeight(ink.weight)
	if ink.spacing != 0 {
		rt = rt.LetterSpacing(ink.spacing)
	}
	if ink.lineHeight > 0 {
		rt = rt.LineHeight(ink.lineHeight)
	}
	runs := glyphRuns(gl, reach)
	rt.Children(func() {
		for i, r := range runs {
			ui.Text(c.Key(i), r.text).TextColor(ink.dim.Mix(ink.lit, r.lit))
		}
	})
}

// glyphWidth is how wide one letter of the lyrics is, as they show.
func (a *app) glyphWidth(c *ui.Context, r rune, ink glyphInk) float32 {
	w, _ := a.widthOf(c, ink.font, string(r), ink.size, ink.weight)
	return w
}
