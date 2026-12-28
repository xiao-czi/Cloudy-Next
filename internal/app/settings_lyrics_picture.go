package app

import (
	"math"
	"runtime"
	"time"

	"github.com/egoist/mygo/ui"
)

// 歌词's picture: a screen with the three places lyrics show, as upstream:
// Now Playing's window, the line on the desktop and the one in the taskbar.
// Click a place (or a tab under it) to set that place below; the picture
// follows its settings as they change.

const lyricArtH = 344

var lyricSampleText = []string{"城市慢慢安静", "你从街角走来", lyricSampleSung + lyricSampleRest, "让路灯先唱一句", "再说晚安"}

const (
	lyricSampleSung = "把晚风"
	lyricSampleRest = "调小一点"
)

// settingsCoverBox is a small sample cover for the settings' pictures.
func settingsCoverBox(c *ui.Context, key any, size, radius float32) ui.Element {
	return ui.Box(c.Key(key)).Width(size).Height(size).Shrink(0).Radius(radius).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Clip(r, radius, func() {
			p.FillGradient(r, ui.LinearGradient{Angle: 150, From: ui.RGB(218, 215, 207), To: ui.RGB(137, 153, 117)}, 0)
			p.Fill(ui.Rect{X: r.X + r.W*0.58, Y: r.Y + r.H*0.18, W: r.W * 0.24, H: r.W * 0.24}, ui.RGBA(255, 244, 214, 0.9), 999)
			p.Fill(ui.Rect{X: r.X - r.W*0.1, Y: r.Y + r.H*0.62, W: r.W * 1.2, H: r.H * 0.6}, ui.RGBA(108, 131, 92, 0.95), 999)
			p.Fill(ui.Rect{X: r.X + r.W*0.45, Y: r.Y + r.H*0.72, W: r.W * 0.65, H: r.H * 0.45}, ui.RGBA(84, 105, 76, 0.9), 999)
		})
	})
}

// lyricsPreview is the head picture of the 歌词 page.
func (a *app) lyricsPreview(k *settingsKit) {
	c, ink := k.c, k.ink
	card := ui.Box(c.Key("lyrics-picture-card")).Margin(10, 18, 4, 0).Radius(18).
		Background(white.Alpha(0.04)).Border(0.5, ink.line)
	card.Children(func() {
		pic := ui.Box(c.Key("lyrics-picture")).Height(lyricArtH).Label("歌词示意图")
		pic.Draw(func(p *ui.Painter, r ui.Rect) {
			p.Clip(r, 18, func() {
				p.FillGradient(r, ui.LinearGradient{Angle: 180, From: ui.RGB(43, 58, 99), To: ui.RGB(169, 113, 138)}, 0)
				p.FillGradient(ui.Rect{X: r.X, Y: r.Y + r.H*0.45, W: r.W, H: r.H * 0.55},
					ui.LinearGradient{Angle: 180, From: ui.RGB(242, 164, 139).Alpha(0), To: ui.RGB(242, 164, 139)}, 0)
				// Sun and dusk hills.
				p.Fill(ui.Rect{X: r.X + r.W*0.85 - 34, Y: r.Y + 116, W: 68, H: 68}, ui.RGB(255, 224, 194), 999)
				p.Fill(ui.Rect{X: r.X - 60, Y: r.Y + 214, W: r.W * 0.62, H: 180}, ui.RGB(111, 85, 128), 110)
				p.Fill(ui.Rect{X: r.X + r.W*0.30, Y: r.Y + 252, W: r.W * 0.78, H: 180}, ui.RGB(74, 63, 107), 120)
				p.Fill(ui.Rect{X: r.X - 30, Y: r.Y + 304, W: r.W + 60, H: 130}, ui.RGB(44, 42, 78), 90)
				if runtime.GOOS == "windows" {
					barY := r.Y + r.H - 40
					p.Fill(ui.Rect{X: r.X, Y: barY, W: r.W, H: 40}, ui.RGB(31, 30, 43), 0)
					start := r.X + r.W/2 - 56
					for i, col := range []ui.Color{ui.RGB(90, 134, 216), ui.RGB(217, 213, 230), ui.RGB(226, 180, 95), ui.RGB(239, 141, 156)} {
						p.Fill(ui.Rect{X: start + float32(i)*30, Y: barY + 9, W: 22, H: 22}, col, 4)
					}
				}
			})
		})
		pic.Children(func() {
			a.lyricPicturePlaces(k)
			if runtime.GOOS == "windows" {
				ui.Text(c, time.Now().Format("15:04")).FontSize(12).TextColor(ui.RGB(217, 216, 226)).
					Absolute().Right(14).Bottom(11).PassThrough()
			}
		})
	})
}

// lyricPlaceButton is a transparent hotspot over one of the picture's three
// places, ringed as it is chosen or hovered.
func (a *app) lyricPlaceButton(k *settingsKit, key any, at int, label string) ui.Element {
	sv := &a.settingsView
	b := ui.ButtonBase(k.c.Key(key)).FocusRing(false).Background(white.Alpha(0)).Label(label).
		Radius(14).Cursor(ui.CursorPointer)
	if sv.lyricsTab == at {
		b.Border(2, white.Alpha(0.9))
	} else if b.Hovered() {
		b.Border(1.5, white.Alpha(0.38))
	}
	return b
}

func (a *app) lyricPicturePlaces(k *settingsKit) {
	c := k.c
	s := &a.settings
	sv := &a.settingsView
	accent := a.pal.accent
	windows := runtime.GOOS == "windows"

	// Now Playing's window, at the left of the picture.
	np := a.lyricPlaceButton(k, "lyric-place-now", 0, "设置播放页的歌词").Absolute().Left(28).Top(24).Width(372).Height(214)
	np.Draw(func(p *ui.Painter, r ui.Rect) {
		p.FillGradient(r, ui.LinearGradient{Angle: 150, From: ui.RGB(58, 88, 119), To: ui.RGB(36, 49, 79)}, 14)
	})
	np.Children(func() {
		ui.Column(c.Key("np-cover-col")).Absolute().Left(24).Top(46).Width(96).Gap(12).PassThrough().Children(func() {
			settingsCoverBox(c, "cover", 96, 8)
			ui.Box(c.Key("progress")).Height(3).Radius(3).Background(white.Alpha(0.3)).Children(func() {
				ui.Box(c.Key("filled")).Width(42).Height(3).Radius(3).Background(white)
			})
		})
		ui.Column(c.Key("np-lines")).Absolute().Left(146).Right(10).Top(0).Bottom(0).Justify(ui.Center).AlignItems(ui.Start).PassThrough().Children(func() {
			a.lyricPreviewLines(c)
		})
	})
	if np.Clicked() {
		sv.lyricsTab = 0
		a.redraw()
	}

	// The desktop lyric capsule, over the picture at the right.
	look := a.deskLookOf(s.DeskStyle)
	desk := a.lyricPlaceButton(k, "lyric-place-desk", 1, "设置桌面的歌词").Absolute()
	if s.DeskVertical {
		desk.Right(40).Top(28)
	} else {
		desk.Right(28).Bottom(54)
	}
	if look.pill.A > 0 {
		desk.Background(look.pill)
	}
	desk.Padding(10, 20, 10, 20).Children(func() {
		a.deskSample(c, look)
	})
	if !s.DeskLyrics {
		desk.Opacity(0.36)
	}
	if desk.Clicked() {
		sv.lyricsTab = 1
		a.redraw()
	}

	if !windows || !tbSupported {
		return
	}
	// The taskbar lyric capsule, on the strip at the bottom.
	tb := a.lyricPlaceButton(k, "lyric-place-taskbar", 2, "设置任务栏的歌词").Absolute().Bottom(4).Width(190).Height(32).
		Radius(8).Background(ui.RGB(48, 46, 66))
	if s.TaskbarLyricsSide == "right" {
		tb.Right(58)
	} else {
		tb.Left(12)
	}
	tb.Children(func() {
		ui.Row(c.Key("tb-content")).Grow(1).Padding(0, 8, 0, 6).Gap(8).AlignItems(ui.Center).PassThrough().Children(func() {
			settingsCoverBox(c, "cover", 20, 4)
			ui.Text(c, lyricSampleSung+lyricSampleRest).FontSize(13).TextColor(white).SingleLine()
		})
	})
	if !s.TaskbarLyrics {
		tb.Opacity(0.36)
	}
	if tb.Clicked() {
		sv.lyricsTab = 2
		a.redraw()
	}
	_ = accent
}

// lyricPreviewLines draws the sample lines as Now Playing has them set: size,
// whole-line light, glow, blur and the perspective arc with its tilt.
func (a *app) lyricPreviewLines(c *ui.Context) {
	s := &a.settings
	size := float32(19)
	if s.LyricScale > 0 {
		size *= float32(s.LyricScale)
	}
	size = max(11, min(size, 30))
	tilt := float32(0)
	if s.LyricPerspective {
		tilt = min(float32(2*clamp01(float32(s.LyricTilt))), 1.2)
	}
	radius := size * 5
	arc := func(el ui.Element, i int) {
		if tilt <= 0 {
			return
		}
		dy := float32(i-2) * size * 1.3
		if math.Abs(float64(dy)) >= float64(radius) {
			return
		}
		dx := float32(math.Sqrt(float64(radius*radius - dy*dy)))
		angle := float32(math.Atan2(float64(dy), float64(dx))) * float32(180/math.Pi) * 0.45
		el.Rotate(angle*tilt).Translate(-(radius-dx)*tilt, 0)
	}
	col := ui.Column(c.Key("preview-lines")).Gap(size * 0.42).AlignItems(ui.Start).Justify(ui.Center).PassThrough()
	col.Children(func() {
		for i, text := range lyricSampleText {
			d := float32(math.Abs(float64(i - 2)))
			if d == 0 {
				rest := white
				if !s.NpWholeLines {
					rest = white.Alpha(0.5)
				}
				line := ui.Box(c.Key("line-now")).PassThrough()
				line.Children(func() {
					if s.NpLight {
						glow := float32(0.35 + 0.65*s.GlowLevel)
						ui.Text(c, text).FontSize(size).FontWeight(700).TextColor(white.Alpha(0.9 * glow)).
							SingleLine().Absolute().Left(0).Top(0).Blur(size * 0.3).PassThrough()
					}
					ui.Row(c.Key("words")).PassThrough().Children(func() {
						ui.Text(c, lyricSampleSung).FontSize(size).FontWeight(700).TextColor(white).SingleLine().PassThrough()
						ui.Text(c, lyricSampleRest).FontSize(size).FontWeight(700).TextColor(rest).SingleLine().PassThrough()
					})
				})
				continue
			}
			line := ui.Text(c, text).FontSize(size * 0.72).FontWeight(500).
				TextColor(white.Alpha(0.9 - 0.24*d)).SingleLine().PassThrough()
			if s.LyricBlur || s.LyricPerspective {
				line.Blur(d * float32(0.3+1.6*s.LyricBlurLevel))
			}
			arc(line, i)
		}
	})
}

// deskSample shows the desktop lyric capsule in the picture as it is set:
// style, size, whole-line light and vertical layout.
func (a *app) deskSample(c *ui.Context, look deskLook) {
	s := &a.settings
	size := float32(21)
	if s.DeskScale > 0 {
		size *= float32(s.DeskScale)
	}
	size = max(11, min(size, 28))
	rest := look.unsung
	if !s.DeskWords {
		rest = look.sung
	}
	if s.DeskVertical {
		size *= 0.86
		ui.Column(c.Key("desk-sample")).Padding(14, 11, 14, 11).AlignItems(ui.Center).PassThrough().Children(func() {
			i := 0
			for _, r := range lyricSampleSung + lyricSampleRest {
				col := look.sung
				if i >= len([]rune(lyricSampleSung)) {
					col = rest
				}
				ui.Text(c, string(r)).FontSize(size).FontWeight(700).TextColor(col).SingleLine().PassThrough()
				i++
			}
		})
		return
	}
	ui.Column(c.Key("desk-sample")).Gap(2).AlignItems(ui.Center).PassThrough().Children(func() {
		ui.Row(c.Key("words")).PassThrough().Children(func() {
			ui.Text(c, lyricSampleSung).FontSize(size).FontWeight(700).TextColor(look.sung).SingleLine().PassThrough()
			ui.Text(c, lyricSampleRest).FontSize(size).FontWeight(700).TextColor(rest).SingleLine().PassThrough()
		})
		if s.DeskTrans {
			ui.Text(c, "Turn the evening wind down").FontSize(12).FontWeight(500).TextColor(look.second).SingleLine().PassThrough()
		}
	})
}
