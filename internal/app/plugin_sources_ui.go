package app

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// settingsSourceGroup is the 音源切换 card under the plugin rack: pick
// NetEase (built in), QQ Music or Kugou, then sign in with the plugin's own
// QR / web sign-in (or paste a cookie/token by hand). It sits separately
// from third-party plugins so the built-in sources never mix with the rack.
func (a *app) settingsSourceGroup(k *settingsKit) {
	at := 0
	switch a.activeSource() {
	case sourceQQ:
		at = 1
	case sourceKugou:
		at = 2
	}
	k.group("音源切换", func() {
		k.row("当前在线音源", "选择搜索和播放使用的在线音源；网易云为内置，QQ 音乐和酷狗音乐由内置插件提供，与普通插件分开。切换后重新搜索即可。", func() {
			if k.pick("source-pick", "当前在线音源", &at, "网易云", "QQ音乐", "酷狗音乐") {
				a.setSourcePlugin(sourceIDs[at])
			}
		})
		active := a.activeSource()
		if active == sourceQQ || active == sourceKugou {
			k.block("音源登录 账号 Cookie Token 扫码 二维码 网页登录 保存 清除 退出", func() {
				a.sourceLoginBlock(k, active)
			})
		}
	})
}

func (a *app) sourceLoginBlock(k *settingsKit, id string) {
	c, ink := k.c, k.ink
	busy := a.settingsView.sourceBusy || a.settingsView.sourceLoginBusy
	ui.Column(c.Key("source-login")).Padding(12, 16, 14, 16).Gap(9).Children(func() {
		name := sourceLabel(id)
		ui.Text(c, name+"登录").FontSize(13.5).FontWeight(600).TextColor(ink.text)
		hint := "使用手机 QQ / 微信扫码，或在弹出的网页窗口中登录；登录成功后会自动保存凭据。部分歌曲需要会员账号才能播放。"
		if id == sourceKugou {
			hint = "使用酷狗音乐 App 扫码，或在弹出的酷狗网页窗口中登录；登录成功后会自动保存凭据。部分歌曲需要会员账号才能播放。"
		}
		ui.Text(c, hint).FontSize(12).TextColor(ink.muted).LineHeight(1.45)

		// 登录 buttons: the plugin's own sign-in ways.
		ui.Row(c.Key("source-login-ways")).Gap(8).AlignItems(ui.Center).Children(func() {
			if id == sourceQQ {
				if settingAction(c.Key("source-login-qq"), ink, a.pal.accent, "QQ 扫码", nil, busy, false).Clicked() {
					a.startSourceLogin("qq")
				}
				if settingAction(c.Key("source-login-wechat"), ink, a.pal.accent, "微信扫码", nil, busy, false).Clicked() {
					a.startSourceLogin("wechat")
				}
				if settingAction(c.Key("source-login-web"), ink, a.pal.accent, "网页登录", iconExternal, busy, false).Clicked() {
					a.startSourceLogin("web")
				}
			} else {
				if settingAction(c.Key("source-login-qr"), ink, a.pal.accent, "扫码登录", nil, busy, false).Clicked() {
					a.startSourceLogin("qr")
				}
				if settingAction(c.Key("source-login-web"), ink, a.pal.accent, "网页登录", iconExternal, busy, false).Clicked() {
					a.startSourceLogin("web")
				}
			}
		})
		ui.Row(c.Key("source-login-tools")).Gap(8).AlignItems(ui.Center).Children(func() {
			if settingAction(c.Key("source-check"), ink, a.pal.accent, "检查登录状态", nil, busy, false).Clicked() {
				a.checkSourceAccount()
			}
			if settingAction(c.Key("source-logout"), ink, a.pal.accent, "退出登录", nil, busy, false).Clicked() {
				a.saveSourceCredentials(true)
			}
		})

		if a.settingsView.sourceLoginBusy {
			a.sourceLoginLive(c, ink)
		}

		msg := a.settingsView.sourceMsg
		if msg == "" {
			if id == sourceQQ {
				msg = "未保存 Cookie 时只能搜索，播放需要先登录 QQ 音乐。"
			} else {
				msg = "未保存 Token 时只能搜索，播放需要先登录酷狗音乐。"
			}
		}
		ui.Row(c.Key("source-status")).Gap(6).AlignItems(ui.Center).Children(func() {
			if acc := a.settingsView.sourceAccount; acc != "" {
				ui.Text(c, "当前账号："+acc).FontSize(12).FontWeight(600).TextColor(ink.text)
			}
			ui.Text(c, msg).FontSize(12).TextColor(ink.muted).LineHeight(1.4)
		})

		ui.Text(c, "也可以手动填写登录凭据").FontSize(12).TextColor(ink.muted)
		if id == sourceQQ {
			a.sourceInput(c, ink, "source-cookie", "QQ 音乐 Cookie", "粘贴完整 Cookie（含 uin 和 qqmusic_key）", &a.settingsView.sourceCookie, &a.settingsView.sourceCookieBox)
		} else {
			a.sourceInput(c, ink, "source-token", "酷狗 Token", "粘贴 token", &a.settingsView.sourceToken, &a.settingsView.sourceTokenBox)
			a.sourceInput(c, ink, "source-userid", "酷狗 UserID", "粘贴 userid（可选）", &a.settingsView.sourceUserID, &a.settingsView.sourceUIDBox)
		}
		ui.Row(c.Key("source-actions")).Gap(8).AlignItems(ui.Center).Children(func() {
			if settingAction(c.Key("source-save"), ink, a.pal.accent, "保存凭据", nil, busy, false).Clicked() {
				a.saveSourceCredentials(false)
			}
			url := map[string]string{sourceQQ: "https://y.qq.com", sourceKugou: "https://www.kugou.com"}[id]
			if b := settingAction(c.Key("source-open"), ink, a.pal.accent, "打开官网", iconExternal, false, false); b.Clicked() {
				_ = mygo.Shell.OpenExternal(url)
			}
		})
	})
}

// sourceLoginLive is the waiting part of a native sign-in: the QR code,
// its instructions, scan state and a cancel button.
func (a *app) sourceLoginLive(c *ui.Context, ink paneInk) {
	ui.Column(c.Key("source-login-live")).Gap(8).Padding(10, 12).Radius(10).Background(white.Alpha(0.04)).Border(1, ink.line).Children(func() {
		if img := a.settingsView.sourceLoginImg; img != nil {
			ui.Box(c.Key("source-qr-frame")).Width(184).Height(184).Padding(8).Radius(12).Background(white).
				Border(1, ink.line).Shrink(0).Children(func() {
				ui.Image(c, img).Size(168, 168).Fit(ui.Contain)
			})
		}
		text := a.settingsView.sourceLoginText
		if a.settingsView.sourceLoginScanned {
			text = "已扫码，请在手机上确认登录"
			if a.settingsView.sourceLoginName != "" {
				text = "已扫码：" + a.settingsView.sourceLoginName + "，请在手机上确认登录"
			}
		}
		if text == "" {
			switch a.settingsView.sourceLoginMethod {
			case "web":
				text = "请在弹出的登录窗口中完成登录"
			case "check":
				text = "正在检查登录状态…"
			default:
				text = "正在获取登录二维码…"
			}
		}
		ui.Text(c, text).FontSize(12).TextColor(ink.text).LineHeight(1.4)
		ui.Row(c.Key("source-login-cancel-row")).Gap(8).AlignItems(ui.Center).Children(func() {
			if settingAction(c.Key("source-login-cancel"), ink, a.pal.accent, "取消登录", nil, false, false).Clicked() {
				a.cancelSourceLogin()
			}
		})
	})
}

func (a *app) sourceInput(c *ui.Context, ink paneInk, key, label, placeholder string, value *string, box *ui.Handle) {
	field := ui.Row(c.Key(key)).Height(36).PaddingX(10).Radius(9).AlignItems(ui.Center).
		Background(white.Alpha(0.06)).Border(1, ink.line)
	field.Children(func() {
		ui.TextInputBase(c.Key("in"), value).Bind(box).Grow(1).MinWidth(0).FontSize(12.5).
			Label(label).Placeholder(placeholder)
	})
}
