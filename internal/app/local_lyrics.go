package app

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/lyrics"
	"netease-music-mygo/internal/netease"
)

// The lyrics of a file of the listener's own (2026-12-07): a local song has
// only what its tags or its .lrc carry, and many carry nothing. It is looked
// for on NetEase by its title and artist then: a name alike and a length
// within a second of it is taken at once, a name less alike with a length
// near it is asked about, and what is not found at all is left to 更多's
// 使用网易云音乐歌词, where the listener may look again and choose.
//
// What is taken is kept beside the settings, a copy of the LRC, translation
// and word timings, so that it shows at once the next time, with no search.

// borrowedLyrics is NetEase's lyrics of a song, kept for a file of the
// listener's own that has none of its own.
type borrowedLyrics struct {
	Song        int64  `json:"song"`
	Name        string `json:"name"`
	Artist      string `json:"artist"`
	LRC         string `json:"lrc"`
	Translation string `json:"tlyric,omitempty"`
	YRC         string `json:"yrc,omitempty"`
	Roman       string `json:"roman,omitempty"`
}

// lines are the lyrics as they play.
func (b borrowedLyrics) lines() []lyrics.Line {
	lines := lyrics.AddRoman(lyrics.Build(b.LRC, b.Translation, b.YRC), b.Roman)
	if len(lines) == 0 {
		lines = lyrics.FromText(b.LRC)
	}
	return lines
}

// localLyricsState is what the app keeps of that search: the files looked
// for already this run, and the question waiting for an answer.
type localLyricsState struct {
	asked map[string]bool
	ask   localLyricsQuestion
}

// localLyricsQuestion is the search's question: the file, the song it found, and
// how far apart they run. auto says the background search asked, not the
// menu.
type localLyricsQuestion struct {
	open  bool
	local netease.Track
	found netease.Track
	diff  int64
	auto  bool
	busy  bool // the lyrics are on their way
}

// searchNeteaseSongs and fetchNeteaseLyricTexts are the network, for tests
// to replace.
var (
	searchNeteaseSongs     = netease.Search
	fetchNeteaseLyricTexts = netease.LyricsWithRoman
	localLyricsSearchDelay = 1500 * time.Millisecond
)

// localOwnSong reports whether t is a file of the listener's own, which
// NetEase's catalog is not where its lyrics come from.
func localOwnSong(t netease.Track) bool {
	return t.LocalPath != "" && t.ID <= 0 && t.ProgramID == 0
}

// sameLocalSong reports whether a and b are the same file.
func sameLocalSong(a, b netease.Track) bool {
	return a.ID == b.ID && a.LocalPath != "" && downloadPathKey(a.LocalPath) == downloadPathKey(b.LocalPath)
}

// netLyricsDir is where the copies are, beside the settings.
func (a *app) netLyricsDir() string {
	if a.settings.path == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(a.settings.path), "net-lyrics")
}

// borrowedLyricsPath is the copy of t's borrowed lyrics in dir, there or not.
func borrowedLyricsPath(dir string, t netease.Track) string {
	key := ownLyricsKey(t)
	if dir == "" || key == "" {
		return ""
	}
	sum := sha1.Sum([]byte("net:" + key))
	return filepath.Join(dir, hex.EncodeToString(sum[:10])+".json")
}

// readBorrowedLyricsFile returns the borrowed lyrics of t kept in dir.
func readBorrowedLyricsFile(dir string, t netease.Track) (borrowedLyrics, bool) {
	path := borrowedLyricsPath(dir, t)
	if path == "" {
		return borrowedLyrics{}, false
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return borrowedLyrics{}, false
	}
	var l borrowedLyrics
	if json.Unmarshal(b, &l) != nil || l.Song <= 0 {
		return borrowedLyrics{}, false
	}
	return l, true
}

// readBorrowedLyrics returns the borrowed lyrics of t, if any.
func readBorrowedLyrics(dir string, t netease.Track) []lyrics.Line {
	if l, ok := readBorrowedLyricsFile(dir, t); ok {
		return l.lines()
	}
	return nil
}

// hasBorrowedLyrics reports whether NetEase's lyrics are kept for t.
func (a *app) hasBorrowedLyrics(t netease.Track) bool {
	_, ok := readBorrowedLyricsFile(a.netLyricsDir(), t)
	return ok
}

// storeBorrowedLyrics keeps texts as t's lyrics, and reports whether they
// have any lines to keep.
func (a *app) storeBorrowedLyrics(local, found netease.Track, texts netease.LyricTexts) bool {
	b := borrowedLyrics{
		Song: found.ID, Name: found.Name, Artist: found.ArtistNames(),
		LRC: texts.LRC, Translation: texts.Translation, YRC: texts.YRC, Roman: texts.Roman,
	}
	if len(b.lines()) == 0 {
		return false
	}
	path := borrowedLyricsPath(a.netLyricsDir(), local)
	if path == "" {
		return false
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		log.Printf("net lyrics: %v", err)
		return false
	}
	data, err := json.Marshal(b)
	if err != nil {
		return false
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		log.Printf("net lyrics: %v", err)
		return false
	}
	return true
}

// dropBorrowedLyrics puts t's borrowed lyrics away, and takes the file for
// one the listener does not want looked at again: it would be found and
// chosen anew as it played.
func (a *app) dropBorrowedLyrics(t netease.Track) {
	if path := borrowedLyricsPath(a.netLyricsDir(), t); path != "" {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			log.Printf("net lyrics: %v", err)
		}
	}
	a.declineBorrowedLyrics(t)
	a.toast = "已恢复这首歌原来的歌词"
	a.lyricsChanged(t)
	a.redraw()
}

// declinedLyricsFile is where the files the listener said no to are kept.
func (a *app) declinedLyricsFile() string {
	if dir := a.netLyricsDir(); dir != "" {
		return filepath.Join(dir, "declined.json")
	}
	return ""
}

// borrowedLyricsDeclined reports whether the listener said no to the song
// found for t.
func (a *app) borrowedLyricsDeclined(t netease.Track) bool {
	path := a.declinedLyricsFile()
	key := ownLyricsKey(t)
	if path == "" || key == "" {
		return false
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	var keys []string
	if json.Unmarshal(b, &keys) != nil {
		return false
	}
	for _, k := range keys {
		if k == key {
			return true
		}
	}
	return false
}

// declineBorrowedLyrics remembers that the listener said no to t's song.
func (a *app) declineBorrowedLyrics(t netease.Track) {
	path := a.declinedLyricsFile()
	key := ownLyricsKey(t)
	if path == "" || key == "" || a.borrowedLyricsDeclined(t) {
		return
	}
	var keys []string
	if b, err := os.ReadFile(path); err == nil {
		json.Unmarshal(b, &keys)
	}
	keys = append(keys, key)
	if data, err := json.Marshal(keys); err == nil {
		os.MkdirAll(filepath.Dir(path), 0o755)
		if err := os.WriteFile(path, data, 0o644); err != nil {
			log.Printf("net lyrics: %v", err)
		}
	}
}

// localLyricsMatch is a song found, and how much of a match it is: how
// alike the names and the artists, and how far apart the lengths run, in
// milliseconds, -1 where a length is not known. Artist is -1 where either
// side names none.
type localLyricsMatch struct {
	Track  netease.Track
	Name   float32
	Artist float32
	Diff   int64
}

// The three answers of a search: taken at once, asked about, or left.
const (
	localLyricsNone = iota
	localLyricsAsk
	localLyricsTake
)

const (
	// A name this alike, an artist this alike and a length within a second:
	// the same song, surely.
	localLyricsSureName   = 0.9
	localLyricsSureArtist = 0.5
	localLyricsSureSlack  = 1000
	// A name less alike, and a length near: asked about.
	localLyricsAskName   = 0.3
	localLyricsAskArtist = 0.2
	localLyricsAskSlack  = 3000
)

// sure reports whether the song is certainly the file: the name and the
// artist both alike, so that a cover of the same name is not taken for it.
func (m localLyricsMatch) sure() bool {
	return m.Name >= localLyricsSureName && m.Artist >= localLyricsSureArtist &&
		m.Diff >= 0 && m.Diff <= localLyricsSureSlack
}

// maybe reports whether the song may be the file, and is worth asking about:
// a name alike with a length near it, the artist not known or not alike.
func (m localLyricsMatch) maybe() bool {
	return m.Name >= localLyricsAskName && (m.Artist < 0 || m.Artist >= localLyricsAskArtist) &&
		m.Diff >= 0 && m.Diff <= localLyricsAskSlack
}

// localLyricsPick is what a search's matches come to: the one to take or to
// ask about, and which of the three answers it is.
func localLyricsPick(matches []localLyricsMatch) (localLyricsMatch, int) {
	for _, m := range matches {
		if m.sure() {
			return m, localLyricsTake
		}
	}
	for _, m := range matches {
		if m.maybe() {
			return m, localLyricsAsk
		}
	}
	return localLyricsMatch{}, localLyricsNone
}

// searchLocalLyrics looks t up on NetEase by its title and artist, and
// returns what it found, likeliest first.
func searchLocalLyrics(t netease.Track) ([]localLyricsMatch, error) {
	title := lyricTitleFold(t.Name)
	if title == "" {
		return nil, nil
	}
	q := strings.TrimSpace(t.Name)
	if ar := strings.TrimSpace(t.ArtistNames()); ar != "" && ar != "未知歌手" {
		q += " " + ar
	}
	songs, err := searchNeteaseSongs(q, 30)
	if err != nil {
		return nil, err
	}
	seen := map[int64]bool{}
	matches := make([]localLyricsMatch, 0, len(songs))
	for _, s := range songs {
		if s.ID <= 0 || seen[s.ID] {
			continue
		}
		seen[s.ID] = true
		matches = append(matches, localLyricsMatch{
			Track:  s,
			Name:   lyricAlike(title, lyricTitleFold(s.Name)),
			Artist: localArtistsAlike(t, s),
			Diff:   lyricDurDiff(t.Duration, s.Duration),
		})
	}
	sort.SliceStable(matches, func(i, j int) bool {
		a, b := matches[i], matches[j]
		if a.Name != b.Name {
			return a.Name > b.Name
		}
		if a.Artist != b.Artist {
			return a.Artist > b.Artist
		}
		return a.Diff >= 0 && (b.Diff < 0 || a.Diff < b.Diff)
	})
	return matches, nil
}

// lyricTitleFold folds a title for matching: as localFold does, without the
// asides a title carries — the version, the remaster, who features — and
// without its punctuation.
func lyricTitleFold(s string) string {
	var b strings.Builder
	depth := 0
	for _, r := range s {
		switch r {
		case '(', '（', '[', '［', '{', '｛':
			depth++
			continue
		case ')', '）', ']', '］', '}', '｝':
			if depth > 0 {
				depth--
			}
			continue
		}
		if depth > 0 {
			continue
		}
		b.WriteRune(r)
	}
	// The rest is folded as a name is, then stripped of what is not a word.
	folded := localFold(b.String())
	var out strings.Builder
	for _, r := range folded {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			out.WriteRune(r)
		}
	}
	return out.String()
}

// lyricAlike is how alike two folded names are, from 0 to 1: their pairs of
// letters shared, over all of them, as the dice coefficient reads them.
func lyricAlike(a, b string) float32 {
	if a == "" || b == "" {
		return 0
	}
	if a == b {
		return 1
	}
	ra, rb := []rune(a), []rune(b)
	if len(ra) < 2 || len(rb) < 2 {
		return 0
	}
	pairs := make(map[[2]rune]int, len(ra))
	for i := 0; i+1 < len(ra); i++ {
		pairs[[2]rune{ra[i], ra[i+1]}]++
	}
	hit := 0
	for i := 0; i+1 < len(rb); i++ {
		k := [2]rune{rb[i], rb[i+1]}
		if pairs[k] > 0 {
			pairs[k]--
			hit++
		}
	}
	return 2 * float32(hit) / float32(len(ra)+len(rb)-2)
}

// localArtistsAlike is how alike the artists of two songs are: the best of
// their first artists, or one named in the other; -1 where either names
// none, which is not the same as names one unlike.
func localArtistsAlike(t, other netease.Track) float32 {
	xs, ys := artistFolds(t), artistFolds(other)
	if len(xs) == 0 || len(ys) == 0 {
		return -1
	}
	best := float32(0)
	for _, x := range xs {
		for _, y := range ys {
			alike := lyricAlike(x, y)
			if strings.Contains(x, y) || strings.Contains(y, x) {
				alike = max(alike, 0.8)
			}
			best = max(best, alike)
		}
	}
	return best
}

// artistFolds are the artists of t, folded.
func artistFolds(t netease.Track) []string {
	out := make([]string, 0, len(t.Artists))
	for _, ar := range t.Artists {
		if name := localFold(ar.Name); name != "" && name != localFold("未知歌手") {
			out = append(out, name)
		}
	}
	return out
}

// lyricDurDiff is how far apart two lengths run, in milliseconds, -1 where
// either is not known.
func lyricDurDiff(a, b int64) int64 {
	if a <= 0 || b <= 0 {
		return -1
	}
	if a > b {
		return a - b
	}
	return b - a
}

// autoLocalLyrics looks for NetEase's lyrics of a file of the listener's
// own that plays and has none: once its own lyrics have had time to load.
func (a *app) autoLocalLyrics() {
	t := a.pl.Current()
	if t == nil || !localOwnSong(*t) {
		return
	}
	local := *t
	time.AfterFunc(localLyricsSearchDelay, func() {
		a.post(func() { a.localLyricsLook(local, true) })
	})
}

// localLyricsLook searches for local's song, and decides what to do with
// what it finds: auto where the background asked, otherwise as the menu's
// 使用网易云音乐歌词.
func (a *app) localLyricsLook(local netease.Track, auto bool) {
	if !localOwnSong(local) {
		return
	}
	if cur := a.pl.Current(); auto && (cur == nil || !sameLocalSong(*cur, local)) {
		return
	}
	key := ownLyricsKey(local)
	if auto {
		if lines, _ := a.shownLyrics(); len(lines) > 0 {
			return
		}
		if a.hasOwnLyrics(local) || a.hasBorrowedLyrics(local) {
			return
		}
		if a.localLyrics.asked == nil {
			a.localLyrics.asked = map[string]bool{}
		}
		if a.localLyrics.asked[key] || a.borrowedLyricsDeclined(local) {
			return
		}
		a.localLyrics.asked[key] = true
	}
	go func() {
		matches, err := searchLocalLyrics(local)
		a.post(func() {
			if err != nil {
				log.Printf("net lyrics: %v", err)
				if !auto {
					a.toast = "没能连上网易云，稍后再试"
					a.redraw()
				}
				return
			}
			a.localLyricsFound(local, matches, auto)
		})
	}()
}

// localLyricsFound takes, asks about or leaves what a search found, as near
// as it is.
func (a *app) localLyricsFound(local netease.Track, matches []localLyricsMatch, auto bool) {
	if len(matches) == 0 {
		if !auto {
			a.toast = "网易云上没有找到这首歌"
			a.redraw()
		}
		return
	}
	best, tier := localLyricsPick(matches)
	if tier == localLyricsNone && !auto {
		// Asked by the menu: the nearest song is offered anyway, for the
		// listener to judge.
		best, tier = matches[0], localLyricsAsk
	}
	switch {
	case auto && tier == localLyricsTake:
		a.fetchBorrowedLyrics(local, best.Track)
	case tier == localLyricsAsk:
		a.localLyrics.ask = localLyricsQuestion{open: true, local: local, found: best.Track, diff: best.Diff, auto: auto}
		a.redraw()
	}
}

// fetchBorrowedLyrics fetches found's lyrics and keeps them as local's.
func (a *app) fetchBorrowedLyrics(local, found netease.Track) {
	go func() {
		texts, err := fetchNeteaseLyricTexts(found.ID)
		a.post(func() {
			if err != nil {
				a.toast = "没能取到网易云的歌词，稍后再试"
				a.redraw()
				return
			}
			if !a.storeBorrowedLyrics(local, found, texts) {
				a.toast = "这首歌在网易云上也没有歌词"
				a.redraw()
				return
			}
			a.toast = "已使用网易云歌词：" + found.Name + " - " + found.ArtistNames()
			a.lyricsChanged(local)
			a.redraw()
		})
	}()
}

// localLyricsYes takes the song the dialog offers.
func (a *app) localLyricsYes() {
	d := &a.localLyrics.ask
	if d.busy {
		return
	}
	d.open, d.busy = false, true
	a.fetchBorrowedLyrics(d.local, d.found)
	d.busy = false
	a.redraw()
}

// localLyricsNo puts the question away; asked in the background, the file
// is not looked for again.
func (a *app) localLyricsNo() {
	d := &a.localLyrics.ask
	d.open = false
	if d.auto {
		a.declineBorrowedLyrics(d.local)
	}
	a.redraw()
}

// netLyricsActions are the song menu's rows for a file of the listener's
// own: asking for NetEase's lyrics where none were chosen, and putting them
// away once taken.
func (a *app) netLyricsActions(t netease.Track) []menuAction {
	if !localOwnSong(t) {
		return nil
	}
	if a.hasBorrowedLyrics(t) {
		return []menuAction{{label: "移除网易云歌词", icon: iconBack, do: func() { a.dropBorrowedLyrics(t) }}}
	}
	song := t
	return []menuAction{{label: "使用网易云音乐歌词", icon: iconLyrics, do: func() { a.localLyricsLook(song, false) }}}
}

// localLyricsNote is what the dialog says under its title: the file, the
// song found, and how far apart they run.
func localLyricsNote(d *localLyricsQuestion) string {
	found := d.found.Name
	if ar := d.found.ArtistNames(); ar != "" {
		found += " - " + ar
	}
	body := fmt.Sprintf("《%s》没有歌词，网易云上找到《%s》", d.local.Name, found)
	var said []string
	if d.found.Duration > 0 {
		said = append(said, "时长 "+clock(time.Duration(d.found.Duration)*time.Millisecond))
	}
	if d.diff >= 0 && d.local.Duration > 0 {
		said = append(said, fmt.Sprintf("比本地%s %d 秒", map[bool]string{true: "短", false: "长"}[d.local.Duration > d.found.Duration], (d.diff+500)/1000))
	}
	if len(said) > 0 {
		body += "（" + strings.Join(said, "，") + "）"
	}
	return body + "。要用它的歌词吗？"
}

// localLyricsDialog asks whether to take the lyrics the search found.
func (a *app) localLyricsDialog(c *ui.Context) {
	d := &a.localLyrics.ask
	if !d.open {
		return
	}
	a.dialog(c, "local-lyrics", 0.35, &d.open, func(panel ui.Element) {
		ink := a.inkOn(false)
		panel.Width(440).TextColor(ink.text)
		a.dialogPane(panel, 26, false)
		panel.Children(func() {
			dialogHeader(c, ink, "使用网易云音乐歌词", localLyricsNote(d), func() { a.localLyricsNo() })
			dialogFooter(c, func() {
				if settingButton(c.Key("cancel"), ink, "不用", nil, false, false).Clicked() {
					a.localLyricsNo()
				}
				if primaryButton(c.Key("use"), "使用它的歌词", iconLyrics, a.pal, false).Clicked() {
					a.localLyricsYes()
				}
			})
		})
	})
}
