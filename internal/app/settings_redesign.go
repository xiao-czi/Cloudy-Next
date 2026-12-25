package app

import (
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
)

// transitionLabel is the words of the current song transition.
func (a *app) transitionLabel() string {
	if !a.settings.Crossfade {
		return "关闭"
	}
	if a.settings.Transition == "smart" {
		return "智能混音"
	}
	return "淡入淡出"
}

// playbackHero is the strip at the head of the 播放 page: one glance at
// sound quality, volume balance, effects, song transition and output, with
// the waveform drawn across it as upstream 1.5.5 does.
func (a *app) playbackHero(k *settingsKit) {
	c, ink := k.c, k.ink
	s := &a.settings
	accent := a.pal.accent
	quality := qualityLevels[2].label
	for _, q := range qualityLevels {
		if q.level == s.Quality {
			quality = q.label
		}
	}
	output := "系统默认"
	for _, o := range a.outputs() {
		if o.ID == s.OutputDevice {
			output = o.Name
		}
	}
	onOff := func(on bool) string {
		if on {
			return "开"
		}
		return "关"
	}
	cols := []struct{ label, value string }{
		{"音质", quality},
		{"音量均衡", onOff(s.Normalize)},
		{"音效", onOff(s.Effects.On)},
		{"歌曲过渡", a.transitionLabel()},
		{"输出设备", output},
	}
	box := ui.Box(c.Key("playback-hero")).Height(156).Radius(18).Margin(18, 0, 0, 0).
		Background(white.Alpha(0.055)).Border(0.5, ink.line).Label("播放设置总览")
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		// A red waveform across the top: stepped line, bars and a smooth
		// tail, the same musical line for every setting.
		wave := accent.Alpha(0.82)
		dim := accent.Alpha(0.45)
		x0, x1 := r.X+26, r.X+r.W-26
		span := x1 - x0
		cy := r.Y + 44
		var pts [][2]float32
		for i := 0; i <= 34; i++ {
			t := float32(i) / 34
			x := x0 + span*0.32*t
			var y float32
			switch {
			case t < 0.28:
				y = -float32(math.Mod(float64(t)*9, 2))*9 + 10
			case t < 0.56:
				y = float32(math.Sin(float64(t)*math.Pi*4)) * 20
			default:
				y = -float32(math.Mod(float64(t)*7, 2))*8 + 8
			}
			pts = append(pts, [2]float32{x, cy + y})
		}
		p.StrokePolyline(pts, 2.2, wave)
		// Equalizer bars around the middle.
		bx := x0 + span*0.43
		for i, h := range []float32{12, 22, 34, 18, 28, 40, 16, 26, 12, 20} {
			x := bx + float32(i)*7
			if x > x0+span*0.65 {
				break
			}
			p.Line(x, cy-h/2, x, cy+h/2, 4, wave)
		}
		// Smooth tail with two crossings.
		var tail [][2]float32
		for i := 0; i <= 40; i++ {
			t := float32(i) / 40
			x := x0 + span*(0.66+0.24*t)
			y := cy - float32(math.Sin(float64(t)*math.Pi*2.2))*17
			tail = append(tail, [2]float32{x, y})
		}
		p.StrokePolyline(tail, 2.2, wave)
		// Speaker at the right end.
		sx := x0 + span*0.94
		p.Stroke(ui.Rect{X: sx, Y: cy - 10, W: 12, H: 20}, wave, 2, 2)
		p.Line(sx+17, cy-12, sx+27, cy-20, 2.2, dim)
		p.Line(sx+17, cy, sx+30, cy, 2.2, dim)
		p.Line(sx+17, cy+12, sx+27, cy+20, 2.2, dim)
	})
	box.Children(func() {
		ui.Row(c.Key("hero-cols")).Height(156).Padding(72, 12, 10, 12).Gap(4).AlignItems(ui.Start).Children(func() {
			for i, col := range cols {
				i := i
				on := i == a.settingsView.soundTab
				b := ui.ButtonBase(c.Key(i)).Grow(1).Basis(0).MinWidth(0).Height(68).Radius(10).
					FocusRing(false).Label(col.label+"，"+col.value).Selected(on).
					Background(white.Alpha(0)).Padding(4, 2, 4, 2)
				if on {
					b.Background(white.Alpha(0.07))
				}
				if b.Clicked() {
					a.settingsView.soundTab = i
					a.redraw()
				}
				b.Children(func() {
					ui.Column(c.Key("col")).Grow(1).Basis(0).MinWidth(0).Gap(4).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
						color := ink.muted
						if on {
							color = accent
						}
						ui.Text(c, col.label).FontSize(12).TextColor(color).TextAlign(ui.Center).SingleLine()
						ui.Text(c, col.value).FontSize(14).FontWeight(700).TextColor(ink.text).TextAlign(ui.Center).SingleLine()
					})
				})
			}
		})
	})
}

// qualityLadder is the six-or-more steps of NetEase quality as a row of
// rising blocks, the current one lit: the same picture as upstream 1.5.5.
func (a *app) qualityLadder(k *settingsKit) {
	c, ink := k.c, k.ink
	s := &a.settings
	accent := a.pal.accent
	chosen := 2
	for i, q := range qualityLevels {
		if q.level == s.Quality {
			chosen = i
		}
	}
	n := len(qualityLevels)
	ui.Column(c.Key("quality-ladder")).Padding(6, 12, 10, 12).Children(func() {
		ui.Row(c.Key("steps")).Height(150).Gap(6).AlignItems(ui.End).Children(func() {
			for i, q := range qualityLevels {
				i, q := i, q
				on := i == chosen
				tag := ""
				if why := a.levelLocked(q.level); why != "" {
					if strings.Contains(why, "SVIP") {
						tag = "黑胶 SVIP"
					} else {
						tag = "黑胶 VIP"
					}
				}
				name := qualityShort(q.label)
				rate := ""
				if open := strings.Index(q.label, "（"); open > 0 {
					rate = strings.Trim(q.label[open:], "（）")
				}
				h := float32(56)
				if n > 1 {
					h = 22 + 46*float32(math.Pow(float64(i)/float64(n-1), 0.85))
				}
				bar := white.Alpha(0.13)
				if on {
					bar = accent
				} else if i < chosen {
					bar = bar.Mix(accent, 0.42)
				}
				b := ui.ButtonBase(c.Key("step-" + q.level)).Grow(1).Basis(0).MinWidth(0).Height(146).
					Radius(10).FocusRing(false).Label("播放音质：" + q.label).Selected(on).
					Background(white.Alpha(0))
				b.Children(func() {
					ui.Column(c.Key("col")).Grow(1).Basis(0).MinWidth(0).Justify(ui.End).AlignItems(ui.Stretch).Children(func() {
						if tag != "" {
							ui.Text(c, tag).FontSize(10).TextColor(ink.muted).TextAlign(ui.Center).SingleLine().Margin(0, 0, 3, 0)
						}
						ui.Box(c.Key("bar")).Height(h).Radius(8).Background(bar)
						weight := 500
						if on {
							weight = 700
						}
						ui.Text(c, name).FontSize(12.5).FontWeight(weight).TextColor(ink.text).
							TextAlign(ui.Center).SingleLine().Margin(5, 0, 0, 0)
						if rate != "" {
							ui.Text(c, rate).FontSize(10.5).TextColor(ink.muted).TextAlign(ui.Center).SingleLine()
						}
					})
				})
				if b.Clicked() {
					if why := a.levelLocked(q.level); why != "" {
						a.toast = why
					} else {
						a.setQuality(q.level)
					}
				}
			}
		})
	})
}

// transitionCards chooses how one song goes into the next.
func (a *app) transitionCards(k *settingsKit) {
	s := &a.settings
	c, ink, accent := k.c, k.ink, a.pal.accent
	chosen := 0
	if s.Crossfade {
		chosen = 1
		if s.Transition == "smart" {
			chosen = 2
		}
	}
	labels := []string{"关闭", "淡入淡出", "智能混音"}
	descs := []string{"一首播完再播下一首", "两首歌交叠，前一首渐渐变轻、后一首渐渐响起", "按节拍把两首歌更长的重叠在一起，过渡更自然"}
	ui.Column(c.Key("transition-cards")).Padding(14, 16, 12, 16).Gap(8).Children(func() {
		ui.Row(c.Key("cards")).Gap(12).AlignItems(ui.Stretch).Children(func() {
			for i := range labels {
				i := i
				on := i == chosen
				b := ui.ButtonBase(c.Key(i)).Grow(1).Basis(0).MinWidth(0).Height(92).Radius(14).
					FocusRing(false).Label(labels[i]).Selected(on).Background(white.Alpha(0.04)).Border(1, ink.line)
				if b.Hovered() && !on {
					b.Background(white.Alpha(0.08))
				}
				ring := accent.Alpha(0)
				if on {
					ring = accent
				}
				b.Draw(func(p *ui.Painter, r ui.Rect) {
					col := ink.muted
					if on {
						col = accent
					}
					if ring.A > 0 {
						p.Stroke(ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}, ring, 13, 2)
					}
					x0, x1 := r.X+r.W*0.14, r.X+r.W*0.86
					top, bot := r.Y+18, r.Y+56
					mid := (top + bot) / 2
					switch i {
					case 0:
						// Two separate plateaus.
						split := (x0 + x1) / 2
						for _, seg := range [][4]float32{{x0, top, split - 4, top}, {x0, top, x0, bot}, {x0, bot, split - 4, bot}, {split + 4, top, x1, top}, {split + 4, top, split + 4, bot}, {split + 4, bot, x1, bot}} {
							p.Line(seg[0], seg[1], seg[2], seg[3], 2.2, col)
						}
					case 1:
						// Two curves crossing.
						var aPts, bPts [][2]float32
						for j := 0; j <= 24; j++ {
							t := float32(j) / 24
							x := x0 + (x1-x0)*t
							ease := t * t * (3 - 2*t)
							aPts = append(aPts, [2]float32{x, bot - (bot-top)*ease})
							bPts = append(bPts, [2]float32{x, top + (bot-top)*ease})
						}
						p.StrokePolyline(aPts, 2.2, col)
						p.StrokePolyline(bPts, 2.2, col)
					case 2:
						// Short beat bars under a crossing line.
						for j := 0; j < 4; j++ {
							x := x0 + float32(j)*7
							p.Line(x, bot-10, x, bot, 2.2, col)
							xr := x1 - float32(j)*7
							p.Line(xr, bot-10, xr, bot, 2.2, col)
						}
						var aPts, bPts [][2]float32
						for j := 0; j <= 24; j++ {
							t := float32(j) / 24
							x := x0 + (x1-x0)*t
							ease := t * t * (3 - 2*t)
							aPts = append(aPts, [2]float32{x, bot - 14 - (bot-top-14)*ease})
							bPts = append(bPts, [2]float32{x, top + 2 + (bot-top-14)*ease})
						}
						p.StrokePolyline(aPts, 2.2, col)
						p.StrokePolyline(bPts, 2.2, col)
					}
					_ = mid
					words := labels[i]
					_ = words
				})
				b.Children(func() {
					ui.Box(c).Height(98)
				})
				if b.Clicked() {
					switch i {
					case 0:
						s.Crossfade, s.Transition = false, ""
					case 1:
						s.Crossfade, s.Transition = true, "fade"
						if s.CrossfadeSec <= 0 {
							s.CrossfadeSec = 3
						}
					case 2:
						s.Crossfade, s.Transition = true, "smart"
						if s.CrossfadeSec <= 0 || s.CrossfadeSec == 3 {
							s.CrossfadeSec = 6
						}
					}
					a.changed()
				}
				// Label in a second row so the diagram above stays clear.
				_ = descs
			}
		})
		ui.Row(c.Key("labels")).Gap(12).Children(func() {
			for i := range labels {
				color, weight := ink.muted, 500
				if i == chosen {
					color, weight = ink.text, 700
				}
				ui.Text(c, labels[i]).FontSize(12.5).FontWeight(weight).TextColor(color).TextAlign(ui.Center).Grow(1).Basis(0).MinWidth(0)
			}
		})
	})
}

// normalizeWaves shows the four listening profiles that volume balance
// evens out, as moving-looking accent bar clusters.
func (a *app) normalizeWaves(k *settingsKit) {
	c, ink := k.c, k.ink
	accent := a.pal.accent
	if !a.settings.Normalize {
		accent = ink.muted
	}
	labels := []string{"民谣", "摇滚", "钢琴", "电子"}
	ui.Column(c.Key("normalize-waves")).Padding(12, 16, 12, 16).Gap(10).Children(func() {
		ui.Row(c.Key("waves")).Gap(10).AlignItems(ui.Center).Children(func() {
			for i := range labels {
				ui.Box(c.Key(i)).Grow(1).Basis(0).MinWidth(0).Height(52).Draw(func(p *ui.Painter, r ui.Rect) {
					n := 11
					cx := r.X + r.W/2
					for j := 0; j < n; j++ {
						h := float32(10 + 34*math.Abs(math.Sin(float64(j+i*3)*0.9)))
						x := cx + (float32(j)-float32(n-1)/2)*6
						p.Line(x, r.Y+r.H/2-h/2, x, r.Y+r.H/2+h/2, 3, accent.Alpha(0.85))
					}
				})
			}
		})
		ui.Row(c.Key("names")).Gap(10).Children(func() {
			for _, l := range labels {
				ui.Text(c, l).FontSize(12).TextColor(ink.muted).TextAlign(ui.Center).Grow(1).Basis(0).MinWidth(0)
			}
		})
	})
}

// lyricsPreview is the head picture of the 歌词 page: desktop lyrics over a
// dusk gradient with a few color swatches, in the style of 1.5.5.
func (a *app) lyricsPreview(k *settingsKit) {
	c, ink := k.c, k.ink
	s := &a.settings
	accent := a.pal.accent
	box := ui.Box(c.Key("lyrics-preview")).Height(176).Radius(18).Margin(18, 0, 0, 0).Label("歌词预览")
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Clip(r, 18, func() {
			top := ui.RGB(52, 92, 170)
			bot := ui.RGB(112, 96, 182)
			p.FillGradient(r, ui.LinearGradient{Angle: 180, From: top, To: bot}, 18)
			// Sun and hills on the right.
			sun := ui.Rect{X: r.X + r.W*0.78, Y: r.Y + 34, W: 44, H: 44}
			p.Fill(sun, ui.RGBA(255, 232, 196, 0.9), 22)
			hill := ui.Rect{X: r.X + r.W*0.42, Y: r.Y + 96, W: r.W * 0.68, H: 130}
			p.Fill(hill, ui.RGBA(37, 45, 94, 0.55), 80)
			p.Fill(ui.Rect{X: r.X + r.W*0.60, Y: r.Y + 122, W: r.W * 0.46, H: 100}, ui.RGBA(27, 33, 72, 0.55), 60)
			// The lyric capsule on the left, as desktop lyrics show it.
			capsule := ui.Rect{X: r.X + 26, Y: r.Y + 22, W: r.W * 0.38, H: 96}
			p.FillGradient(capsule, ui.LinearGradient{Angle: 160, From: ui.RGBA(26, 58, 110, 0.88), To: ui.RGBA(61, 82, 138, 0.88)}, 14)
			p.Stroke(capsule, ui.RGBA(255, 255, 255, 0.35), 14, 1)
			// Cover square.
			cover := ui.Rect{X: capsule.X + 14, Y: capsule.Y + 16, W: 42, H: 42}
			p.Fill(cover, ui.RGBA(214, 210, 198, 0.95), 8)
			p.Fill(ui.Rect{X: cover.X, Y: cover.Y + 24, W: cover.W, H: 18}, ui.RGB(148, 158, 116).Alpha(0.9), 6)
			// Small desktop words and progress hairline.
			p.Fill(ui.Rect{X: capsule.X + 68, Y: capsule.Y + 22, W: 112, H: 7}, ui.RGBA(255, 255, 255, 0.22), 3)
			p.Fill(ui.Rect{X: capsule.X + 68, Y: capsule.Y + 38, W: 146, H: 10}, ui.RGBA(255, 255, 255, 0.85), 4)
			p.Fill(ui.Rect{X: capsule.X + 68, Y: capsule.Y + 58, W: 92, H: 6}, ui.RGBA(255, 255, 255, 0.3), 3)
			p.Fill(ui.Rect{X: capsule.X + 16, Y: capsule.Y + 78, W: capsule.W - 32, H: 2}, ui.RGBA(255, 255, 255, 0.25), 1)
			p.Fill(ui.Rect{X: capsule.X + 16, Y: capsule.Y + 78, W: (capsule.W - 32) * 0.35, H: 2}, ui.RGBA(255, 255, 255, 0.9), 1)
			// Floating lyric on the right.
			p.Fill(ui.Rect{X: r.X + r.W*0.67, Y: r.Y + 102, W: 156, H: 34}, ui.RGBA(22, 27, 58, 0.42), 10)
			_ = accent
		})
	})
	box.Children(func() {
		ui.Row(c.Key("lyrics-preview-foot")).Height(176).Padding(28, 146, 18, 12).Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Grow(1)
			swatches := []ui.Color{ui.RGB(113, 150, 235), ui.RGB(190, 202, 244), ui.RGB(240, 206, 125), ui.RGB(232, 148, 172)}
			if s.DeskColor != "" {
				if c0, ok := parseHexColor(s.DeskColor); ok {
					swatches[0] = c0
				}
			}
			for i, col := range swatches {
				ui.Box(c.Key(i)).Size(14, 14).Radius(4).Background(col)
			}
			ui.Text(c, "歌词预览").FontSize(11.5).TextColor(white.Alpha(0.75))
			_ = ink
		})
	})
}

// parseHexColor reads a #rrggbb color from settings.
func parseHexColor(s string) (ui.Color, bool) {
	if len(s) == 7 && s[0] == '#' {
		return ui.Hex(s), true
	}
	return ui.Color{}, false
}

// systemDemo is the little picture at the head of the 系统 page: a window
// with its close button, a system media card, the tray icon and the clock.
func (a *app) systemDemo(k *settingsKit) {
	c, ink := k.c, k.ink
	box := ui.Box(c.Key("system-demo")).Height(176).Radius(18).Margin(18, 0, 0, 0).Label("窗口与系统媒体示意")
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Clip(r, 18, func() {
			p.FillGradient(r, ui.LinearGradient{Angle: 140, From: ui.RGB(38, 116, 126), To: ui.RGB(150, 190, 178)}, 18)
			// Hills in the background.
			p.Fill(ui.Rect{X: r.X + r.W*0.45, Y: r.Y + 104, W: r.W * 0.65, H: 120}, ui.RGBA(122, 166, 160, 0.45), 70)
			// Mini window.
			win := ui.Rect{X: r.X + 48, Y: r.Y + 28, W: r.W * 0.36, H: 128}
			p.Fill(win, ui.RGBA(28, 28, 34, 0.94), 12)
			p.Stroke(win, ui.RGBA(255, 255, 255, 0.12), 12, 1)
			p.Fill(ui.Rect{X: win.X + 14, Y: win.Y + 12, W: 46, H: 7}, ui.RGBA(255, 255, 255, 0.7), 3)
			// The close button in the corner.
			closeB := ui.Rect{X: win.X + win.W - 34, Y: win.Y + 8, W: 26, H: 20}
			p.Fill(closeB, ui.RGB(225, 67, 67), 5)
			p.Line(closeB.X+9, closeB.Y+6, closeB.X+17, closeB.Y+14, 1.8, white)
			p.Line(closeB.X+17, closeB.Y+6, closeB.X+9, closeB.Y+14, 1.8, white)
			// Three cover tiles.
			tileCols := []ui.Color{ui.RGB(47, 87, 76), ui.RGB(59, 99, 138), ui.RGB(182, 136, 63)}
			for i, col := range tileCols {
				p.Fill(ui.Rect{X: win.X + 14 + float32(i)*66, Y: win.Y + 30, W: 58, H: 48}, col, 4)
			}
			p.Fill(ui.Rect{X: win.X + 14, Y: win.Y + 88, W: win.W - 28, H: 26}, ui.RGBA(255, 255, 255, 0.08), 7)
			p.Fill(ui.Rect{X: win.X + 22, Y: win.Y + 96, W: 34, H: 10}, ui.RGBA(255, 255, 255, 0.55), 3)
			// System media card.
			card := ui.Rect{X: r.X + r.W*0.58, Y: r.Y + 94, W: r.W * 0.30, H: 56}
			p.Fill(card, ui.RGBA(20, 22, 30, 0.78), 12)
			p.Stroke(card, ui.RGBA(255, 255, 255, 0.1), 12, 1)
			p.Fill(ui.Rect{X: card.X + 10, Y: card.Y + 10, W: 32, H: 32}, ui.RGB(184, 190, 170), 5)
			p.Fill(ui.Rect{X: card.X + 52, Y: card.Y + 16, W: 76, H: 8}, ui.RGBA(255, 255, 255, 0.75), 3)
			p.Fill(ui.Rect{X: card.X + 52, Y: card.Y + 30, W: 54, H: 5}, ui.RGBA(255, 255, 255, 0.35), 2)
		})
	})
	box.Children(func() {
		ui.Box(c).Height(176)
	})
	_ = ink
}
