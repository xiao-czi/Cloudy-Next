package app

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
)

// 首页与侧栏's picture is the home page with its sidebar in small, as they
// are set: each of its three parts, chosen there or in the tabs under it,
// has the list of what it holds under them. The window follows 外观's
// material: 纯色 keeps it neutral, 封面色 and the glass settings give the panes
// the cover's tint and catch light on glass.
var homeDeckTints = map[deckPage]ui.Color{
	deckDaily: ui.Hex("#3f6a60"), deckStyle: ui.Hex("#8a6a3c"), deckRadar: ui.Hex("#4d6591"),
	deckFM: ui.Hex("#7a5488"), deckWeek: ui.Hex("#96565b"),
}

func (a *app) homePicture(k *settingsKit) {
	s := &a.settings
	c, ink := k.c, k.ink
	accent, dark, tint := a.pal.accent, a.pal.dark, a.thumbTint()
	part := a.settingsView.homePart
	card := ui.Box(c.Key("home-card")).Margin(10, 18, 4, 18).Radius(18).
		Background(white.Alpha(0.04)).Border(0.5, ink.line)
	card.Children(func() {
		stage := ui.Box(c.Key("home-picture")).Height(306).Label("首页示意图")
		stage.Draw(func(p *ui.Painter, r ui.Rect) {
			p.Clip(r, 18, func() {
				from, to := ui.RGB(56, 50, 46), ui.RGB(36, 31, 29)
				if !dark {
					from, to = ui.RGB(226, 205, 179), ui.RGB(176, 143, 111)
				}
				if s.GlobalGlass {
					from, to = from.Mix(tint, 0.45), to.Mix(tint, 0.32)
				} else if s.mainGlass() || s.sidebarGlass() {
					from, to = from.Mix(tint, 0.3), to.Mix(tint, 0.2)
				}
				p.FillGradient(r, ui.LinearGradient{Angle: 145, From: from, To: to}, 0)
				if s.GlobalGlass {
					p.Fill(ui.Rect{X: r.X + r.W*0.04, Y: r.Y + r.H*0.02, W: r.W * 0.5, H: r.H * 0.9}, tint.Mix(white, 0.25).Alpha(0.32), 999)
					p.Fill(ui.Rect{X: r.X + r.W*0.62, Y: r.Y + r.H*0.04, W: r.W * 0.4, H: r.H * 0.8}, tint.Mix(ui.RGB(106, 79, 176), 0.5).Alpha(0.28), 999)
				}
			})
		})
		stage.Children(func() {
			base, sideBg := ui.RGB(255, 253, 249), ui.RGB(243, 238, 231)
			if dark {
				base, sideBg = ui.RGB(28, 27, 32), ui.RGB(38, 36, 43)
			}
			if s.mainGlass() {
				base = base.Mix(tint, 0.28)
			}
			if s.sidebarGlass() {
				sideBg = sideBg.Mix(tint, 0.36)
			}
			if s.GlobalGlass {
				base, sideBg = base.Mix(tint, 0.34), sideBg.Mix(tint, 0.24)
			}
			inkCol := ui.RGB(30, 29, 33)
			if dark {
				inkCol = ui.RGB(245, 245, 247)
			}
			muted := inkCol.Alpha(0.55)

			win := ui.Row(c.Key("home-window")).Absolute().Left(18).Right(18).Top(16).Bottom(16).Radius(14).Clip()
			win.Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(r, base, 14)
				if s.mainGlass() {
					p.FillGradient(r, ui.LinearGradient{Angle: 150, From: tint.Mix(base, 0.25).Alpha(0.45), To: base.Alpha(0)}, 14)
				}
			})
			win.Children(func() {
				// The sidebar, as many of its items as fit in the picture.
				side := ui.ButtonBase(c.Key("home-place-side")).Width(150).Shrink(0).FillHeight().
					Padding(10, 8, 10, 8).Gap(2).Radius(14, 0, 0, 14).FocusRing(false).Label("设置侧栏").
					Background(ui.Transparent).AlignItems(ui.Start).Justify(ui.Start)
				if part == 0 {
					side.Border(2, accent)
				} else if side.Hovered() {
					side.Border(1.5, accent.Alpha(0.5))
				}
				side.Draw(func(p *ui.Painter, r ui.Rect) {
					p.Fill(r, sideBg, 14)
					if s.sidebarGlass() {
						p.FillGradient(r, ui.LinearGradient{Angle: 170, From: tint.Alpha(0.22), To: ui.RGBA(0, 0, 0, 0)}, 14)
					}
				})
				side.Children(func() {
					ui.Column(c.Key("home-side-list")).Grow(1).FillHeight().Gap(2).PassThrough().Children(func() {
						shown := 0
						for _, id := range s.sideOrder() {
							if !s.sideOn(id) {
								continue
							}
							it, ok := sideItemOf(id)
							if !ok {
								continue
							}
							if shown >= 7 {
								break
							}
							row := ui.Row(c.Key("home-side-"+id)).Height(30).Padding(0, 8, 0, 8).Gap(8).Radius(8).AlignItems(ui.Center)
							fg, dot, wt := inkCol, muted, 400
							if shown == 0 {
								fg, dot, wt = accent, accent, 600
								row.Background(accent.Alpha(0.14))
							}
							row.Children(func() {
								ui.Icon(c, it.icon).Size(14, 14).Shrink(0).TextColor(dot)
								ui.Text(c, it.label).FontSize(12.5).FontWeight(wt).TextColor(fg).SingleLine().Shrink(1).MinWidth(0)
							})
							shown++
						}
					})
				})
				if side.Clicked() {
					a.settingsView.homePart = 0
					a.redraw()
				}

				main := ui.Column(c.Key("home-main")).Grow(1).Basis(0).MinWidth(0).Padding(12, 12, 12, 12).Gap(8)
				main.Children(func() {
					kept := a.deckKept()
					deck := ui.ButtonBase(c.Key("home-place-deck")).Height(128).Radius(14).FocusRing(false).
						Label("设置台历").Background(ui.Transparent).Padding(0, 0, 0, 0).AlignItems(ui.Stretch).Justify(ui.Start)
					if part == 1 {
						deck.Border(2, accent)
					} else if deck.Hovered() {
						deck.Border(1.5, accent.Alpha(0.5))
					}
					deck.Draw(func(p *ui.Painter, r ui.Rect) {
						p.FillGradient(r, ui.LinearGradient{Angle: 120, From: ui.RGB(52, 84, 77), To: ui.RGB(29, 47, 45)}, 12)
						if s.playerGlass() {
							p.Fill(ui.Rect{X: r.X + 14, Y: r.Y + 8, W: r.W * 0.42, H: r.H * 0.3}, white.Alpha(0.07), 999)
						}
					})
					deck.Children(func() {
						now := time.Now()
						ui.Text(c, strconv.Itoa(now.Day())).FontSize(48).FontWeight(700).TextColor(white).
							SingleLine().Absolute().Left(18).Top(8).PassThrough()
						ui.Text(c, strconv.Itoa(int(now.Month()))+" 月，星期"+string([]rune("日一二三四五六")[now.Weekday()])).
							FontSize(11.5).TextColor(ui.RGB(196, 213, 207)).Absolute().Left(18).Top(76).PassThrough()
						if len(kept) > 0 {
							ui.Text(c, deckName(kept[0])).FontSize(13).FontWeight(600).TextColor(white).
								Absolute().Left(18).Bottom(12).PassThrough()
						}
						settingsCoverBox(c, "deck-cover", 72, 8).Absolute().Right(54).Top(18).PassThrough()
						ui.Column(c.Key("deck-tabs")).Absolute().Right(10).Top(20).Gap(3).PassThrough().Children(func() {
							for _, pg := range kept {
								col := homeDeckTints[pg]
								if col.A == 0 {
									col = accent
								}
								ui.Box(c.Key("deck-tab-"+strconv.Itoa(int(pg)))).Width(38).Height(20).Radius(0, 8, 8, 0).Center().
									Background(col).PassThrough().Children(func() {
									ui.Text(c, deckShort(pg)).FontSize(11).TextColor(white).PassThrough()
								})
							}
						})
					})
					if deck.Clicked() {
						a.settingsView.homePart = 1
						a.redraw()
					}

					secs := ui.ButtonBase(c.Key("home-place-sections")).Grow(1).MinHeight(0).Radius(14).FocusRing(false).
						Label("设置首页模块").Background(ui.Transparent).Padding(10, 12, 10, 12).AlignItems(ui.Start).Justify(ui.Start)
					if part == 2 {
						secs.Border(2, accent)
					} else if secs.Hovered() {
						secs.Border(1.5, accent.Alpha(0.5))
					}
					secs.Children(func() {
						ui.Column(c.Key("home-sections-list")).Grow(1).Gap(6).PassThrough().Children(func() {
							for _, id := range s.homeOrder() {
								if !s.homeOn(id) {
									continue
								}
								sec, _ := homeSectionOf(id)
								ui.Row(c.Key("home-sec-" + id)).Height(28).Gap(8).AlignItems(ui.Center).Children(func() {
									ui.Text(c, sec.label).FontSize(12).FontWeight(600).TextColor(inkCol).SingleLine().Width(78).Shrink(0)
									ui.Row(c.Key("tiles")).Grow(1).Basis(0).Gap(5).Children(func() {
										seed := 0
										if len(id) > 0 {
											seed = int(id[0])
										}
										for j := 0; j < 5; j++ {
											col := shelfTints[(seed*3+j*5)%len(shelfTints)]
											if dark {
												col = col.Mix(ui.RGB(23, 22, 26), 0.18)
											}
											ui.Box(c.Key("tile-" + strconv.Itoa(j))).Grow(1).Basis(0).Height(26).Radius(6).Background(col)
										}
									})
								})
							}
						})
					})
					if secs.Clicked() {
						a.settingsView.homePart = 2
						a.redraw()
					}
				})
			})
		})

		// Tabs: 侧栏, 台历, 首页模块, each with how many it holds.
		sideN := 0
		for _, id := range s.sideOrder() {
			if s.sideOn(id) {
				sideN++
			}
		}
		tabRow := ui.Row(c.Key("home-tabs")).Height(50).Padding(0, 10, 0, 10).Gap(4)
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
				b := ui.ButtonBase(c.Key("home-tab-" + strconv.Itoa(i))).Grow(1).Basis(0).MinWidth(0).Height(38).
					Radius(9).FocusRing(false).Label(t.name + "内容").Selected(on).Background(white.Alpha(0))
				if on {
					b.Background(white.Alpha(0.09))
				}
				b.Children(func() {
					fg, wt := ink.muted, 500
					if on {
						fg, wt = ink.text, 600
					}
					ui.Row(c).Grow(1).Justify(ui.Center).AlignItems(ui.Center).Gap(6).PassThrough().Children(func() {
						ui.Text(c, t.name).FontSize(13).FontWeight(wt).TextColor(fg).TextAlign(ui.Center)
						ui.Text(c, t.count).FontSize(11.5).TextColor(ink.muted).TextAlign(ui.Center)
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
