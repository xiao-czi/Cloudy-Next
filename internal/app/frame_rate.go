package app

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// powerSaverFrame is how long a frame of the app's own motion waits under
// the power saver: thirty a second, whatever the rate chosen.
const powerSaverFrame = 33 * time.Millisecond

// frameRate60 is how long a frame waits at 60 a second, a little under the
// display's own refresh where it draws 60.
const frameRate60 = 16 * time.Millisecond

// framePace is how long a frame of the app's own motion waits for its next:
// 0 for each the display draws (满帧), and a step otherwise.
func (a *app) framePace() time.Duration {
	switch {
	case a.settings.PowerSaver:
		return powerSaverFrame
	case a.settings.FrameRate == "60":
		return frameRate60
	}
	return 0
}

// animationFrame asks for the next frame of the app's own motion: each the
// display draws for 满帧, sixteen milliseconds a frame at 60, and thirty a
// second under the power saver (the user, 2026-12-06: the frames felt
// capped).
func (a *app) animationFrame(c *ui.Context) {
	if d := a.framePace(); d > 0 {
		c.After(d)
		return
	}
	c.AnimationFrame()
}
