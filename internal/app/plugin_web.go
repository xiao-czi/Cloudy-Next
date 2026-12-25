package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"

	"netease-music-mygo/internal/music"
	"netease-music-mygo/internal/plugin"
)

var (
	errWebSignInClosed = errors.New("登录已取消")
	errWebSignInBusy   = errors.New("已有一个网页登录窗口开着，请先完成或关闭它")
)

// webSignIns lets one sign-in page show at a time, as they share what
// forgetWebPages forgets.
var webSignIns sync.Mutex

// webSignInWindow is the page currently open, so the settings page can
// close it when the listener cancels.
var (
	webSignInWindowMu sync.Mutex
	webSignInWindow   *mygo.Window
)

func closePluginWebSignIn() {
	webSignInWindowMu.Lock()
	w := webSignInWindow
	webSignInWindowMu.Unlock()
	if w != nil {
		w.Destroy()
	}
}

// forgetWebPages forgets whoever signed in on a page before: the pages are
// all sign-ins, and share one profile on disk. Left there, a session closes
// the next page before the listener can pick another account, and goes to
// whatever plugin asks for that site next. An older WebView2 can't clear
// what isn't a cookie.
func forgetWebPages() error {
	if mygo.App.ClearBrowsingData() == nil {
		return nil
	}
	return mygo.Cookies.Clear()
}

// pluginWebSignIn shows a page to sign in on, with nobody signed in, and
// answers its cookies. Copied from upstream Cloudy's plugin_web.go.
func pluginWebSignIn(o plugin.WebSignIn) (string, error) {
	if !mygo.WebViewAvailable() {
		return "", music.ErrUnsupported
	}
	site, err := url.Parse(o.CookiesOf)
	if err != nil {
		return "", err
	}
	page, err := url.Parse(o.URL)
	if err != nil {
		return "", err
	}
	if !webSignIns.TryLock() {
		return "", errWebSignInBusy
	}
	opened := false
	defer func() {
		if !opened {
			webSignIns.Unlock()
			return
		}
		// It takes seconds, which whoever signed in need not wait for.
		go func() {
			defer webSignIns.Unlock()
			if err := forgetWebPages(); err != nil {
				log.Printf("plugin %s: forgetting its sign-in page: %v", o.Plugin, err)
			}
		}()
	}()
	result, err := mygo.Dialog.Message(mygo.MessageOptions{
		Title:   "插件网页登录",
		Message: fmt.Sprintf("允许插件 %s 读取 %s 的登录 Cookie？", o.Plugin, site.Host),
		Detail:  "将打开 " + page.Host + "。登录后的会话会交给这个插件，窗口关闭后网页不再保留登录。",
		Buttons: []string{"取消", "允许"},
	})
	if err != nil {
		return "", err
	}
	if result.Button != 1 {
		return "", errWebSignInClosed
	}
	select {
	case <-o.Done:
		return "", errWebSignInClosed
	default:
	}
	if err := forgetWebPages(); err != nil {
		return "", err
	}
	opened = true
	w := mygo.NewWindow(mygo.WindowOptions{Title: o.Plugin + " · 登录", URL: o.URL, Width: 520, Height: 720, Page: mygo.PageOptions{UserAgent: o.UserAgent}})
	if w == nil {
		return "", errWebSignInClosed
	}
	webSignInWindowMu.Lock()
	webSignInWindow = w
	webSignInWindowMu.Unlock()
	defer func() {
		webSignInWindowMu.Lock()
		if webSignInWindow == w {
			webSignInWindow = nil
		}
		webSignInWindowMu.Unlock()
		w.Destroy()
	}()
	tick := time.NewTicker(500 * time.Millisecond)
	defer tick.Stop()
	timeout := time.NewTimer(5 * time.Minute)
	defer timeout.Stop()
	for {
		select {
		case <-o.Done:
			return "", errWebSignInClosed
		case <-timeout.C:
			return "", fmt.Errorf("登录超时：%w", context.DeadlineExceeded)
		case <-tick.C:
			if w.IsDestroyed() {
				return "", errWebSignInClosed
			}
			cookies, err := mygo.Cookies.List(mygo.CookieFilter{URL: o.CookiesOf})
			if err != nil {
				return "", err
			}
			seen := map[string]bool{}
			var pairs []string
			for _, c := range cookies {
				seen[c.Name] = c.Value != ""
				pairs = append(pairs, c.Name+"="+c.Value)
			}
			ready := true
			for _, k := range o.Until {
				ready = ready && seen[k]
			}
			if ready {
				return strings.Join(pairs, "; "), nil
			}
		}
	}
}

// setupSourcePluginHost wires the plugin host hooks (web sign-in and
// opening pages in the system browser) before a source plugin starts.
func setupSourcePluginHost() {
	plugin.SetWebSignIn(pluginWebSignIn)
	plugin.SetOpenURL(func(u string) error { return mygo.Shell.OpenExternal(u) })
}
