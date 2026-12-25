package app

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
)

// pluginManager keeps the third-party source plugins installed under the
// user's data folder. NetEase itself is built into this fork: it is the
// bundled default plugin, so it never appears in the plugin page (and an
// external plugin may not take its id).
type pluginManager struct {
	root    string
	entries []pluginEntry
	scanned bool
}

type pluginNetwork struct {
	Network []string `json:"network"`
}

type pluginManifest struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Version     string         `json:"version"`
	Main        string         `json:"main"`
	Description string         `json:"description"`
	Repo        string         `json:"repo"`
	Author      string         `json:"author"`
	Icon        string         `json:"icon"`
	Color       string         `json:"color"`
	Playback    string         `json:"playback"`
	Permissions pluginNetwork  `json:"permissions"`
	Cloudy      map[string]any `json:"cloudy"`
}

type pluginEntry struct {
	Manifest pluginManifest
	Dir      string
	Source   string
	Official bool
	Hidden   bool
}

var pluginIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{1,48}$`)

// builtinPlugin is NetEase, factory-bundled. It is deliberately hidden from
// the plugin rack and details.
func builtinPlugin() pluginEntry {
	return pluginEntry{
		Manifest: pluginManifest{ID: "netease", Name: "网易云音乐", Version: "2.1.1", Main: "builtin"},
		Source:   "内置",
		Official: true,
		Hidden:   true,
	}
}

var pluginRootFolder = pluginsRoot

func pluginsRoot() string {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil || dir == "" {
		return ""
	}
	return filepath.Join(dir, "plugins")
}

// scanPlugins reads the manifests under the plugins folder. The bundled
// NetEase entry is kept in memory but marked hidden.
func (a *app) scanPlugins() {
	root := pluginRootFolder()
	m := &a.plugins
	if m.root == root && m.scanned {
		return
	}
	m.root = root
	m.scanned = true
	m.entries = m.entries[:0]
	m.entries = append(m.entries, builtinPlugin())
	if root == "" {
		return
	}
	dirs, err := os.ReadDir(root)
	if err != nil {
		return
	}
	for _, d := range dirs {
		if !d.IsDir() || strings.HasPrefix(d.Name(), ".") {
			continue
		}
		dir := filepath.Join(root, d.Name())
		man, err := readPluginManifest(dir)
		if err != nil || man.ID == "netease" {
			continue
		}
		m.entries = append(m.entries, pluginEntry{Manifest: man, Dir: dir, Source: pluginSource(man, dir)})
	}
	slices.SortFunc(m.entries, func(a, b pluginEntry) int {
		if a.Hidden != b.Hidden {
			if a.Hidden {
				return 1
			}
			return -1
		}
		return strings.Compare(strings.ToLower(a.Manifest.Name), strings.ToLower(b.Manifest.Name))
	})
}

// visiblePlugins are the ones the plugin page shows: everything but the
// bundled NetEase.
func (a *app) visiblePlugins() []pluginEntry {
	a.scanPlugins()
	var out []pluginEntry
	for _, p := range a.plugins.entries {
		if !p.Hidden {
			out = append(out, p)
		}
	}
	return out
}

func pluginSource(man pluginManifest, dir string) string {
	if s := strings.TrimSpace(man.Repo); s != "" {
		return s
	}
	if s := strings.TrimSpace(man.Author); s != "" {
		return s
	}
	return dir
}

func readPluginManifest(dir string) (pluginManifest, error) {
	var man pluginManifest
	b, err := os.ReadFile(filepath.Join(dir, "plugin.json"))
	if err != nil {
		return man, err
	}
	if err := json.Unmarshal(b, &man); err != nil {
		return man, err
	}
	if man.ID == "" || man.Name == "" {
		return man, errors.New("plugin.json 缺少 id 或 name")
	}
	if man.Main == "" {
		man.Main = "index.js"
	}
	if !pluginIDPattern.MatchString(man.ID) {
		return man, errors.New("插件标识只能包含小写字母、数字、点和横线")
	}
	if info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(man.Main))); err != nil || info.IsDir() {
		return man, errors.New("找不到插件主文件 " + man.Main)
	}
	return man, nil
}

// pluginState is how a plugin runs: on, matching, or off.
func (a *app) pluginState(id string) string {
	st := a.settings.PluginStates[id]
	switch st {
	case "on", "matching", "off":
		return st
	}
	return "on"
}

func (a *app) setPluginState(id, state string) {
	if a.settings.PluginStates == nil {
		a.settings.PluginStates = map[string]string{}
	}
	if state == "on" {
		delete(a.settings.PluginStates, id)
	} else {
		a.settings.PluginStates[id] = state
	}
	a.changed()
}

func (a *app) pluginByID(id string) (pluginEntry, bool) {
	for _, p := range a.visiblePlugins() {
		if p.Manifest.ID == id {
			return p, true
		}
	}
	return pluginEntry{}, false
}

// installPluginFiles copies a plugin folder into the plugins directory. It
// only touches the disk, so it may run off the UI thread.
func installPluginFiles(src string) (pluginEntry, error) {
	var out pluginEntry
	man, err := readPluginManifest(src)
	if err != nil {
		return out, err
	}
	if man.ID == "netease" {
		return out, errors.New("网易云音乐已经内置，不需要也不能安装同名插件")
	}
	root := pluginRootFolder()
	if root == "" {
		return out, errors.New("找不到用户数据目录")
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return out, err
	}
	stage, err := os.MkdirTemp(root, ".staging-")
	if err != nil {
		return out, err
	}
	defer os.RemoveAll(stage)
	if err := copyPluginTree(src, stage); err != nil {
		return out, err
	}
	// Re-read the staged manifest: what is installed is what was copied.
	if _, err := readPluginManifest(stage); err != nil {
		return out, err
	}
	target := filepath.Join(root, man.ID)
	if err := replacePluginDir(stage, target); err != nil {
		return out, err
	}
	return pluginEntry{Manifest: man, Dir: target, Source: pluginSource(man, target)}, nil
}

func (a *app) finishPluginInstall(p pluginEntry) {
	a.plugins.scanned = false
	a.scanPlugins()
	a.settingsView.pluginSel = p.Manifest.ID
	a.settingsView.pluginErr = ""
	a.toast = "已安装插件「" + p.Manifest.Name + "」"
	a.redraw()
}

func replacePluginDir(stage, target string) error {
	backup := target + ".old"
	_ = os.RemoveAll(backup)
	if _, err := os.Stat(target); err == nil {
		if err := os.Rename(target, backup); err != nil {
			return err
		}
	}
	if err := os.Rename(stage, target); err != nil {
		_ = os.Rename(backup, target)
		return err
	}
	_ = os.RemoveAll(backup)
	return nil
}

func copyPluginTree(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil || rel == "." {
			return err
		}
		if rel == ".git" || strings.HasPrefix(rel, ".git"+string(os.PathSeparator)) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		out := filepath.Join(dst, rel)
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if d.IsDir() {
			return os.MkdirAll(out, 0o755)
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return err
		}
		f, err := os.Create(out)
		if err != nil {
			return err
		}
		_, cpErr := io.Copy(f, in)
		clErr := f.Close()
		if cpErr != nil {
			return cpErr
		}
		return clErr
	})
}

// installPluginZip extracts a plugin zip to a temporary folder and installs
// the folder that holds plugin.json.
func installPluginZipFiles(path string) (pluginEntry, error) {
	tmp, err := os.MkdirTemp("", "cloudy-plugin-")
	if err != nil {
		return pluginEntry{}, err
	}
	defer os.RemoveAll(tmp)
	if err := extractPluginZip(path, tmp); err != nil {
		return pluginEntry{}, err
	}
	dir, err := findPluginRoot(tmp)
	if err != nil {
		return pluginEntry{}, err
	}
	return installPluginFiles(dir)
}

func extractPluginZip(path, dst string) error {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return errors.New("无法打开 zip：" + err.Error())
	}
	defer zr.Close()
	var total int64
	count := 0
	for _, f := range zr.File {
		name := filepath.FromSlash(f.Name)
		if filepath.IsAbs(name) || name == "" {
			continue
		}
		clean := filepath.Clean(name)
		if clean == ".." || strings.HasPrefix(clean, ".."+string(os.PathSeparator)) {
			return errors.New("zip 包含不安全的路径")
		}
		out := filepath.Join(dst, clean)
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(out, 0o755); err != nil {
				return err
			}
			continue
		}
		if f.Mode()&os.ModeSymlink != 0 {
			continue
		}
		count++
		if count > 5000 {
			return errors.New("zip 里文件太多")
		}
		total += int64(f.UncompressedSize64)
		if total > 256<<20 {
			return errors.New("zip 解压后超过 256 MB")
		}
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		w, err := os.Create(out)
		if err != nil {
			rc.Close()
			return err
		}
		_, cpErr := io.CopyN(w, rc, 64<<20)
		rc.Close()
		clErr := w.Close()
		if cpErr != nil && cpErr != io.EOF {
			return cpErr
		}
		if clErr != nil {
			return clErr
		}
	}
	return nil
}

func findPluginRoot(dir string) (string, error) {
	if _, err := readPluginManifest(dir); err == nil {
		return dir, nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	var dirs []string
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), "__MACOSX") {
			dirs = append(dirs, filepath.Join(dir, e.Name()))
		}
	}
	for _, d := range dirs {
		if _, err := readPluginManifest(d); err == nil {
			return d, nil
		}
	}
	if len(dirs) == 1 {
		var sub []string
		if es, err := os.ReadDir(dirs[0]); err == nil {
			for _, e := range es {
				if e.IsDir() && !strings.HasPrefix(e.Name(), "__MACOSX") {
					sub = append(sub, filepath.Join(dirs[0], e.Name()))
				}
			}
		}
		for _, d := range sub {
			if _, err := readPluginManifest(d); err == nil {
				return d, nil
			}
		}
	}
	return "", errors.New("这个压缩包里没有找到 plugin.json")
}

func (a *app) uninstallPlugin(id string) error {
	p, ok := a.pluginByID(id)
	if !ok {
		return errors.New("找不到这个插件")
	}
	if err := os.RemoveAll(p.Dir); err != nil {
		return err
	}
	if a.settings.PluginStates != nil {
		delete(a.settings.PluginStates, id)
	}
	if a.settingsView.pluginSel == id {
		a.settingsView.pluginSel = ""
	}
	a.plugins.scanned = false
	a.changed()
	a.scanPlugins()
	return nil
}

var choosePluginFolder = func(parent *mygo.Window, title, start string) (string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: parent, Title: title, DefaultPath: start, ButtonLabel: "选择",
		Directory: true,
	})
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return paths[0], nil
}

var choosePluginZip = func(parent *mygo.Window) (string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: parent, Title: "选择插件压缩包", ButtonLabel: "选择",
		Filters: []mygo.FileFilter{{Name: "插件压缩包", Extensions: []string{"zip"}}},
	})
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return paths[0], nil
}

func (a *app) installPluginZipNow() {
	if a.settingsView.pluginGHBusy {
		return
	}
	a.settingsView.pluginErr = ""
	win := a.win
	go func() {
		path, err := choosePluginZip(win)
		if err != nil || path == "" {
			return
		}
		p, err := installPluginZipFiles(path)
		a.post(func() {
			if err != nil {
				a.settingsView.pluginErr = "安装失败：" + err.Error()
				a.redraw()
				return
			}
			a.finishPluginInstall(p)
		})
	}()
}

func (a *app) installPluginFolderNow() {
	if a.settingsView.pluginGHBusy {
		return
	}
	a.settingsView.pluginErr = ""
	win := a.win
	go func() {
		dir, err := choosePluginFolder(win, "选择插件文件夹", pluginsRoot())
		if err != nil || dir == "" {
			return
		}
		p, err := installPluginFiles(dir)
		a.post(func() {
			if err != nil {
				a.settingsView.pluginErr = "安装失败：" + err.Error()
				a.redraw()
				return
			}
			a.finishPluginInstall(p)
		})
	}()
}

// installPluginGitHub downloads the first .zip asset of a repository's
// latest GitHub release and installs it.
func (a *app) installPluginGitHub(repo string) {
	repo = normalizeGitHubRepo(repo)
	if repo == "" {
		a.settingsView.pluginErr = "请填写 GitHub 仓库地址，例如 nya-owo/cloudy-netease"
		return
	}
	if a.settingsView.pluginGHBusy {
		return
	}
	a.settingsView.pluginGHBusy = true
	a.settingsView.pluginErr = ""
	go func() {
		url, err := latestReleaseZip(repo)
		if err == nil {
			var tmp string
			tmp, err = downloadPluginZip(url)
			if err == nil {
				defer os.Remove(tmp)
				var p pluginEntry
				p, err = installPluginZipFiles(tmp)
				if err == nil {
					a.post(func() {
						a.settingsView.pluginGHBusy = false
						a.settingsView.pluginGH = false
						a.settingsView.pluginGHRepo = ""
						a.finishPluginInstall(p)
					})
					return
				}
			}
		}
		a.post(func() {
			a.settingsView.pluginGHBusy = false
			a.settingsView.pluginErr = "安装失败：" + err.Error()
			a.redraw()
		})
	}()
}

func normalizeGitHubRepo(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "https://")
	s = strings.TrimPrefix(s, "http://")
	s = strings.TrimPrefix(s, "github.com/")
	s = strings.TrimPrefix(s, "www.github.com/")
	s = strings.TrimSuffix(s, "/")
	s = strings.TrimSuffix(s, ".git")
	parts := strings.Split(s, "/")
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		return ""
	}
	return parts[0] + "/" + parts[1]
}

func latestReleaseZip(repo string) (string, error) {
	client := &http.Client{Timeout: 20 * time.Second}
	req, err := http.NewRequest("GET", "https://api.github.com/repos/"+repo+"/releases/latest", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "cloudy-fork")
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := client.Do(req)
	if err != nil {
		return "", errors.New("连不上 GitHub：" + err.Error())
	}
	defer resp.Body.Close()
	if resp.StatusCode == 404 {
		return "", errors.New("仓库没有发布 Release")
	}
	if resp.StatusCode/100 != 2 {
		return "", fmt.Errorf("GitHub 返回 %d", resp.StatusCode)
	}
	var rel struct {
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&rel); err != nil {
		return "", err
	}
	for _, asset := range rel.Assets {
		if strings.HasSuffix(strings.ToLower(asset.Name), ".zip") {
			return asset.URL, nil
		}
	}
	return "", errors.New("最新 Release 里没有 zip 插件包")
}

func downloadPluginZip(url string) (string, error) {
	client := &http.Client{Timeout: 60 * time.Second}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "cloudy-fork")
	resp, err := client.Do(req)
	if err != nil {
		return "", errors.New("下载失败：" + err.Error())
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return "", fmt.Errorf("下载失败：HTTP %d", resp.StatusCode)
	}
	f, err := os.CreateTemp("", "cloudy-plugin-*.zip")
	if err != nil {
		return "", err
	}
	name := f.Name()
	if _, err := io.Copy(f, io.LimitReader(resp.Body, 256<<20)); err != nil {
		f.Close()
		os.Remove(name)
		return "", err
	}
	if err := f.Close(); err != nil {
		os.Remove(name)
		return "", err
	}
	return name, nil
}
