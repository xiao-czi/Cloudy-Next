package app

import (
	"time"

	"netease-music-mygo/internal/player"
)

// crossfadeChoices are how many seconds songs may fade into each other.
var crossfadeChoices = []int{1, 2, 3, 5, 6, 8}

// crossfadeSec is how many seconds songs fade into each other, as set.
func (a *app) crossfadeSec() int {
	if n := a.settings.CrossfadeSec; n > 0 {
		return n
	}
	return 3
}

// crossfade is how long songs fade into each other, 0 with the setting
// off.
func (a *app) crossfade() time.Duration {
	if !a.settings.Crossfade {
		return 0
	}
	return time.Duration(a.crossfadeSec()) * time.Second
}

// smartMix reports whether transitions should use the built-in beat-aware
// smart mixer.
func (a *app) smartMix() bool {
	return a.settings.Crossfade && a.settings.Transition == "smart"
}

// syncSmartMix runs the lightweight beat follower only while smart mix is on.
func (a *app) syncSmartMix() {
	player.SetBeatTracking(a.smartMix())
}