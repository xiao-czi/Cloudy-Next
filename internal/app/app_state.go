package app

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/download"
	"netease-music-mygo/internal/netease"
)

// The app's state, grouped by what it is for.

// downloadState is the songs saved to disk, the ones on their way there,
// and where both are kept.
type downloadState struct {
	items     []download.Item
	loaded    bool
	err       string
	queue     jobQueue[netease.Track, songKey]
	fixed     bool   // the downloads without tags were looked at
	artDir    string // where covers found in the folder are kept
	index     string // where the index of downloaded songs is kept
	box       ui.Handle
	pathDraft string // the folder path being typed in the settings
	view      queueWindow
	deletion  downloadDelete
	confirm   downloadConfirm
	// The folder being read: scanning is the scan's number while it runs,
	// scanGen the last begun; scanned says how far it has read.
	scanning, scanGen int
	scanned           *scanCount
	// files is the file of each song in items, by its ID, for the player,
	// which reads it off the window's goroutine; noteDownloads keeps it.
	files atomic.Value // map[int64]string
	// rev counts the changes to items; tracks are they as the player
	// queues them, made once for tracksRev, not each frame.
	rev, tracksRev int
	tracks         []netease.Track
}

// scanCount is how many of how many songs a scan has read, as it reads.
type scanCount struct{ done, all atomic.Int64 }

// uploadState is the songs going up to the cloud drive, as downloads come
// down.
type uploadState struct {
	queue    jobQueue[cloudUpload, fileKey]
	user     int64 // the account the queue goes up for, 0 for none
	sentSome bool  // a song went up since the drive was last read
	view     queueWindow
}

// sleepState is the timer that pauses the music once the time set is up.
type sleepState struct {
	timer   *time.Timer
	at      time.Time // when
	minutes int       // what the listener chose
}

// shortcutState is the global keys and the menu keys.
type shortcutState struct {
	bound  map[string]string // the global key registered for each action
	held   []string          // the global keys held, to let them go
	taken  int               // how many global keys other apps hold
	setup  shortcutEditor
	paused bool             // the global keys and menu keys are let go, for a recording
	items  []*mygo.MenuItem // the menu items with keys of their own
}

// settingsView is the state of the settings panel, apart from the settings.
type settingsView struct {
	// confirming is the key of the action that takes something away
	// asking again since confirmAt (settingsKit.confirm).
	confirming string
	confirmAt  time.Time
	open       bool
	// drawn is whether the pane was drawn last frame, its exit included:
	// its switches keep the cover's color until it is gone (#97).
	drawn  bool
	tab    settingsCategory
	scroll [settingsCategoryCount]ui.ScrollState
	// query is what is searched in the settings, searchBox its field, and
	// searchScroll how far what it found is scrolled.
	query        string
	searchBox    ui.Handle
	searchScroll ui.ScrollState
	dirty        bool                   // a slider moved, and the settings are not kept yet
	accentDraft  accentPick             // the color well open, and the color it shows
	fontPick     fontPicker             // the dialog of the system's fonts
	thumbs       map[string]*sceneThumb // the backdrops' pictures on their cards
	preview      npPreview              // Now Playing in small, at the head of its page
	glassPv      npPreview              // the glass in small, over the two sliders that set it
	pluginSel    string                 // the plugin chosen on the 插件 page
	pluginErr    string                 // the last error of installing a plugin
	pluginGH     bool                   // the inline GitHub install form is open
	pluginGHRepo string                 // what is typed into it
	pluginGHBusy bool                   // a release is being downloaded
	pluginGHBox  ui.Handle
	// 音源切换：手动粘贴的登录 Cookie/Token、插件原生扫码/网页登录的状态。
	sourceCookie, sourceToken, sourceUserID string
	sourceMsg                               string
	sourceBusy                              bool
	sourceCookieBox, sourceTokenBox         ui.Handle
	sourceUIDBox                            ui.Handle
	sourceLoginBusy                         bool
	sourceLoginMethod                       string // qq / wechat / kugou / web
	sourceLoginText                         string
	sourceLoginName                         string
	sourceLoginScanned                      bool
	sourceLoginImg                          *ui.Bitmap // QR or QQ's QR picture
	sourceLoginCancel                       context.CancelFunc
	sourceLoginGen                          int
	sourceAccount                           string
	soundTab                                int // 播放页设置里打开的节点：音质/音量均衡/音效/歌曲过渡/输出设备
	lyricsTab                               int // 歌词页设置里打开的分页：播放页/桌面/任务栏
	homePart                                int // 首页与侧栏设置里打开的页签：侧栏/台历/首页模块
}
