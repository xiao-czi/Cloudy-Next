package app

import (
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/music"
)

func TestSourceSwitchAndThanksRender(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settingsView.open, a.settingsView.tab, a.updates = true, settingsPlugins, true
	tt := ui.NewTester(a.view, 1000, 800)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	if !tt.HasText("音源切换") || !tt.HasText("当前在线音源") || !tt.HasText("QQ音乐") || !tt.HasText("酷狗音乐") {
		t.Fatal("plugin page has no source switch group")
	}
	a.setSourcePlugin(sourceQQ)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("QQ 音乐登录") || !tt.HasText("QQ 扫码") || !tt.HasText("网页登录") || !tt.HasText("未保存 Cookie") {
		t.Fatal("QQ login block missing")
	}
	a.setSourcePlugin(sourceKugou)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("酷狗音乐登录") || !tt.HasText("扫码登录") || !tt.HasText("未保存 Token") {
		t.Fatal("Kugou login block missing")
	}
	a.settingsView.tab = settingsAbout
	a.settingsView.query = "软件信息"
	a.updates = false
	tt.Frame()
	tt.Frame()
	if !tt.HasText("软件信息") || !tt.HasText("ysq-06") || !tt.HasText("cloudy-upstream-plugin-qq") {
		t.Fatal("about page lacks brief thanks in software info")
	}
}

func TestBundledSourcePluginsLoadAndStayOutOfRack(t *testing.T) {
	root := t.TempDir()
	oldRoot := pluginRootFolder
	pluginRootFolder = func() string { return root }
	defer func() { pluginRootFolder = oldRoot }()

	a := &app{}
	for _, id := range []string{sourceQQ, sourceKugou} {
		if _, err := ensureBuiltinSource(id); err != nil {
			t.Fatalf("%s extract: %v", id, err)
		}
		p, err := a.sourcePlugin(id)
		if err != nil {
			t.Fatalf("%s load: %v", id, err)
		}
		if got := normalizeSource(p.Info().ID); got != id {
			t.Fatalf("%s loaded as %q", id, got)
		}
		defer p.Close()
	}
	a.scanPlugins()
	for _, e := range a.plugins.entries {
		if e.Manifest.ID == sourceQQ || e.Manifest.ID == sourceKugou {
			t.Fatalf("%s leaked into the plugin rack", e.Manifest.ID)
		}
	}
	if _, err := filepath.Abs(filepath.Join(root, "sources")); err != nil {
		t.Fatal(err)
	}
}

func TestSourceTrackMapping(t *testing.T) {
	a := &app{}
	tr := a.sourceTrack(nil, sourceQQ, music.Track{
		ID:       "abc|def",
		Name:     "歌",
		Duration: 180000,
		Artists:  []music.Artist{{ID: "A1", Name: "甲"}},
		Album:    music.Album{Name: "专辑", ImageURL: "https://example.com/a.jpg"},
	})
	if tr.ID >= 0 || tr.Source != sourceQQ || tr.SourceID != "abc|def" {
		t.Fatalf("track mapping: %+v", tr)
	}
	if tr.Name != "歌" || tr.Duration != 180000 || len(tr.Artists) != 1 || tr.Artists[0].ID != 0 || tr.Artists[0].Name != "甲" || tr.Album.PicURL != "https://example.com/a.jpg" {
		t.Fatalf("track fields: %+v", tr)
	}
	if !tr.Playable() || !heartless(&tr) {
		t.Fatalf("plugin track playable=%v heartless=%v", tr.Playable(), heartless(&tr))
	}
	if same := a.sourceTrack(nil, sourceQQ, music.Track{ID: "abc|def"}); same.ID != tr.ID {
		t.Fatalf("source hash not stable: %d vs %d", same.ID, tr.ID)
	}
	if other := a.sourceTrack(nil, sourceKugou, music.Track{ID: "abc|def"}); other.ID == tr.ID {
		t.Fatal("sources share the same synthetic id")
	}
}

func TestPluginQualityMapping(t *testing.T) {
	cases := map[string]string{"standard": "standard", "higher": "high", "exhigh": "high", "lossless": "lossless", "hires": "lossless"}
	for asked, want := range cases {
		if got := pluginQuality(asked); got != want {
			t.Errorf("pluginQuality(%q) = %q, want %q", asked, got, want)
		}
	}
	if got := pluginStreamLevel("high", "exhigh"); got != "exhigh" {
		t.Errorf("stream level: %q", got)
	}
	if got := pluginStreamLevel("lossless", "exhigh"); got != "lossless" {
		t.Errorf("stream level: %q", got)
	}
}
