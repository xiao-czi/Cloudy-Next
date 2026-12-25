//go:build windows

package mv

import (
	"os/exec"
	"syscall"
)

// hideProc starts a child process without a console window: ffmpeg is a
// console program, and run from the app it opened one of its own over the
// video (the user, 2026-12-23).
func hideProc(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}