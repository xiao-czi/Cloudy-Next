package app

import (
	"math"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

// lookPage is what the window in 外观's picture shows: some playlists.
var lookPage = []struct{ name, from, to string }{
	{"晨间通勤", "#d98e73", "#7b4a69"}, {"雨天书店", "#6c93b8", "#2f4a72"},
	{"深夜电台", "#7b6ac2", "#2e2759"}, {"周末厨房", "#d9b466", "#8a5a34"},
}

// lookPicture is 外观's picture: the whole window in small, as the theme,
// accent, material and bar settings under it have it. It follows the material
// choices live: 纯色 keeps the neutral window and solid bar; 封面色 tints the
// main pane and sidebar with the cover and gives the bar its frosted or
// liquid glass; the custom switches and the global glass follow too.
func (a *app) lookPicture(k *settingsKit) {
	s := &a.settings
	c, dark := k.c, a.pal.dark
	accent, tint := a.pal.accent, a.thumbTint()
	base, sideFlat := ui.RGB(251, 250, 252), ui.RGB(240, 239, 243)
	if dark {
		base, sideFlat = ui.RGB(23, 22, 26), ui.RGB(32, 31, 36)
	}
	mainBg, sideBg := base, sideFlat
	if s.mainGlass() {
		mainBg = base.Mix(tint, 0.28)
	}
	if s.sidebarGlass() {
		sideBg = sideFlat.Mix(tint, 0.36)
	}
	if s.GlobalGlass {
		mainBg = base.Mix(tint, 0.34)
		sideBg = sideFlat.Mix(tint, 0.24)
	}
	inkCol := ui.RGB(29, 29, 31)
	lightInk := ui.RGB(245, 245, 247)
	if dark {
		inkCol = lightInk
	}
	muted := inkCol.Alpha(0.56)
	glass := s.playerGlass()

	box := ui.Box(c.Key("look-picture")).Margin(10, 18, 4, 18).Height(306).Radius(22).Label("窗口示意图")
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Clip(r, 22, func() {
			if dark {
				p.FillGradient(r, ui.LinearGradient{Angle: 150, From: ui.RGB(58, 57, 66), To: ui.RGB(38, 37, 43)}, 0)
			} else {
				p.FillGradient(r, ui.LinearGradient{Angle: 150, From: ui.RGB(214, 211, 222), To: ui.RGB(233, 231, 238)}, 0)
			}
			if s.GlobalGlass {
				// The cover's colors, clear, as global glass has to show.
				p.Fill(ui.Rect{X: r.X + r.W*0.06, Y: r.Y + r.H*0.02, W: r.W * 0.6, H: r.H * 0.8}, tint.Mix(white, 0.25).Alpha(0.34), 999)
				p.Fill(ui.Rect{X: r.X + r.W*0.63, Y: r.Y + r.H*0.04, W: r.W * 0.4, H: r.H * 0.72}, tint.Mix(ui.RGB(106, 79, 176), 0.5).Alpha(0.32), 999)
			}
		})
	})
	box.Children(func() {
		win := ui.Box(c.Key("look-window")).Absolute().Left(36).Right(36).Top(22).Bottom(22).Radius(14).TextColor(inkCol)
		win.Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(r, mainBg, 14)
			if s.mainGlass() {
				// A soft light where the cover's tint catches the top.
				p.FillGradient(r, ui.LinearGradient{Angle: 150, From: tint.Mix(mainBg, 0.2).Alpha(0.5), To: mainBg.Alpha(0)}, 14)
			}
			if s.GlobalGlass {
				p.Fill(ui.Rect{X: r.X + 170, Y: r.Y - 40, W: r.W * 0.5, H: r.H * 0.9}, tint.Mix(ui.RGB(106, 79, 176), 0.55).Alpha(0.28), 999)
			}
			p.Stroke(r, inkCol.Alpha(0.08), 14, 1)
		})
		win.Children(func() {
			side := ui.Column(c.Key("look-side")).Absolute().Left(0).Top(0).Bottom(0).Width(132).
				Padding(14, 8, 14, 8).Gap(2).Radius(14, 0, 0, 14).Background(sideBg).Draw(func(p *ui.Painter, r ui.Rect) {
				if s.sidebarGlass() {
					p.FillGradient(r, ui.LinearGradient{Angle: 170, From: tint.Alpha(0.22), To: ui.RGBA(0, 0, 0, 0)}, 14)
				}
			})
			side.Children(func() {
				for i, name := range []string{"为你推荐", "私人 FM", "排行榜", "播客", "最近播放"} {
					row := ui.Row(c.Key("look-nav-"+strconv.Itoa(i))).Padding(5, 8, 5, 8).Gap(7).Radius(8).AlignItems(ui.Center)
					fg, dot, weight := inkCol, muted, 400
					if i == 0 {
						fg, dot, weight = accent, accent, 600
						row.Background(accent.Alpha(0.16))
					}
					row.Children(func() {
						ui.Box(c).Size(8, 8).Radius(3).Shrink(0).Background(dot)
						ui.Text(c, name).FontSize(12).FontWeight(weight).TextColor(fg).SingleLine().Shrink(1).MinWidth(0)
					})
				}
			})
			main := ui.Column(c.Key("look-main")).Absolute().Left(150).Right(16).Top(14).Gap(8)
			main.Children(func() {
				ui.Text(c, "为你推荐").FontSize(18).FontWeight(700).TextColor(inkCol).SingleLine()
				ui.Row(c.Key("look-cards")).Gap(10).Children(func() {
					for i, l := range lookPage {
						i, l := i, l
						col := ui.Column(c.Key("look-card-" + strconv.Itoa(i))).Grow(1).Basis(0).MinWidth(0).Gap(4)
						col.Children(func() {
							ui.Box(c.Key("art")).Height(82).Radius(8).Draw(func(p *ui.Painter, r ui.Rect) {
								p.FillGradient(r, ui.LinearGradient{Angle: 140, From: ui.Hex(l.from), To: ui.Hex(l.to)}, 8)
								if glass {
									// Glass catches a little light on the cards too.
									p.Fill(ui.Rect{X: r.X + r.W*0.1, Y: r.Y + r.H*0.08, W: r.W * 0.5, H: r.H * 0.35}, white.Alpha(0.1), 999)
								}
							})
							ui.Text(c, l.name).FontSize(12).TextColor(inkCol).SingleLine()
						})
					}
				})
			})
			bar := ui.Row(c.Key("look-bar")).Absolute().Gap(10).AlignItems(ui.Center)
			round := float32(999)
			if s.BarDocked {
				round = 0
				bar.Left(132).Right(0).Bottom(0).Height(50).Padding(0, 14, 0, 12).Radius(0, 0, 14, 0)
			} else {
				bar.Left(146).Right(14).Bottom(12).Height(46).Padding(0, 12, 0, 7).Radius(999)
			}
			barBgDark, barBgLight := ui.RGB(43, 42, 48), ui.RGB(255, 255, 255)
			switch {
			case glass && !s.BarFrost && round > 0:
				// The liquid glass the bar is made of.
				bar.Material(a.floatGlass(dark)).Border(1, white.Alpha(0.18))
			case glass:
				bg := barBgDark
				if !dark {
					bg = barBgLight
				}
				bar.Background(bg.Alpha(0.72)).Border(1, inkCol.Alpha(0.1))
			default:
				bg := barBgDark
				if !dark {
					bg = barBgLight
				}
				bar.Background(bg)
			}
			bar.Children(func() {
				settingsCoverBox(c, "disc", 32, 999)
				ui.Column(c.Key("look-track")).Grow(1).Shrink(1).MinWidth(0).Gap(3).Children(func() {
					ui.Text(c, "Galway Girl").FontSize(12).FontWeight(600).TextColor(inkCol).SingleLine()
					ui.Box(c.Key("progress")).Height(3).Draw(func(p *ui.Painter, r ui.Rect) {
						p.Fill(r, inkCol.Alpha(0.2), 1.5)
						p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * 0.44, H: r.H}, accent, 1.5)
					})
				})
				ui.Icon(c, iconPrev).Size(15, 15).Shrink(0).TextColor(inkCol)
				playCol := accent
				playInk := white
				if accent == white {
					playInk = ui.RGB(20, 20, 24)
				}
				ui.Box(c.Key("play")).Size(28, 28).Radius(999).Center().Shrink(0).Background(playCol).Children(func() {
					ui.Icon(c, iconPause).Size(13, 13).TextColor(playInk)
				})
				ui.Icon(c, iconNext).Size(15, 15).Shrink(0).TextColor(inkCol)
			})
		})
	})
}

// homePicture is 首页与侧栏's picture and the tabs under it: 侧栏, 台历 and
// 首页模块, each showing its own manager in place.
func (a *app) homePictureLegacy(k *settingsKit) {
	s := &a.settings
	c, ink := k.c, k.ink
	card := ui.Box(c.Key("home-card")).Margin(10, 18, 4, 18).Radius(18).
		Background(white.Alpha(0.04)).Border(0.5, ink.line)
	card.Children(func() {
		ui.Box(c.Key("home-picture")).Height(226).Draw(func(p *ui.Painter, r ui.Rect) {
			p.Clip(r, 18, func() {
				dark := a.pal.dark
				tint := a.thumbTint()
				from, to := ui.RGB(56, 50, 46), ui.RGB(36, 31, 29)
				if !dark {
					from, to = ui.RGB(226, 205, 179), ui.RGB(176, 143, 111)
				}
				// The material under 外观 follows into this picture: 纯色 keeps
				// the neutral stage, 封面色 and the glass settings tint it with
				// the cover's colors and catch light on the glass.
				if s.GlobalGlass {
					from, to = from.Mix(tint, 0.45), to.Mix(tint, 0.32)
				} else if s.mainGlass() || s.sidebarGlass() {
					from, to = from.Mix(tint, 0.3), to.Mix(tint, 0.2)
				}
				p.FillGradient(r, ui.LinearGradient{Angle: 145, From: from, To: to}, 0)
				win := ui.Rect{X: r.X + 22, Y: r.Y + 20, W: r.W - 44, H: r.H - 40}
				base := ui.RGB(255, 253, 249)
				side := ui.RGB(243, 238, 231)
				if dark {
					base, side = ui.RGB(28, 27, 32), ui.RGB(38, 36, 43)
				}
				if s.mainGlass() {
					base = base.Mix(tint, 0.28)
				}
				if s.sidebarGlass() {
					side = side.Mix(tint, 0.36)
				}
				if s.GlobalGlass {
					base = base.Mix(tint, 0.34)
					side = side.Mix(tint, 0.24)
				}
				p.Fill(win, base, 14)
				if s.mainGlass() {
					p.FillGradient(win, ui.LinearGradient{Angle: 150, From: tint.Mix(base, 0.25).Alpha(0.45), To: base.Alpha(0)}, 14)
				}
				sb := ui.Rect{X: win.X, Y: win.Y, W: 150, H: win.H}
				p.Fill(sb, side, 14)
				if s.sidebarGlass() {
					p.FillGradient(sb, ui.LinearGradient{Angle: 170, From: tint.Alpha(0.2), To: ui.RGBA(0, 0, 0, 0)}, 14)
				}
				fg := ui.RGB(30, 29, 33)
				muted := fg.Alpha(0.35)
				if dark {
					fg = ui.RGB(245, 245, 247)
				}
				for i := 0; i < 6; i++ {
					y := win.Y + 14 + float32(i)*23
					if i == 0 {
						p.Fill(ui.Rect{X: win.X + 8, Y: y, W: 132, H: 19}, a.pal.accent.Alpha(0.18), 6)
					}
					p.Fill(ui.Rect{X: win.X + 14, Y: y + 5, W: 8, H: 8}, ui.Color{}, 3)
					dot := muted
					if i == 0 {
						dot = a.pal.accent
					}
					p.Fill(ui.Rect{X: win.X + 14, Y: y + 5, W: 8, H: 8}, dot, 3)
					w := float32(72)
					if i%2 == 1 {
						w = 52
					}
					p.Fill(ui.Rect{X: win.X + 28, Y: y + 6, W: w, H: 6}, muted, 3)
				}
				// Calendar card with its page number and a cover.
				cal := ui.Rect{X: win.X + 166, Y: win.Y + 14, W: 236, H: 118}
				p.FillGradient(cal, ui.LinearGradient{Angle: 130, From: ui.RGB(52, 84, 77), To: ui.RGB(29, 47, 45)}, 12)
				p.Fill(ui.Rect{X: cal.X + 16, Y: cal.Y + 14, W: 64, H: 10}, white.Alpha(0.75), 4)
				p.Fill(ui.Rect{X: cal.X + 16, Y: cal.Y + 34, W: 46, H: 46}, white.Alpha(0.88), 8)
				p.Fill(ui.Rect{X: cal.X + cal.W - 78, Y: cal.Y + 18, W: 60, H: 60}, a.pal.accent.Mix(white, 0.25), 6)
				p.Fill(ui.Rect{X: cal.X + 16, Y: cal.Y + cal.H - 26, W: 90, H: 8}, white.Alpha(0.65), 4)
				// Sections under it: labels with rows of tiles.
				y := cal.Y + cal.H + 14
				n := 0
				for i, id := range s.homeOrder() {
					if i > 3 || y > win.Y+win.H-20 {
						break
					}
					if !s.homeOn(id) {
						continue
					}
					n++
					p.Fill(ui.Rect{X: cal.X, Y: y + 5, W: 60, H: 7}, fg.Alpha(0.8), 3)
					for j := 0; j < 4; j++ {
						tx := cal.X + 74 + float32(j)*44
						if tx+38 > win.X+win.W-12 {
							break
						}
						tint := a.pal.accent
						switch j % 3 {
						case 1:
							tint = ui.RGB(143, 134, 216)
						case 2:
							tint = ui.RGB(111, 167, 201)
						}
						p.Fill(ui.Rect{X: tx, Y: y, W: 38, H: 18}, tint.Mix(base, 0.25), 5)
					}
					y += 26
					if n >= 3 {
						break
					}
				}
			})
		})
		// Tabs: 侧栏, 台历, 首页模块.
		sideN := 0
		for _, id := range s.sideOrder() {
			if s.sideOn(id) {
				sideN++
			}
		}
		tabRow := ui.Row(c.Key("home-tabs")).Height(46).Padding(0, 10, 0, 10).Gap(4)
		tabRow.Children(func() {
			tabs := []struct {
				name  string
				count string
			}{
				{"侧栏", strconv.Itoa(sideN) + " 项"},
				{"台历", strconv.Itoa(len(a.deckKept())) + " 页"},
				{"首页模块", strconv.Itoa(s.homeShown()) + " 项"},
			}
			for i, t := range tabs {
				i, t := i, t
				on := a.settingsView.homePart == i
				b := ui.ButtonBase(c.Key("home-tab-" + strconv.Itoa(i))).Grow(1).Basis(0).MinWidth(0).Height(36).
					Radius(9).FocusRing(false).Label(t.name + "内容").Selected(on).Background(white.Alpha(0))
				if on {
					b.Background(white.Alpha(0.09))
				}
				b.Children(func() {
					fg, wt := ink.muted, 500
					if on {
						fg, wt = ink.text, 600
					}
					ui.Column(c).Grow(1).Justify(ui.Center).AlignItems(ui.Center).Gap(1).Children(func() {
						ui.Text(c, t.name).FontSize(13).FontWeight(wt).TextColor(fg).TextAlign(ui.Center)
						ui.Text(c, t.count).FontSize(10.5).TextColor(ink.muted).TextAlign(ui.Center)
					})
				})
				if b.Clicked() {
					a.settingsView.homePart = i
					a.redraw()
				}
			}
		})
		ui.Box(c.Key("home-manager")).Padding(0, 12, 8, 12).Children(func() {
			switch a.settingsView.homePart {
			case 1:
				a.deckManager(c, ink)
			case 2:
				a.homeManager(c, ink)
			default:
				a.sideManager(c, ink)
			}
		})
	})
}

// cacheShelves is 下载与缓存's picture: the song cache as records on a
// shelf and the image cache as covers, each as full as its limit is used.
func (a *app) cacheShelves(k *settingsKit) {
	s := &a.settings
	labels := make([]string, len(cacheLimits))
	for i, l := range cacheLimits {
		labels[i] = l.label
	}
	chosen := func() int {
		for i, l := range cacheLimits {
			if l.mb == s.CacheMB {
				return i
			}
		}
		return 2
	}
	k.shelf("cache", "歌曲缓存", "听过的歌保存在本机，再听不用等也不耗流量；满了先删最久没听的，下载的歌不算在里面", func() int64 { return a.cacheUsed }, func() int { return s.CacheMB }, true, labels, chosen, func(i int) {
		s.CacheMB = cacheLimits[i].mb
		a.changed()
		a.applyCacheLimit()
	}, a.clearCache)
	if a.art.disk != nil {
		labels := make([]string, len(otherCacheLimits))
		for i, l := range otherCacheLimits {
			labels[i] = l.label
		}
		chosen := func() int {
			for i, l := range otherCacheLimits {
				if l.mb == s.OtherCacheMB {
					return i
				}
			}
			return 2
		}
		k.shelf("other-cache", "图片缓存", "专辑封面、头像等图片保存在本机，翻页和下次启动时不用重新下载", func() int64 { return a.otherUsed }, func() int { return s.OtherCacheMB }, false, labels, chosen, func(i int) {
			s.OtherCacheMB = otherCacheLimits[i].mb
			a.changed()
			a.applyOtherCacheLimit()
		}, a.clearOtherCache)
	}
}

var shelfTints = []ui.Color{
	ui.RGB(231, 169, 139), ui.RGB(143, 134, 216), ui.RGB(111, 167, 201), ui.RGB(232, 192, 106),
	ui.RGB(217, 130, 154), ui.RGB(127, 184, 147), ui.RGB(185, 139, 208), ui.RGB(216, 147, 106),
}

// shelf is a cache on its shelf: the art, its name and use, its limit and
// clear, in one card. songs shows records stood on edge, images covers.
func (k *settingsKit) shelf(key, label, tip string, usedNow func() int64, limitMB func() int, records bool, limits []string, chosen func() int, pick func(int), clear func()) {
	k.block(label+"上限 已用 清除 占用空间", func() {
		c, ink := k.c, k.ink
		used, limit := usedNow(), limitMB()
		words := "正在计算…"
		if used >= 0 {
			words = cacheAmount(used)
			if limit == 0 {
				words += "，已关闭"
			}
		}
		frac := float64(0)
		if used > 0 && limit > 0 {
			frac = float64(used) / float64(int64(limit)<<20)
		}
		if frac > 1 {
			frac = 1
		}
		col := ui.Column(c.Key(key+"-shelf")).Padding(6, 0, 4, 0)
		col.Children(func() {
			ui.Box(c.Key(key + "-art")).Height(106).Draw(func(p *ui.Painter, r ui.Rect) {
				base := r.Y + r.H - 16
				x, w := r.X+18, r.W-36
				board := ui.RGB(201, 170, 145)
				if k.a.pal.dark {
					board = ui.RGB(91, 74, 68)
				}
				if records {
					n := 40
					each := w / float32(n)
					filled := int(math.Ceil(frac * float64(n)))
					if frac > 0 && filled < 1 {
						filled = 1
					}
					for i := 0; i < n; i++ {
						h := float32(64 + (i*37%5)*5)
						box := ui.Rect{X: x + float32(i)*each, Y: base - h, W: each - 2, H: h + 2}
						if i < filled {
							p.Fill(box, shelfTint(i), 2)
						} else {
							p.Stroke(box, ink.line, 2, 1)
						}
					}
				} else {
					across := 14
					filled := int(math.Ceil(frac * float64(across*2)))
					if frac > 0 && filled < 1 {
						filled = 1
					}
					each := (w + 4) / float32(across)
					for i := 0; i < across*2; i++ {
						row, at := i/across, i%across
						box := ui.Rect{X: x + float32(at)*each, Y: base - 8 - float32(row+1)*34, W: each - 4, H: 30}
						if i < filled {
							p.Fill(box, shelfTint(i+3), 4)
						} else {
							p.Stroke(box, ink.line, 4, 1)
						}
					}
				}
				p.Fill(ui.Rect{X: r.X + 10, Y: base, W: r.W - 20, H: 6}, board, 2)
			})
			row := ui.Row(c.Key(key+"-shelf-row")).Height(46).Padding(0, 12, 0, 14).Gap(8).AlignItems(ui.Center)
			row.Children(func() {
				ui.Text(c, label).FontSize(13.5).FontWeight(600).TextColor(ink.text).Tooltip(tip).Shrink(0)
				ui.Text(c, words).FontSize(12.5).TextColor(ink.muted).Grow(1).MinWidth(0).SingleLine()
				ui.Text(c, "上限").FontSize(12.5).TextColor(ink.muted).Shrink(0)
				k.choose(key, label+"上限", limits[chosen()], limits, pick)
				k.confirm(key+"-clear", "清除", used <= 0, clear)
			})
		})
	})
}

func shelfTint(i int) ui.Color { return shelfTints[(i*5+i/4)%len(shelfTints)] }

// pathChips shows where the next download lands: a chip per folder and one
// for the file, as upstream 1.5.5's 下载与缓存 does.
func (a *app) pathChips(k *settingsKit) {
	ink := k.ink
	folders := strings.Split(shortPath(a.downloadFolder()), " › ")
	rel := strings.Split(filepath.ToSlash(a.downloadLayout().RelPath(downloadLayoutSample, "flac")), "/")
	for folders != nil && len(rel) > 0 && strings.EqualFold(folders[len(folders)-1], rel[0]) {
		rel = rel[1:]
	}
	if len(rel) > 0 {
		folders = append(folders, rel[:len(rel)-1]...)
	}
	file := "晴天.flac"
	if len(rel) > 0 {
		file = rel[len(rel)-1]
	}
	box := ui.Row(k.c.Key("download-path")).Wrap().GapX(8).GapY(8).Padding(14, 16, 14, 16)
	box.Children(func() {
		for i, f := range folders {
			if strings.TrimSpace(f) == "" {
				continue
			}
			chip := ui.Row(k.c.Key("folder-"+strconv.Itoa(i))).Height(34).Padding(0, 11, 0, 10).Gap(7).
				Radius(8).AlignItems(ui.Center).Background(ink.hover).Shrink(0)
			chip.Children(func() {
				ui.Icon(k.c, iconFolder).Size(15, 15).TextColor(a.pal.accent).Shrink(0)
				ui.Text(k.c, f).FontSize(12.5).FontWeight(500).TextColor(ink.text).SingleLine()
			})
		}
		chip := ui.Row(k.c.Key("file-chip")).Height(34).Padding(0, 11, 0, 10).Gap(7).
			Radius(8).AlignItems(ui.Center).Background(a.pal.accent.Alpha(0.12)).Shrink(0)
		chip.Children(func() {
			ui.Icon(k.c, iconNote).Size(15, 15).TextColor(a.pal.accent).Shrink(0)
			ui.Text(k.c, file).FontSize(12.5).FontWeight(600).TextColor(ink.text).SingleLine()
		})
	})
}
