package app

import (
	"math"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

// lookPicture is 外观's picture: the whole window in small, as the theme,
// accent, glass and bar settings under it have it.
func (a *app) lookPicture(k *settingsKit) {
	s := &a.settings
	c, dark := k.c, a.pal.dark
	accent, tint := a.pal.accent, a.thumbTint()
	base, side := ui.RGB(251, 250, 252), ui.RGB(240, 239, 243)
	if dark {
		base, side = ui.RGB(23, 22, 26), ui.RGB(32, 31, 36)
	}
	if s.GlobalGlass {
		base = base.Mix(tint, 0.22)
		side = side.Mix(tint, 0.16)
	}
	ui.Box(c.Key("look-picture")).Margin(10, 18, 4, 18).Height(252).Radius(22).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Clip(r, 22, func() {
			if dark {
				p.FillGradient(r, ui.LinearGradient{Angle: 150, From: ui.RGB(58, 57, 66), To: ui.RGB(38, 37, 43)}, 0)
			} else {
				p.FillGradient(r, ui.LinearGradient{Angle: 150, From: ui.RGB(214, 211, 222), To: ui.RGB(233, 231, 238)}, 0)
			}
			win := ui.Rect{X: r.X + 26, Y: r.Y + 22, W: r.W - 52, H: r.H - 44}
			p.Fill(win, base, 14)
			sb := ui.Rect{X: win.X, Y: win.Y, W: 128, H: win.H}
			p.Fill(sb, side, 14)
			// The five navigation rows; the first one is current.
			for i := 0; i < 5; i++ {
				y := win.Y + 16 + float32(i)*25
				row := ui.Rect{X: win.X + 8, Y: y, W: 106, H: 20}
				if i == 0 {
					p.Fill(row, accent.Alpha(0.17), 7)
					p.Fill(ui.Rect{X: row.X + 7, Y: y + 6, W: 8, H: 8}, accent, 3)
				} else {
					p.Fill(ui.Rect{X: row.X + 7, Y: y + 6, W: 8, H: 8}, a.inkOn(false).muted.Alpha(0.55), 3)
				}
				w := float32(62)
				if i == 3 {
					w = 46
				}
				fg := a.inkOn(false).muted.Alpha(0.55)
				if i == 0 {
					fg = accent
				}
				p.Fill(ui.Rect{X: row.X + 21, Y: y + 7, W: w, H: 6}, fg, 3)
			}
			// Main area: a heading and four cover tiles.
			mx := win.X + 150
			fg := ui.RGB(245, 245, 247)
			if !dark {
				fg = ui.RGB(29, 29, 31)
			}
			p.Fill(ui.Rect{X: mx, Y: win.Y + 18, W: 96, H: 10}, fg.Alpha(0.85), 4)
			tiles := []ui.Color{tint, ui.RGB(108, 147, 184), ui.RGB(123, 106, 194), ui.RGB(217, 180, 102)}
			for i, col := range tiles {
				x := mx + float32(i)*82
				if x+72 > win.X+win.W-12 {
					break
				}
				p.Fill(ui.Rect{X: x, Y: win.Y + 40, W: 70, H: 66}, col, 8)
			}
			// The bar, docked or floating, with its disc and progress.
			var bar ui.Rect
			bg := ui.RGB(43, 42, 48)
			if !dark {
				bg = ui.RGB(255, 255, 255)
			}
			if s.BarDocked {
				bar = ui.Rect{X: win.X + 128, Y: win.Y + win.H - 44, W: win.W - 128, H: 44}
				p.Fill(bar, bg, 0)
			} else {
				bar = ui.Rect{X: win.X + 142, Y: win.Y + win.H - 56, W: win.W - 154, H: 44}
				p.Fill(bar, bg.Alpha(0.9), 999)
			}
			disc := ui.Rect{X: bar.X + 14, Y: bar.Y + 7, W: 30, H: 30}
			if a.spins() {
				p.Fill(disc, accent, 999)
				p.Fill(ui.Rect{X: disc.X + 11, Y: disc.Y + 11, W: 8, H: 8}, bg, 999)
			} else {
				p.Fill(disc, accent.Mix(fg, 0.35), 999)
			}
			barFg := fg
			if !dark {
				barFg = ui.RGB(29, 29, 31)
			}
			tx := bar.X + 54
			if s.BarDocked {
				tx = bar.X + 14
			}
			p.Fill(ui.Rect{X: tx, Y: bar.Y + 12, W: 96, H: 7}, barFg.Alpha(0.85), 3)
			p.Fill(ui.Rect{X: tx, Y: bar.Y + 26, W: 140, H: 4}, barFg.Alpha(0.18), 2)
			p.Fill(ui.Rect{X: tx, Y: bar.Y + 26, W: 58, H: 4}, accent, 2)
			p.Fill(ui.Rect{X: bar.X + bar.W - 32, Y: bar.Y + 13, W: 18, H: 18}, accent, 9)
		})
	})
	_ = k
}

// homePicture is 首页与侧栏's picture and the tabs under it: 侧栏, 台历 and
// 首页模块, each showing its own manager in place.
func (a *app) homePicture(k *settingsKit) {
	s := &a.settings
	c, ink := k.c, k.ink
	card := ui.Box(c.Key("home-card")).Margin(10, 18, 4, 18).Radius(18).
		Background(white.Alpha(0.04)).Border(0.5, ink.line)
	card.Children(func() {
		ui.Box(c.Key("home-picture")).Height(226).Draw(func(p *ui.Painter, r ui.Rect) {
			p.Clip(r, 18, func() {
				dark := a.pal.dark
				if dark {
					p.FillGradient(r, ui.LinearGradient{Angle: 145, From: ui.RGB(56, 50, 46), To: ui.RGB(36, 31, 29)}, 0)
				} else {
					p.FillGradient(r, ui.LinearGradient{Angle: 145, From: ui.RGB(226, 205, 179), To: ui.RGB(176, 143, 111)}, 0)
				}
				win := ui.Rect{X: r.X + 22, Y: r.Y + 20, W: r.W - 44, H: r.H - 40}
				base := ui.RGB(255, 253, 249)
				side := ui.RGB(243, 238, 231)
				if dark {
					base, side = ui.RGB(28, 27, 32), ui.RGB(38, 36, 43)
				}
				p.Fill(win, base, 14)
				p.Fill(ui.Rect{X: win.X, Y: win.Y, W: 150, H: win.H}, side, 14)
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
