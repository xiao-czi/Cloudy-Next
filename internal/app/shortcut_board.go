package app

import (
	"fmt"
	"runtime"
	"strings"

	"github.com/egoist/mygo/ui"
)

// A boardKey is a key of the keyboard drawn: its name in a combination, what
// is on it where that is not its name, and its width out of the 60 of a row.
type boardKey struct {
	name, shown string
	span        int
}

// keyBoard is the keyboard, a row of function keys over it where one of them
// is used (boardFKeys).
var keyBoard = func() [][]boardKey {
	plain := func(names string) []boardKey {
		var out []boardKey
		for _, n := range strings.Fields(names) {
			out = append(out, boardKey{n, n, 4})
		}
		return out
	}
	row := func(parts ...[]boardKey) []boardKey {
		var out []boardKey
		for _, p := range parts {
			out = append(out, p...)
		}
		return out
	}
	one := func(name, shown string, span int) []boardKey { return []boardKey{{name, shown, span}} }
	alt, super := "Alt", "Win"
	switch runtime.GOOS {
	case "darwin":
		alt, super = "Option", "Cmd"
	case "linux":
		super = "Super"
	}
	return [][]boardKey{
		row(plain("` 1 2 3 4 5 6 7 8 9 0 - ="), one("Backspace", "Back", 8)),
		row(one("Tab", "Tab", 6), plain("Q W E R T Y U I O P [ ]"), one("\\", "\\", 6)),
		row(one("", "Caps", 7), plain("A S D F G H J K L ; '"), one("Enter", "Enter", 9)),
		row(one("Shift", "Shift", 8), plain("Z X C V B N M , . /"), one("", "Fn", 4), one("Up", "↑", 4), one("Delete", "Del", 4)),
		row(one("Ctrl", "Ctrl", 5), one("Super", super, 5), one("Alt", alt, 5), one("Space", "Space", 25), one("Alt", alt, 4), one("", "Menu", 4),
			one("Left", "←", 4), one("Down", "↓", 4), one("Right", "→", 4)),
	}
}()

var boardFKeys = func() []boardKey {
	var out []boardKey
	for i := range 12 {
		n := fmt.Sprint("F", i+1)
		out = append(out, boardKey{n, n, 5})
	}
	return out
}()

// shortcutCaps are what the actions are called on a key.
var shortcutCaps = map[string]string{
	"play": "播放", "next": "下一首", "prev": "上一首", "volume-up": "音量+", "volume-down": "音量-",
	"mute": "静音", "again": "重听", "like": "喜欢", "show": "窗口", "desk": "歌词", "desk-lock": "锁歌词",
}

// splitKeys is a combination's modifiers, as Ctrl+Alt, and its key.
func splitKeys(keys string) (mods, key string) {
	if i := strings.LastIndex(keys, "+"); i > 0 {
		return keys[:i], keys[i+1:]
	}
	return "", keys
}

// shortcutShown is the combination the app uses for act, and whether it is
// registered now. A default is shown even when the global keys are off or it
// is unregistered, so the keyboard still reflects what the app listens for,
// dimmed.
func (a *app) shortcutShown(act shortcutAction) (string, bool) {
	custom := strings.TrimSpace(a.settings.Shortcuts[act.id])
	if custom == shortcutOff {
		return "", false
	}
	if custom != "" {
		return custom, a.settings.GlobalKeys && strings.EqualFold(a.keys.bound[act.id], custom)
	}
	if a.settings.GlobalKeys && a.keys.bound[act.id] != "" {
		return a.keys.bound[act.id], true
	}
	if len(act.keys) > 0 {
		return act.keys[0], false
	}
	return "", false
}

// shortcutLayers are the modifiers the keyboard is shown with: the two the
// defaults have, then any other an action was given, none of them (a
// function key alone) last.
func (a *app) shortcutLayers() []string {
	layers := []string{"Ctrl+Alt", "Ctrl+Alt+Shift"}
	alone := false
	for _, act := range shortcutActions {
		key, _ := a.shortcutShown(act)
		if key == "" {
			continue
		}
		mods, _ := splitKeys(key)
		if mods == "" {
			alone = true
			continue
		}
		found := false
		for _, l := range layers {
			if l == mods {
				found = true
				break
			}
		}
		if !found {
			layers = append(layers, mods)
		}
	}
	if alone {
		layers = append(layers, "")
	}
	return layers
}

// layerName is a layer as its switch says it.
func layerName(mods string) string {
	if mods == "" {
		return "单键"
	}
	return strings.ReplaceAll(mods, "+", " + ")
}

// shortcutLayerIndex is the layer the keyboard shows: the one picked, else
// Ctrl+Alt.
func (a *app) shortcutLayerIndex(layers []string) int {
	st := &a.keys.setup
	if st.layerSet {
		for i, l := range layers {
			if l == st.layer {
				return i
			}
		}
	}
	for i, l := range layers {
		if l == "Ctrl+Alt" {
			return i
		}
	}
	return 0
}

// keyboardShows is the layer the keyboard shows, what each key does on it,
// and whether a row of function keys is over it.
func (a *app) keyboardShows() (layer string, lit map[string]shortcutAction, fRow bool) {
	layers := a.shortcutLayers()
	layer = layers[a.shortcutLayerIndex(layers)]
	lit = map[string]shortcutAction{}
	for _, act := range shortcutActions {
		if strings.TrimSpace(a.settings.Shortcuts[act.id]) == shortcutOff {
			continue
		}
		shown, _ := a.shortcutShown(act)
		if shown == "" {
			continue
		}
		mods, key := splitKeys(shown)
		if mods == layer {
			lit[key] = act
		}
		if len(key) > 1 && key[0] == 'F' {
			fRow = true
		}
	}
	return layer, lit, fRow
}

// shortcutKeyboard is the picture at the head of 快捷键: a keyboard with the
// keys the app listens for lit in the accent and named with what each does,
// one combination of held modifiers at a time, as upstream draws it.
func (a *app) shortcutKeyboard(k *settingsKit) {
	c, ink := k.c, k.ink
	box := ui.Box(c.Key("shortcut-keyboard")).Margin(18, 18, 2, 18).Padding(14, 12, 14, 12).
		Radius(18).Background(white.Alpha(0.05)).Border(0.5, ink.line)
	layer, lit, fRow := a.keyboardShows()
	box.Children(func() {
		ui.Column(c.Key("keys")).Gap(4).Children(func() {
			rows := keyBoard
			if fRow {
				rows = append([][]boardKey{boardFKeys}, keyBoard...)
			}
			for i, row := range rows {
				ui.Row(c.Key(i)).Height(42).Children(func() {
					for j, key := range row {
						a.boardKeyCap(k, j, key, layer, lit)
					}
				})
			}
			all := a.shortcutLayers()
			if len(all) < 2 {
				return
			}
			idx := a.shortcutLayerIndex(all)
			names := make([]string, len(all))
			for i, l := range all {
				names[i] = layerName(l)
			}
			row := ui.Row(c.Key("layers")).AlignItems(ui.Center).Justify(ui.Center).Gap(10).Margin(8, 4, 0, 0)
			if !a.settings.GlobalKeys {
				row.Opacity(0.5)
			}
			row.Children(func() {
				ui.Text(c, "按住的键").FontSize(12).TextColor(ink.muted).SingleLine()
				if a.segmentedNamed(c.Key("layer-pick"), "按住的键", &idx, names...) {
					a.keys.setup.layer, a.keys.setup.layerSet = all[idx], true
					a.redraw()
				}
			})
		})
	})
}

// boardKeyCap is one key of the keyboard, the jth of its row.
func (a *app) boardKeyCap(k *settingsKit, j int, key boardKey, layer string, lit map[string]shortcutAction) {
	c, ink := k.c, k.ink
	act, on := lit[key.name]
	on = on && key.name != ""
	taken := on && a.keys.takenBy[act.id]
	pressed := false
	if layer != "" {
		for _, m := range strings.Split(layer, "+") {
			if m == key.name {
				pressed = true
				break
			}
		}
	}
	dark := a.pal.dark
	fill, under := ui.Hex("#f6f5f8"), ui.Hex("#cfced5")
	if dark {
		fill, under = ui.Hex("#34333a"), ui.Hex("#16151a")
	}
	fg, weight := ink.muted, 500
	switch {
	case taken:
		if dark {
			fill, fg = ui.Hex("#5a4520"), ui.Hex("#ffdf9e")
		} else {
			fill, fg = ui.Hex("#f6dfae"), ui.Hex("#5c3b00")
		}
		weight = 700
	case on:
		fill, fg, weight = a.pal.accent, a.pal.onAccent, 700
		under = fill.Mix(ui.RGB(0, 0, 0), 0.38)
	case pressed:
		if dark {
			fill, fg = ui.Hex("#5a5961"), ink.text
		} else {
			fill, fg = ui.Hex("#c4c3cb"), ink.text
		}
		weight = 700
	}
	// With the global keys off, each color fades by itself, white on the
	// accent staying whitish, so the key does not turn into a grey block.
	d := float32(1)
	if !a.settings.GlobalKeys {
		d = 0.45
	}
	b := ui.ButtonBase(c.Key(j)).Grow(float32(key.span)).Basis(0).MinWidth(0).Margin(0, 4, 0, 0).
		Height(42).Radius(8).Center().FocusRing(false)
	if on {
		b.Label(key.shown + "，" + act.label).Tooltip(act.label)
	} else {
		b.Label(strings.TrimSpace(key.shown))
	}
	if on && b.Hovered() {
		fill = fill.Mix(white, 0.1)
	}
	b.Background(b.AnimateColor("bg", fill.Alpha(d), motionHover))
	b.TextColor(fg.Alpha(d))
	b.Shadow(0, 2, 0, 0, under.Alpha(d))
	if !a.settings.GlobalKeys {
		b.Border(1, ink.text.Alpha(0.18))
	}
	if pressed {
		b.Translate(0, 1.5)
	}
	if on {
		b.Cursor(ui.CursorPointer)
		b.OnClick(func() { a.openShortcutEditorFor(act.id) })
	}
	b.Children(func() {
		ui.Column(c).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
			size := float32(13)
			if len(key.shown) > 1 && key.shown != "↑" && key.shown != "↓" && key.shown != "←" && key.shown != "→" {
				size = 11
			}
			ui.Text(c, key.shown).FontSize(size).FontWeight(weight).TextColor(fg.Alpha(d)).SingleLine()
			if on {
				words := shortcutCaps[act.id]
				if words == "" {
					words = act.label
				}
				capSize := float32(10.5)
				if len([]rune(words)) >= 3 {
					capSize = 10
				}
				ui.Text(c, words).FontSize(capSize).FontWeight(600).TextColor(fg.Alpha(d)).SingleLine()
			}
		})
	})
}
