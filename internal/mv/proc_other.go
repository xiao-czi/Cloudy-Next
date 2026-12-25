//go:build !windows

package mv

import "os/exec"

// hideProc does nothing where a console program opens no window of its own.
func hideProc(cmd *exec.Cmd) {}