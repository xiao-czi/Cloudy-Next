package app

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"

	"netease-music-mygo/internal/music"
	"netease-music-mygo/internal/netease"
	"netease-music-mygo/internal/plugin"
)

// The QQ Music and Kugou source plugins are embedded at build time and
// unpacked under <userdata>/plugins/sources/<id> on first use. The
// "sources" parent has no plugin.json, so the normal plugin rack skips it.
//
//go:embed builtinplugins/qq/* builtinplugins/kugou/*
var builtinSourceFS embed.FS

const (
	sourceQQ    = "qq"
	sourceKugou = "kugou"
)

// sourceIDs are the plugin sources offered in 设置 › 插件 › 音源切换.
var sourceIDs = []string{"", sourceQQ, sourceKugou}

func sourceLabel(id string) string {
	switch normalizeSource(id) {
	case sourceQQ:
		return "QQ 音乐"
	case sourceKugou:
		return "酷狗音乐"
	default:
		return "网易云音乐"
	}
}

func normalizeSource(id string) string {
	switch strings.ToLower(strings.TrimSpace(id)) {
	case sourceQQ:
		return sourceQQ
	case sourceKugou:
		return sourceKugou
	default:
		return ""
	}
}

// sourcePluginRuntime keeps the loaded plugin runtimes of this app. Loading
// is lazy: if the listener stays on NetEase, no JavaScript runtime starts
// and startup stays fast.
type sourcePluginRuntime struct {
	mu       sync.Mutex
	plugins  map[string]*plugin.Plugin
	failures map[string]string
	secrets  *sourceSecretStore
}

// sourceSecretStore is the file-backed host.secrets for bundled plugins. It
// stores the same string keys plugin.SecretKey gives, in one JSON file under
// the plugins data folder.
type sourceSecretStore struct {
	mu   sync.Mutex
	path string
	m    map[string]string
}

func (s *sourceSecretStore) load() {
	if s.m != nil {
		return
	}
	s.m = map[string]string{}
	if s.path == "" {
		return
	}
	if b, err := os.ReadFile(s.path); err == nil {
		_ = json.Unmarshal(b, &s.m)
	}
}

func (s *sourceSecretStore) save() {
	if s.path == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(s.path), 0700)
	if b, err := json.Marshal(s.m); err == nil {
		_ = os.WriteFile(s.path, b, 0600)
	}
}

func (s *sourceSecretStore) Get(key string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.load()
	if v, ok := s.m[key]; ok {
		return []byte(v), nil
	}
	return nil, plugin.ErrSecretNotFound
}

func (s *sourceSecretStore) Set(key string, v []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.load()
	s.m[key] = string(v)
	s.save()
	return nil
}

func (s *sourceSecretStore) Delete(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.load()
	delete(s.m, key)
	s.save()
	return nil
}

func (a *app) activeSource() string { return normalizeSource(a.settings.SourcePlugin) }

func (a *app) hasPluginSource() bool { return a.activeSource() != "" }

// ensureBuiltinSource unpacks the embedded plugin files to the user's
// plugins/sources/<id> folder, updating them when the bundled version changes.
func ensureBuiltinSource(id string) (string, error) {
	id = normalizeSource(id)
	if id == "" {
		return "", fmt.Errorf("无效的音源：%s", id)
	}
	root := pluginRootFolder()
	if root == "" {
		return "", errors.New("找不到用户数据目录")
	}
	dir := filepath.Join(root, "sources", id)
	prefix := "builtinplugins/" + id
	entries, err := fs.ReadDir(builtinSourceFS, prefix)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		data, err := fs.ReadFile(builtinSourceFS, prefix+"/"+e.Name())
		if err != nil {
			return "", err
		}
		dst := filepath.Join(dir, e.Name())
		if old, err := os.ReadFile(dst); err == nil && string(old) == string(data) {
			continue
		}
		if err := os.WriteFile(dst, data, 0644); err != nil {
			return "", err
		}
	}
	return dir, nil
}

// sourcePlugin returns the loaded plugin for id, loading it on first use.
func (a *app) sourcePlugin(id string) (*plugin.Plugin, error) {
	id = normalizeSource(id)
	if id == "" {
		return nil, errors.New("未选择插件音源")
	}
	a.sources.mu.Lock()
	defer a.sources.mu.Unlock()
	if p := a.sources.plugins[id]; p != nil {
		return p, nil
	}
	if msg := a.sources.failures[id]; msg != "" {
		return nil, errors.New(msg)
	}
	fail := func(err error) (*plugin.Plugin, error) {
		msg := fmt.Sprintf("%s插件加载失败：%v", sourceLabel(id), err)
		if a.sources.failures == nil {
			a.sources.failures = map[string]string{}
		}
		a.sources.failures[id] = msg
		return nil, errors.New(msg)
	}
	dir, err := ensureBuiltinSource(id)
	if err != nil {
		return fail(err)
	}
	root := pluginRootFolder()
	dataDir := filepath.Join(root, "sources", ".data", id)
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		return fail(err)
	}
	if a.sources.secrets == nil {
		a.sources.secrets = &sourceSecretStore{path: filepath.Join(root, "sources", "secrets.json")}
	}
	ver := mygo.App.Version()
	if ver == "" {
		ver = "2.1.1"
	}
	plugin.SetAppVersion(ver)
	setupSourcePluginHost()
	sources := &music.Sources{}
	p, err := plugin.Load(dir, dataDir, plugin.Host{
		Sources:  sources,
		Secrets:  a.sources.secrets,
		Emit:     func(string, string, json.RawMessage) {},
		Language: func() string { return "zh-CN" },
	})
	if err != nil {
		return fail(err)
	}
	if a.sources.plugins == nil {
		a.sources.plugins = map[string]*plugin.Plugin{}
	}
	a.sources.plugins[id] = p
	return p, nil
}

func sourceHash(source, sourceID string) int64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(source))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(sourceID))
	// Negative IDs never collide with NetEase's positive song IDs and are
	// treated as "not a NetEase song" by existing local-file guards.
	return -int64(h.Sum64()&0x7fffffffffffffff) - 1
}

func (a *app) sourceTrack(p *plugin.Plugin, source string, tr music.Track) netease.Track {
	source = normalizeSource(source)
	if source == "" {
		source = p.Info().ID
	}
	t := netease.Track{
		ID:       sourceHash(source, tr.ID),
		Source:   source,
		SourceID: tr.ID,
		Name:     tr.Name,
		Duration: tr.Duration,
		Fee:      0,
	}
	if t.Duration <= 0 {
		t.Duration = 0
	}
	for _, ar := range tr.Artists {
		// Plugin artist ids are strings and have no NetEase page: ID 0
		// renders the artist as plain text rather than a dead link.
		t.Artists = append(t.Artists, netease.Artist{ID: 0, Name: ar.Name})
	}
	if len(t.Artists) == 0 {
		t.Artists = []netease.Artist{{Name: "未知歌手"}}
	}
	t.Album.Name = tr.Album.Name
	t.Album.PicURL = tr.Album.ImageURL
	if tr.Explicit {
		t.Mark = markExplicitForSource
	}
	return t
}

// markExplicitForSource mirrors netease's markExplicit without exporting it.
const markExplicitForSource = 1 << 20

// sourcePluginSearch searches the active source plugin for songs. Only
// tracks are supported for now; other tabs are hidden while a plugin source
// is selected.
func (a *app) sourcePluginSearch(query string, kind netease.SearchType, limit, offset int) (netease.SearchResult, error) {
	id := a.activeSource()
	p, err := a.sourcePlugin(id)
	if err != nil {
		return netease.SearchResult{}, err
	}
	if kind != netease.SearchSongs {
		return netease.SearchResult{}, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	res, err := p.Search(ctx, query, music.SearchTracks, limit, offset)
	if err != nil {
		return netease.SearchResult{}, fmt.Errorf("%s搜索失败：%w", sourceLabel(id), err)
	}
	out := netease.SearchResult{Total: res.Total}
	for _, tr := range res.Tracks {
		out.Songs = append(out.Songs, a.sourceTrack(p, id, tr))
	}
	if out.Total < len(out.Songs) {
		out.Total = len(out.Songs)
	}
	if res.More && out.Total == len(out.Songs) {
		out.Total = len(out.Songs) + 1
	}
	return out, nil
}

func pluginQuality(level string) string {
	switch level {
	case "standard":
		return "standard"
	case "lossless", "hires", "jyeffect", "vivid", "dolby", "jymaster":
		return "lossless"
	case "higher", "exhigh", "":
		return "high"
	default:
		return "high"
	}
}

func pluginStreamLevel(quality, asked string) string {
	switch strings.ToLower(strings.TrimSpace(quality)) {
	case "standard":
		return "standard"
	case "high", "higher":
		return "exhigh"
	case "lossless":
		return "lossless"
	case "hires", "hi-res":
		return "hires"
	}
	switch {
	case asked == "":
		return "exhigh"
	case asked == "higher":
		return "exhigh"
	default:
		return asked
	}
}

// sourceStream resolves a plugin track's stream for the player.
func (a *app) sourceStream(ctx context.Context, t netease.Track, level string) (*netease.Stream, error) {
	id := normalizeSource(t.Source)
	if id == "" || t.SourceID == "" {
		return nil, errors.New("缺少插件音源曲目信息")
	}
	p, err := a.sourcePlugin(id)
	if err != nil {
		return nil, err
	}
	st, err := p.Stream(ctx, t.SourceID, pluginQuality(level))
	if err != nil {
		return nil, fmt.Errorf("%s：%w", sourceLabel(id), err)
	}
	if st == nil || strings.TrimSpace(st.URL) == "" {
		return nil, fmt.Errorf("%s没有返回可播放的音频地址", sourceLabel(id))
	}
	typ := strings.ToLower(strings.TrimSpace(st.Type))
	if typ == "" {
		typ = "mp3"
	}
	headers := make(map[string]string, len(st.Headers))
	for k, v := range st.Headers {
		headers[k] = v
	}
	return &netease.Stream{
		URL:     st.URL,
		Type:    typ,
		Size:    st.Size,
		Level:   pluginStreamLevel(st.Quality, level),
		Headers: headers,
	}, nil
}

// sourceLyrics fetches a plugin track's lyrics as LRC/translation.
func (a *app) sourceLyrics(t netease.Track) (netease.LyricTexts, error) {
	id := normalizeSource(t.Source)
	if id == "" || t.SourceID == "" {
		return netease.LyricTexts{}, nil
	}
	p, err := a.sourcePlugin(id)
	if err != nil {
		return netease.LyricTexts{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	ly, err := p.Lyrics(ctx, t.SourceID)
	if err != nil || ly == nil {
		return netease.LyricTexts{}, err
	}
	return netease.LyricTexts{LRC: ly.LRC, Translation: ly.Translation, Roman: ly.Roman}, nil
}

// setSourcePlugin switches the active online source and clears NetEase
// search results so the next search uses the newly picked source.
func (a *app) setSourcePlugin(id string) {
	id = normalizeSource(id)
	if a.activeSource() == id {
		return
	}
	a.settings.SourcePlugin = id
	a.settings.save()
	clear(a.searches)
	a.settingsView.sourceMsg = ""
	a.settingsView.sourceCookie = ""
	a.settingsView.sourceToken = ""
	a.settingsView.sourceUserID = ""
	a.settingsView.sourceAccount = ""
	if c := a.settingsView.sourceLoginCancel; c != nil {
		if a.settingsView.sourceLoginMethod == "web" {
			closePluginWebSignIn()
		}
		c()
		a.settingsView.sourceLoginCancel = nil
	}
	a.settingsView.sourceLoginGen++
	a.settingsView.sourceLoginBusy = false
	a.settingsView.sourceLoginMethod = ""
	a.settingsView.sourceLoginText = ""
	a.settingsView.sourceLoginName = ""
	a.settingsView.sourceLoginScanned = false
	a.settingsView.sourceLoginImg = nil
	// Drop stale NetEase suggestions for the old source.
	a.suggestions = suggestState{gen: a.suggestions.gen + 1}
	if id != "" && a.route.page == pageSearch && a.route.kind != netease.SearchSongs {
		a.route.kind = netease.SearchSongs
	}
	if a.route.page == pageSearch && strings.TrimSpace(a.route.query) != "" {
		a.loadSearch(a.route, true)
	}
	a.toast = "已切换音源：" + sourceLabel(id)
	a.redraw()
}

// saveSourceCredentials stores the pasted cookie/token in the active plugin
// and reports the result in the settings row.
func (a *app) saveSourceCredentials(clear bool) {
	id := a.activeSource()
	if id == "" {
		return
	}
	cookie, token, userID := strings.TrimSpace(a.settingsView.sourceCookie), strings.TrimSpace(a.settingsView.sourceToken), strings.TrimSpace(a.settingsView.sourceUserID)
	if !clear && ((id == sourceQQ && cookie == "") || (id == sourceKugou && token == "")) {
		a.settingsView.sourceMsg = "请先粘贴 " + map[string]string{sourceQQ: "Cookie", sourceKugou: "Token"}[id]
		a.redraw()
		return
	}
	if a.settingsView.sourceBusy {
		return
	}
	a.settingsView.sourceBusy, a.settingsView.sourceMsg = true, "正在保存…"
	a.redraw()
	a.post(func() {
		go func() {
			p, err := a.sourcePlugin(id)
			msg := ""
			if err == nil {
				ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
				defer cancel()
				if clear {
					err = p.SetSetting("clearLogin", "")
					if id == sourceKugou {
						_ = p.SetSetting("token", "")
						_ = p.SetSetting("userid", "")
					}
					if err == nil {
						msg = "已清除登录凭据"
					}
				} else if id == sourceQQ {
					if err = p.SetSetting("cookie", cookie); err == nil {
						if status, aerr := p.Act(ctx, "checkStatus"); aerr == nil && strings.TrimSpace(status) != "" {
							msg = status
						} else {
							msg = "已保存 QQ 音乐 Cookie"
						}
					}
				} else {
					if err = p.SetSetting("token", token); err == nil {
						if userID != "" {
							err = p.SetSetting("userid", userID)
						}
					}
					if err == nil {
						msg = "已保存酷狗音乐 Token"
					}
				}
			}
			a.post(func() {
				a.settingsView.sourceBusy = false
				if err != nil {
					a.settingsView.sourceMsg = "保存失败：" + err.Error()
				} else {
					a.settingsView.sourceMsg = msg
					a.settingsView.sourceCookie, a.settingsView.sourceToken, a.settingsView.sourceUserID = "", "", ""
					a.settingsView.sourceAccount = ""
				}
				a.redraw()
			})
		}()
	})
}
