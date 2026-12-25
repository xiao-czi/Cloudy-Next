package app

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func writeTestPlugin(t *testing.T, dir, id, name, version string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	man := `{"id":"` + id + `","name":"` + name + `","version":"` + version + `","main":"index.js","permissions":{"network":["api.example.com"]}}`
	if err := os.WriteFile(filepath.Join(dir, "plugin.json"), []byte(man), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "index.js"), []byte("export function search() { return { tracks: [] } }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestPluginInstallFolderAndHideBuiltin(t *testing.T) {
	root := t.TempDir()
	old := pluginRootFolder
	pluginRootFolder = func() string { return root }
	defer func() { pluginRootFolder = old }()

	src := filepath.Join(t.TempDir(), "demo")
	writeTestPlugin(t, src, "demo", "示例音源", "1.0.0")
	a := &app{}
	a.plugins.scanned = false
	p, err := installPluginFiles(src)
	if err != nil {
		t.Fatal(err)
	}
	if p.Manifest.ID != "demo" || p.Dir != filepath.Join(root, "demo") {
		t.Fatalf("installed %+v", p)
	}
	if _, err := os.Stat(filepath.Join(root, "demo", "index.js")); err != nil {
		t.Fatal("plugin files not copied:", err)
	}
	visible := a.visiblePlugins()
	if len(visible) != 1 || visible[0].Manifest.ID != "demo" {
		t.Fatalf("visible plugins = %+v", visible)
	}
	for _, p := range visible {
		if p.Manifest.ID == "netease" {
			t.Fatal("bundled NetEase must be hidden from the plugin page")
		}
	}
	if _, err := installPluginFiles(src); err != nil {
		t.Fatalf("reinstall: %v", err)
	}
	// A plugin claiming the built-in id is refused.
	bad := filepath.Join(t.TempDir(), "netease")
	writeTestPlugin(t, bad, "netease", "假网易云", "1.0.0")
	if _, err := installPluginFiles(bad); err == nil {
		t.Fatal("netease id should be reserved for the bundled plugin")
	}
}

func TestPluginInstallZipAndUninstall(t *testing.T) {
	root := t.TempDir()
	old := pluginRootFolder
	pluginRootFolder = func() string { return root }
	defer func() { pluginRootFolder = old }()

	zipPath := filepath.Join(t.TempDir(), "pack.zip")
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for name, body := range map[string]string{
		"pack/plugin.json": `{"id":"zipped","name":"压缩包音源","version":"0.2.0","main":"index.js"}`,
		"pack/index.js":    "export const x = 1\n",
	} {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	f.Close()

	p, err := installPluginZipFiles(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	if p.Manifest.ID != "zipped" {
		t.Fatalf("got %+v", p)
	}
	if _, err := readPluginManifest(p.Dir); err != nil {
		t.Fatalf("installed zip manifest: %v", err)
	}
}
