package app

import (
	"strings"

	"netease-music-mygo/internal/lyrics"
)

// shownCache is the song's lyrics without their credits, kept while the
// player holds the same lines, not to sift them every frame.
type shownCache struct {
	from   *lyrics.Line
	n      int
	name   string
	artist string
	lines  []lyrics.Line
}

// shownLyrics are the lyrics of the song playing as Now Playing and the
// desktop lyrics show them: without the lines naming who made it, as 作词
// and 作曲, if the listener hid them; and none for a piece with none but
// NetEase's line saying it has none (纯音乐，请欣赏), which then shows in
// the middle as for any with none, not at the top as a line sung.
func (a *app) shownLyrics() ([]lyrics.Line, bool) {
	lines, loaded := a.pl.Lyrics()
	if pureMusic(lines) {
		return nil, loaded
	}
	if !a.settings.HideCredits || len(lines) == 0 {
		return lines, loaded
	}
	var name, artist string
	if tr := a.pl.Current(); tr != nil {
		name, artist = tr.Name, tr.ArtistNames()
	}
	sc := &a.shownLines
	if sc.from != &lines[0] || sc.n != len(lines) || sc.name != name || sc.artist != artist {
		sc.from, sc.n, sc.name, sc.artist = &lines[0], len(lines), name, artist
		sc.lines = withoutCredits(lines, name, artist)
	}
	return sc.lines, loaded
}

// pureMusic reports whether lines say only that the song has no words:
// besides who made it, nothing but a line of 纯音乐.
func pureMusic(lines []lyrics.Line) bool {
	if len(lines) == 0 || len(lines) > 8 {
		return false
	}
	said := false
	for _, l := range lines {
		text := strings.TrimSpace(l.Text)
		switch {
		case strings.Contains(text, "纯音乐"):
			said = true
		case text == "" || lyrics.IsCredit(text):
		default:
			return false
		}
	}
	return said
}

// withoutCredits returns lines without the credits among them. Lyrics that
// are only credits are left as they are: better than none.
//
// A set may sign its lyric with the song's name and artists where no colon
// tells it is a credit ("Wake （Live） - Hillsong Young & Free"), so the
// lines at the head that name the artists on one side of a dash go too —
// head being the run before the first line sung, where a set puts its
// credits and where the lyric itself does not begin (the user, 2026-12-08:
// the line showed lit over the intro, and the dots stood under it).
func withoutCredits(lines []lyrics.Line, name, artist string) []lyrics.Line {
	out := make([]lyrics.Line, 0, len(lines))
	head := true
	for i, l := range lines {
		text := strings.TrimSpace(l.Text)
		credit := lyrics.IsCredit(text)
		if !credit && head {
			// The artists alone, or the song's name with them on either
			// side of the dash; and the name on a line of its own, there
			// when the artists follow it.
			credit = lyrics.CreditOf(text, artist) ||
				(name != "" && lyrics.SameText(text, name) && i+1 < len(lines) &&
					lyrics.CreditOf(strings.TrimSpace(lines[i+1].Text), artist))
		}
		if text != "" && !credit {
			head = false
		}
		if !credit {
			out = append(out, l)
		}
	}
	if len(out) == 0 {
		return lines
	}
	return out
}

// npLine is l as Now Playing lights it: word by word, or, with the
// switch off, whole at once, as a line with no words.
func (a *app) npLine(l lyrics.Line) lyrics.Line {
	if a.settings.NpWholeLines {
		l.Words = nil
	}
	return l
}
