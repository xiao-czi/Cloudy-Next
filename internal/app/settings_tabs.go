package app

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// nowPlayingLyricRows are the lyrics rows of the 播放页: layout, blur, size.
// Upstream moved them from 播放页 to 歌词 › 播放页; they live here now.
func (a *app) nowPlayingLyricRows(k *settingsKit) {
	c, s := k.c, &a.settings
	k.row("歌词排版", "滚动，或当前句居中、上下沿圆弧排开的透视", func() {
		i := 0
		if s.LyricPerspective {
			i = 1
		}
		if k.pick("lyric-layout", "歌词排版", &i, "滚动", "透视") {
			s.LyricPerspective = i == 1
			a.changed()
		}
	})
	k.sub("倾斜度", "0% 为直上直下", s.LyricPerspective, func() {
		a.settingSlider(c.Key("lyric-tilt"), "倾斜度", &s.LyricTilt, s.LyricPerspective, k.ink)
	})
	k.sub("回弹强度", "0% 为平滑滚动", s.LyricPerspective, func() {
		a.settingSlider(c.Key("lyric-bounce"), "回弹强度", &s.LyricBounce, s.LyricPerspective, k.ink)
	})
	k.row("模糊其余歌词", "离正在唱的一句越远越模糊", func() {
		k.toggle("lyric-blur", "模糊其余歌词", &s.LyricBlur, false, nil)
	})
	// Only while some lyrics blur: the perspective ones always do.
	blurs := s.LyricBlur || s.LyricPerspective
	k.sub("模糊强度", "", blurs, func() {
		a.settingSlider(c.Key("lyric-blur-level"), "模糊强度", &s.LyricBlurLevel, blurs, k.ink)
	})
	k.row("歌词字号", "鼠标移到播放页也能调", func() {
		labels, values := scaleChoices(70, 160)
		k.choose("lyric-scale", "歌词字号", scaleLabel(s.LyricScale), labels, func(i int) {
			s.LyricScale = values[i]
			a.changed()
		})
	})
}

// lyricTabBar is the three places lyrics show: 播放页, 桌面 and 任务栏.
// The desktop and taskbar tabs carry their own switch, as upstream.
func (a *app) lyricTabBar(k *settingsKit) {
	c, ink := k.c, k.ink
	s := &a.settings
	sv := &a.settingsView
	bg := ui.Box(c.Key("lyric-tabs")).Height(50).Radius(13).Margin(10, 18, 4, 18).
		Background(white.Alpha(0.055)).Border(0.5, ink.line)
	bg.Children(func() {
		ui.Row(c.Key("tabs")).Height(50).Padding(5, 6, 5, 6).Gap(4).Children(func() {
			a.lyricTabButton(k, 0, "播放页", nil, nil)
			a.lyricTabButton(k, 1, "桌面", &s.DeskLyrics, a.applyDeskLyrics)
			if tbSupported {
				a.lyricTabButton(k, 2, "任务栏", &s.TaskbarLyrics, a.applyTaskbarLyrics)
			}
		})
	})
	_ = sv
}

func (a *app) lyricTabButton(k *settingsKit, idx int, label string, sw *bool, apply func()) {
	c, ink := k.c, k.ink
	sv := &a.settingsView
	on := sv.lyricsTab == idx
	row := ui.Row(c.Key(fmt.Sprintf("lyric-tab-%d", idx))).Grow(1).Basis(0).MinWidth(0).Height(40).Radius(9).
		Padding(0, 8, 0, 12).AlignItems(ui.Center)
	if on {
		row.Background(white.Alpha(0.09))
	}
	row.Children(func() {
		b := ui.ButtonBase(c.Key("label")).Grow(1).Basis(0).MinWidth(0).Height(36).Radius(8).
			FocusRing(false).Background(white.Alpha(0)).Label(label)
		if b.Clicked() {
			sv.lyricsTab = idx
			a.redraw()
		}
		b.Children(func() {
			color := ink.muted
			weight := 500
			if on {
				color, weight = ink.text, 600
			}
			ui.Column(c).Grow(1).Justify(ui.Center).AlignItems(ui.Center).Children(func() {
				ui.Text(c, label).FontSize(13.5).FontWeight(weight).TextColor(color)
			})
		})
		if sw != nil {
			s := settingSwitch(c.Key("switch"), sw).Label(label)
			if s.Changed() {
				if a.settings.PowerSaver && apply != nil {
					a.leavePowerSaver()
				}
				if apply != nil {
					apply()
				}
				a.changed()
			}
		}
	})
}

// deskStyleCards is the 样式 row: the five capsule looks as little samples
// with 词 in them, the one in use ringed in the accent.
func (a *app) deskStyleCards(k *settingsKit) {
	c, ink, accent := k.c, k.ink, a.pal.accent
	s := &a.settings
	ui.Row(c.Key("desk-styles")).Grow(1).Basis(0).MinWidth(0).Gap(8).AlignItems(ui.Center).Children(func() {
		for _, d := range deskStyles {
			d := d
			on := d.id == s.DeskStyle || d.id == "glass" && s.DeskStyle == ""
			b := ui.ButtonBase(c.Key("desk-style-"+d.id)).Grow(1).Basis(0).MinWidth(0).Height(42).
				Radius(10).FocusRing(false).Label(d.label).Selected(on).Tooltip(d.label).
				Background(white.Alpha(0.04)).Border(1, ink.line)
			b.Draw(func(p *ui.Painter, r ui.Rect) {
				inner := ui.Rect{X: r.X + 6, Y: r.Y + 5, W: r.W - 12, H: r.H - 10}
				col := ui.RGBA(24, 24, 30, 0.82)
				stroke := ui.Color{}
				switch d.id {
				case "light":
					col = ui.RGBA(235, 236, 242, 0.92)
				case "auto":
					col = ui.RGBA(120, 126, 140, 0.55)
				case "outline":
					col = ui.Color{}
					stroke = white
				case "color":
					col = ui.Color{}
					stroke = accent
				case "plain":
					col = ui.Color{}
				}
				if col.A > 0 {
					p.Fill(inner, col, 9)
				}
				if stroke.A > 0 {
					p.Stroke(inner, stroke, 9, 1.4)
				}
				if on {
					p.Stroke(ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}, accent, 9, 2)
				}
			})
			b.Children(func() {
				tc := white
				switch d.id {
				case "light":
					tc = ui.RGB(40, 40, 48)
				case "color":
					tc = accent
				case "plain":
					tc = ink.text
				}
				ui.Column(c).Grow(1).Justify(ui.Center).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "词").FontSize(15).FontWeight(700).TextColor(tc)
				})
			})
			if b.Clicked() {
				s.DeskStyle = d.id
				a.changed()
			}
		}
	})
}

// shortcutKeyboard is the picture at the head of 快捷键: a keyboard with the
// keys the app listens for marked in the accent, as upstream draws it.
func (a *app) shortcutKeyboard(k *settingsKit) {
	c, ink, accent := k.c, k.ink, a.pal.accent
	box := ui.Box(c.Key("shortcut-keyboard")).Margin(18, 18, 2, 18).Padding(14, 12, 14, 12).
		Radius(18).Background(white.Alpha(0.05)).Border(0.5, ink.line)
	box.Children(func() {
		ui.Column(c.Key("keys")).Gap(4).Children(func() {
			a.kbdRow(k, []string{"Esc", "F1", "F2", "F3", "F4", "F5", "F6", "F7", "F8", "F9", "F10", "F11", "F12"}, nil)
			a.kbdRow(k, []string{"`", "1", "2", "3", "4", "5", "6", "7", "8", "9", "0", "-", "=", "Backspace"}, []float32{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 2})
			a.kbdRow(k, []string{"Tab", "Q", "W", "E", "R", "T", "Y", "U", "I", "O", "P", "[", "]", "\\"}, []float32{1.5, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1.5})
			a.kbdRow(k, []string{"Caps", "A", "S", "D", "F", "G", "H", "J", "K", "L", ";", "'", "Enter"}, []float32{1.8, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 2.2})
			a.kbdRow(k, []string{"Shift", "Z", "X", "C", "V", "B", "N", "M", ",", ".", "/", "Shift"}, []float32{2.5, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 2.5})
			a.kbdRow(k, []string{"Ctrl", "Win", "Alt", "Space", "Alt", "Fn", "Ctrl"}, []float32{1.5, 1, 1, 6, 1, 1, 1.5})
		})
	})
	_ = accent
}

func (a *app) kbdRow(k *settingsKit, keys []string, weights []float32) {
	c, ink, accent := k.c, k.ink, a.pal.accent
	ui.Row(c).Height(24).Gap(4).Children(func() {
		for i, label := range keys {
			w := float32(1)
			if i < len(weights) {
				w = weights[i]
			}
			hot := label == "Space" || label == "L" || label == "F11" || label == "Esc"
			col := white.Alpha(0.055)
			line := ink.line
			fg := ink.muted
			if hot {
				col = accent.Alpha(0.85)
				line = accent
				fg = white
			}
			ui.Box(c.Key(i)).Grow(w).Basis(0).MinWidth(0).Height(24).Radius(5).
				Background(col).Border(0.75, line).Children(func() {
				ui.Column(c).Grow(1).Justify(ui.Center).AlignItems(ui.Center).Children(func() {
					ui.Text(c, label).FontSize(9.5).FontWeight(600).TextColor(fg).SingleLine()
				})
			})
		}
	})
}

// deskStyleCardsBlock keeps searching working: matches the style names.
func (a *app) deskStyleCardsBlock(k *settingsKit) {
	k.block("样式 桌面歌词样式 深色胶囊 浅色胶囊 跟随系统 白字描边 彩色描边 无背景", func() {
		a.deskStyleCards(k)
	})
}
