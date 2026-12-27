package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// 无逐字歌词时仍填充 is forced off and gone from the settings (the user,
// 2026-12-26): a line with no word times lights whole, whatever the fill.
func TestNoWordsFillForcedOff(t *testing.T) {
	for _, karaoke := range []bool{true, false} {
		for _, whole := range []bool{true, false} {
			a := &app{settings: settings{LyricKaraoke: karaoke, NpWholeLines: whole}, glowColor: white}
			a.pal.accent = ui.Hex("#e8423f")
			if a.noWordsFill() {
				t.Errorf("karaoke=%v whole=%v: noWordsFill is on", karaoke, whole)
			}
		}
	}
}

// The fill sets its letters in a run of runs, one to those lit alike: the line
// must lay out as it did when every letter had a run of its own, or the light
// would drift from the letters under it (the user, 2026-12-13).
func TestKaraokeLineSetsLettersAsOneRun(t *testing.T) {
	a := &app{settings: settings{LyricKaraoke: true}, glowColor: white}
	a.pal.accent = ui.Hex("#e8423f")
	st := linesStyle{size: 18, weight: 600, lineHeight: 1.4}
	ink := lyricInk(a, st)
	for _, text := range []string{
		"君の名前を呼ぶたびに 夜が少しだけ長くなる",
		"You know that I hate to admit it",
	} {
		var merged, letters, mh, lh float32
		tt := ui.NewTester(func(c *ui.Context) {
			c.Root().Background(ui.Hex("#101014"))
			col := ui.Column(c).Width(700).AlignItems(ui.Start).Padding(5, 12)
			col.Children(func() {
				m := ui.Box(c.Key("m"))
				m.Children(func() { a.karaokeText(c, text, 100, 50, ink) })
				l := ui.Box(c.Key("l"))
				l.Children(func() {
					run := ui.RichText(c.Key("run")).FontSize(ink.size).FontWeight(ink.weight).
						LineHeight(ink.lineHeight).LetterSpacing(ink.spacing)
					run.Children(func() {
						for ri, ch := range []rune(text) {
							ui.Text(c.Key(ri), string(ch)).TextColor(ink.lit)
						}
					})
				})
				b, lb := m.LayoutBounds(), l.LayoutBounds()
				merged, mh, letters, lh = b.W, b.H, lb.W, lb.H
			})
		}, 800, 600)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		if mh != lh {
			t.Fatalf("%q: the fill stands %v tall, its letters %v", text, mh, lh)
		}
		if d := merged - letters; d > 0.5 || d < -0.5 {
			t.Fatalf("%q: the fill runs %v wide, its letters %v: %v apart", text, merged, letters, d)
		}
	}
}
