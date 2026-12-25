package app

import (
	"context"
	"encoding/base64"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"strings"
	"time"

	"rsc.io/qr"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/music"
)

const (
	pluginQRScale = 5 // pixels per module in the QR bitmap
	pluginQRQuiet = 3 // quiet zone in modules
	pluginQRMax   = 8 << 20
)

// qrCodeBitmap turns a QR code into a crisp white-background bitmap for
// the settings page.
func qrCodeBitmap(code *qr.Code) *ui.Bitmap {
	n := code.Size
	side := (n + 2*pluginQRQuiet) * pluginQRScale
	img := image.NewRGBA(image.Rect(0, 0, side, side))
	draw.Draw(img, img.Bounds(), image.White, image.Point{}, draw.Src)
	black := color.RGBA{0x14, 0x14, 0x16, 0xff}
	for y := range n {
		for x := range n {
			if !code.Black(x, y) {
				continue
			}
			x0 := (x + pluginQRQuiet) * pluginQRScale
			y0 := (y + pluginQRQuiet) * pluginQRScale
			draw.Draw(img, image.Rect(x0, y0, x0+pluginQRScale, y0+pluginQRScale), image.NewUniform(black), image.Point{}, draw.Src)
		}
	}
	return ui.NewBitmap(img)
}

// decodePluginQRImage decodes a plugin's base64 PNG/JPEG QR picture into a
// bitmap; anything invalid is ignored and simply shows no code.
func decodePluginQRImage(s string) *ui.Bitmap {
	s = strings.TrimSpace(s)
	if head, data, ok := strings.Cut(s, ","); ok {
		if !strings.HasPrefix(head, "data:image/") || !strings.HasSuffix(head, ";base64") {
			return nil
		}
		s = data
	}
	if s == "" || len(s) > pluginQRMax {
		return nil
	}
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil || len(b) > pluginQRMax {
		return nil
	}
	bmp, err := ui.DecodeBitmap(b)
	if err != nil {
		return nil
	}
	return bmp
}

// applySourceLoginPrompt shows what the plugin's signIn asked for: a QR
// code, a picture of one, or how the scan is going.
func (a *app) applySourceLoginPrompt(gen int, pr music.SignInPrompt) {
	if gen != a.settingsView.sourceLoginGen {
		return
	}
	if pr.QR != "" {
		if code, err := qr.Encode(pr.QR, qr.M); err == nil {
			a.settingsView.sourceLoginImg = qrCodeBitmap(code)
			a.settingsView.sourceLoginScanned = false
		}
	}
	if pr.QRImage != "" {
		if bmp := decodePluginQRImage(pr.QRImage); bmp != nil {
			a.settingsView.sourceLoginImg = bmp
			a.settingsView.sourceLoginScanned = false
		}
	}
	if pr.Scanned {
		a.settingsView.sourceLoginScanned = true
	}
	if pr.Name != "" {
		a.settingsView.sourceLoginName = pr.Name
	}
	if pr.Text != "" {
		a.settingsView.sourceLoginText = pr.Text
	}
	a.redraw()
}

// startSourceLogin starts the plugin's native sign-in: QQ扫码 (method qq),
// 微信扫码 (method wechat), 酷狗扫码 (method qr -> empty method), or the
// plugin's web-sign-in page (method web).
func (a *app) startSourceLogin(method string) {
	id := a.activeSource()
	if id == "" || a.settingsView.sourceBusy || a.settingsView.sourceLoginBusy {
		return
	}
	if a.settingsView.sourceLoginCancel != nil {
		a.settingsView.sourceLoginCancel()
	}
	gen := a.settingsView.sourceLoginGen + 1
	ctx, cancel := context.WithCancel(context.Background())
	a.settingsView.sourceLoginGen = gen
	a.settingsView.sourceLoginCancel = cancel
	a.settingsView.sourceLoginBusy = true
	a.settingsView.sourceLoginMethod = method
	a.settingsView.sourceLoginText = ""
	a.settingsView.sourceLoginName = ""
	a.settingsView.sourceLoginScanned = false
	a.settingsView.sourceLoginImg = nil
	a.settingsView.sourceAccount = ""
	if method == "web" {
		a.settingsView.sourceMsg = "正在打开网页登录窗口…"
	} else {
		a.settingsView.sourceMsg = "正在获取登录二维码…"
	}
	a.redraw()
	go func() {
		p, err := a.sourcePlugin(id)
		var acct *music.Account
		if err == nil {
			if method == "web" && id == sourceKugou {
				a.post(func() {
					if gen == a.settingsView.sourceLoginGen {
						a.settingsView.sourceLoginText = "请在弹出的酷狗网页窗口中登录"
						a.redraw()
					}
				})
				err = p.SetSetting("webLogin", "true")
				if err == nil {
					actx, acancel := context.WithTimeout(context.Background(), 10*time.Second)
					acct, _ = p.Account(actx)
					acancel()
				}
			} else {
				goMethod := method
				if id == sourceKugou && method == "qr" {
					goMethod = ""
				}
				acct, err = p.SignInWith(ctx, goMethod, func(pr music.SignInPrompt) {
					a.post(func() { a.applySourceLoginPrompt(gen, pr) })
				})
			}
		}
		a.post(func() {
			if gen != a.settingsView.sourceLoginGen {
				return
			}
			a.settingsView.sourceLoginBusy = false
			a.settingsView.sourceLoginCancel = nil
			a.settingsView.sourceLoginImg = nil
			a.settingsView.sourceLoginScanned = false
			a.settingsView.sourceLoginMethod = ""
			if err != nil {
				text := err.Error()
				if errors.Is(err, context.Canceled) || errors.Is(err, errWebSignInClosed) ||
					strings.Contains(text, "取消") || strings.Contains(text, "关闭") {
					a.settingsView.sourceMsg = "已取消登录"
				} else {
					a.settingsView.sourceMsg = "登录失败：" + text
				}
			} else {
				name := ""
				if acct != nil {
					name = strings.TrimSpace(acct.Name)
				}
				if name != "" {
					a.settingsView.sourceAccount = name
					a.settingsView.sourceMsg = "登录成功：" + name
				} else {
					a.settingsView.sourceMsg = "登录成功，已保存登录凭据"
				}
				a.settingsView.sourceLoginText = ""
				a.settingsView.sourceLoginName = ""
				a.settingsView.sourceCookie, a.settingsView.sourceToken, a.settingsView.sourceUserID = "", "", ""
			}
			a.redraw()
		})
	}()
}

// cancelSourceLogin stops a sign-in that is waiting for a scan or a page.
func (a *app) cancelSourceLogin() {
	web := a.settingsView.sourceLoginMethod == "web"
	a.settingsView.sourceLoginGen++
	if c := a.settingsView.sourceLoginCancel; c != nil {
		c()
		a.settingsView.sourceLoginCancel = nil
	}
	if web {
		closePluginWebSignIn()
	}
	a.settingsView.sourceLoginBusy = false
	a.settingsView.sourceLoginMethod = ""
	a.settingsView.sourceLoginImg = nil
	a.settingsView.sourceLoginScanned = false
	a.settingsView.sourceLoginText = ""
	a.settingsView.sourceLoginName = ""
	a.settingsView.sourceMsg = "已取消登录"
	a.redraw()
}

// checkSourceAccount asks the plugin who is signed in, without changing
// anything, and shows the answer.
func (a *app) checkSourceAccount() {
	id := a.activeSource()
	if id == "" || a.settingsView.sourceBusy || a.settingsView.sourceLoginBusy {
		return
	}
	gen := a.settingsView.sourceLoginGen + 1
	a.settingsView.sourceLoginGen = gen
	a.settingsView.sourceLoginBusy = true
	a.settingsView.sourceLoginMethod = "check"
	a.settingsView.sourceLoginText = "正在检查登录状态…"
	a.settingsView.sourceLoginImg = nil
	a.settingsView.sourceLoginScanned = false
	a.settingsView.sourceMsg = "正在检查登录状态…"
	a.redraw()
	go func() {
		p, err := a.sourcePlugin(id)
		var acct *music.Account
		status := ""
		if err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			acct, err = p.Account(ctx)
			if err == nil && acct == nil {
				status, _ = p.Act(ctx, "checkStatus")
			}
			cancel()
		}
		a.post(func() {
			if gen != a.settingsView.sourceLoginGen {
				return
			}
			a.settingsView.sourceLoginBusy = false
			a.settingsView.sourceLoginMethod = ""
			a.settingsView.sourceLoginText = ""
			if err != nil {
				a.settingsView.sourceMsg = "检查失败：" + err.Error()
			} else if acct != nil {
				name := strings.TrimSpace(acct.Name)
				if name == "" {
					name = acct.ID
				}
				a.settingsView.sourceAccount = name
				if name != "" {
					a.settingsView.sourceMsg = "已登录：" + name
				} else {
					a.settingsView.sourceMsg = "已登录"
				}
			} else if strings.TrimSpace(status) != "" {
				a.settingsView.sourceMsg = strings.TrimSpace(status)
				a.settingsView.sourceAccount = ""
			} else {
				a.settingsView.sourceAccount = ""
				a.settingsView.sourceMsg = "当前未登录，请扫码或网页登录"
			}
			a.redraw()
		})
	}()
}
