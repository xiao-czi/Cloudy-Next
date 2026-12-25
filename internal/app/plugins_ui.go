package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// pluginColors are the sleeves of the plugin rack.
var pluginColors = []ui.Color{
	ui.RGB(225, 67, 67), ui.RGB(62, 126, 224), ui.RGB(45, 164, 120),
	ui.RGB(232, 146, 58), ui.RGB(150, 92, 230), ui.RGB(219, 94, 160),
}

func pluginColor(id string) ui.Color {
	h := 0
	for _, r := range id {
		h = h*31 + int(r)
	}
	if h < 0 {
		h = -h
	}
	return pluginColors[h%len(pluginColors)]
}

func pluginStateWords(state string) string {
	switch state {
	case "off":
		return "停用"
	case "matching":
		return "只用于匹配"
	default:
		return "启用"
	}
}

// settingsPluginsPage is the plugins rack from 1.5.5: the factory NetEase
// plugin is built in and hidden, while plugins the listener adds sit in the
// rack with their state and details under it.
func (a *app) settingsPluginsPage(k *settingsKit) {
	c, ink := k.c, k.ink
	list := a.visiblePlugins()
	chosen := a.settingsView.pluginSel
	if chosen == "" && len(list) > 0 {
		chosen = list[0].Manifest.ID
	}
	k.group("音源插件", func() {
		k.block("插件 音源 添加插件", func() {
			ui.Column(c.Key("plugin-rack-wrap")).Padding(16, 16, 14, 16).Gap(10).Children(func() {
				ui.Row(c.Key("plugin-rack")).Gap(12).AlignItems(ui.Stretch).Children(func() {
					for i := 0; i < 5; i++ {
						if i < len(list) {
							a.pluginTile(k, list[i], chosen == list[i].Manifest.ID)
							continue
						}
						if i == len(list) {
							a.pluginAddTile(k)
							continue
						}
						ui.Box(c.Key(i)).Grow(1).Basis(0).MinWidth(0).Height(118)
					}
				})
				if len(list) == 0 {
					ui.Text(c, "已内置网易云音乐，无需安装。可以添加兼容 mygo-music / Cloudy 规范的其他音源插件。").
						FontSize(12.5).TextColor(ink.muted).Margin(2, 0, 0, 2)
				}
			})
		})
	})

	a.settingsSourceGroup(k)

	k.group("添加插件", func() {
		k.row("从文件夹安装", "选择含有 plugin.json 的插件文件夹，复制到用户数据目录的 plugins 下", func() {
			if k.button("plugin-add-folder", "选择文件夹…", nil, false, false).Clicked() {
				a.installPluginFolderNow()
			}
		})
		k.row("从 zip 安装", "选择插件压缩包，自动找到其中的 plugin.json 并安装", func() {
			if k.button("plugin-add-zip", "选择 zip…", nil, false, false).Clicked() {
				a.installPluginZipNow()
			}
		})
		k.row("从 GitHub 安装", "从仓库最新的 Release 中下载 zip 插件包，例如 nya-owo/cloudy-netease", func() {
			if k.button("plugin-add-gh", "填写仓库…", nil, false, false).Clicked() {
				a.settingsView.pluginGH = !a.settingsView.pluginGH
				a.settingsView.pluginErr = ""
			}
		})
		if a.settingsView.pluginGH {
			k.block("添加插件 GitHub 仓库 安装", func() {
				ui.Column(c.Key("plugin-gh-form")).Padding(12, 16, 14, 16).Gap(10).Children(func() {
					field := ui.Row(c.Key("plugin-gh-field")).Height(36).PaddingX(10).Radius(9).AlignItems(ui.Center).
						Background(white.Alpha(0.06)).Border(1, ink.line)
					field.Children(func() {
						ui.TextInputBase(c.Key("plugin-gh-repo"), &a.settingsView.pluginGHRepo).
							Bind(&a.settingsView.pluginGHBox).Grow(1).MinWidth(0).FontSize(13).
							Label("GitHub 仓库").Placeholder("例如 owner/repo")
					})
					if a.settingsView.pluginGHBusy {
						ui.Text(c, "正在下载最新 Release…").FontSize(12.5).TextColor(ink.muted)
					} else if b := settingAction(c.Key("plugin-gh-go"), ink, a.pal.accent, "安装", nil, false, false); b.Clicked() {
						a.installPluginGitHub(a.settingsView.pluginGHRepo)
					}
				})
			})
		}
		if msg := a.settingsView.pluginErr; msg != "" {
			k.block("插件安装失败 "+msg, func() {
				ui.Text(c, msg).FontSize(12.5).TextColor(dangerColor).Margin(10, 18, 12, 18)
			})
		}
	})

	if chosen == "" {
		return
	}
	p, ok := a.pluginByID(chosen)
	if !ok {
		return
	}
	state := a.pluginState(p.Manifest.ID)
	k.group("插件详情", func() {
		k.block("插件详情 "+p.Manifest.Name, func() {
			ui.Column(c.Key("plugin-detail")).Padding(14, 18, 8, 18).Gap(2).Children(func() {
				ui.Row(c.Key("plugin-head")).Gap(8).AlignItems(ui.Center).Children(func() {
					dot := ui.Box(c.Key("dot")).Size(8, 8).Radius(999)
					col := a.pal.accent
					if state == "off" {
						col = ink.muted
					} else if state == "matching" {
						col = warnColor
					}
					dot.Background(col)
					ui.Text(c, pluginStateWords(state)).FontSize(12.5).TextColor(col)
					if p.Official {
						ui.Text(c, "官方").FontSize(11.5).FontWeight(600).TextColor(ink.muted)
					}
				})
				ui.Text(c, p.Manifest.Name).FontSize(18).FontWeight(700).Margin(8, 0, 2, 0)
				if p.Manifest.Description != "" {
					ui.Text(c, p.Manifest.Description).FontSize(12.5).TextColor(ink.muted).Margin(2, 0, 0, 0)
				}
				hosts := p.Manifest.Permissions.Network
				if len(hosts) > 0 {
					shown := hosts
					if len(shown) > 3 {
						shown = shown[:3]
					}
					line := "联网：" + strings.Join(shown, "、")
					if len(hosts) > 3 {
						line += fmt.Sprintf(" 等 %d 个", len(hosts))
					}
					ui.Text(c, line).FontSize(12.5).TextColor(ink.muted).Margin(6, 0, 0, 0)
				}
			})
		})
		k.row("运行方式", "启用：正常加载；只用于匹配：本地歌曲缺歌词时用它匹配；停用：不加载", func() {
			i := 0
			switch state {
			case "matching":
				i = 1
			case "off":
				i = 2
			}
			if k.pick("plugin-state-"+p.Manifest.ID, "运行方式", &i, "启用", "只用于匹配", "停用") {
				a.setPluginState(p.Manifest.ID, []string{"on", "matching", "off"}[i])
			}
		})
		k.row("版本 "+p.Manifest.Version, "插件清单 plugin.json 里的版本", func() {
			if k.button("plugin-refresh-"+p.Manifest.ID, "重新读取", nil, false, false).Clicked() {
				a.plugins.scanned = false
				a.scanPlugins()
				a.toast = "已重新读取插件"
			}
		})
		k.row("来源", "安装插件的位置或仓库", func() {
			if k.button("plugin-open-"+p.Manifest.ID, "打开位置", iconFolder, false, false).Clicked() {
				if err := mygo.Shell.OpenPath(p.Dir); err != nil {
					a.toast = "无法打开插件文件夹"
				}
			}
		})
		k.row("卸载插件", "删除插件文件夹；登录信息与设置不会被保留", func() {
			k.confirm("plugin-uninstall-"+p.Manifest.ID, "卸载插件", false, func() {
				if err := a.uninstallPlugin(p.Manifest.ID); err != nil {
					a.settingsView.pluginErr = "卸载失败：" + err.Error()
				} else {
					a.toast = "已卸载插件「" + p.Manifest.Name + "」"
				}
			})
		})
	})
}

// pluginTile is one cartridge in the rack.
func (a *app) pluginTile(k *settingsKit, p pluginEntry, selected bool) {
	c, ink := k.c, k.ink
	name := p.Manifest.Name
	if name == "" {
		name = p.Manifest.ID
	}
	state := a.pluginState(p.Manifest.ID)
	tint := pluginColor(p.Manifest.ID)
	if p.Manifest.Color != "" {
		if col, ok := parseHexColor(p.Manifest.Color); ok {
			tint = col
		}
	}
	if state == "off" {
		tint = tint.Mix(ink.muted, 0.65)
	}
	b := ui.ButtonBase(c.Key("plugin-tile-"+p.Manifest.ID)).Grow(1).Basis(0).MinWidth(0).Height(118).
		Radius(14).Padding(8, 10, 8, 10).FocusRing(false).Label(name+"，"+pluginStateWords(state)).Selected(selected).
		Background(white.Alpha(0.04)).Border(1, ink.line)
	if b.Clicked() {
		a.settingsView.pluginSel = p.Manifest.ID
	}
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		if selected {
			p.Stroke(ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}, a.pal.accent, 13, 2)
		}
	})
	b.Children(func() {
		ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(8).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
			box := ui.Box(c.Key("sleeve")).Size(46, 46).Radius(12).Background(tint)
			box.Children(func() {
				r := []rune(name)
				letter := "云"
				if len(r) > 0 {
					letter = string(r[0])
				}
				ui.Text(c, letter).FontSize(19).FontWeight(700).TextColor(white)
			})
			ui.Text(c, name).FontSize(12.5).FontWeight(600).TextColor(ink.text).TextAlign(ui.Center).SingleLine()
		})
	})
}

// pluginAddTile is the dashed place for one more plugin.
func (a *app) pluginAddTile(k *settingsKit) {
	c, ink, accent := k.c, k.ink, a.pal.accent
	b := ui.ButtonBase(c.Key("plugin-add-tile")).Grow(1).Basis(0).MinWidth(0).Height(118).
		Radius(14).FocusRing(false).Label("添加插件").Background(white.Alpha(0.025)).Border(1, ink.line)
	if b.Clicked() {
		a.settingsView.pluginGH = true
		a.settingsView.pluginErr = ""
		a.redraw()
	}
	b.Children(func() {
		ui.Column(c).Grow(1).Basis(0).Gap(6).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
			ui.Icon(c, iconPlus).Size(20, 20).TextColor(ink.muted)
			ui.Text(c, "添加插件…").FontSize(12.5).TextColor(accent)
		})
	})
}
