//go:build windows

package app

var procSetWindowDisplayAffinity = user32.NewProc("SetWindowDisplayAffinity")

const (
	// wdaNone lets the window be captured again.
	wdaNone = 0x00
	// wdaMonitor blackens the window in what is captured: all Windows
	// before 10 2004 (build 19041) have.
	wdaMonitor = 0x01
	// wdaExcludeFromCapture leaves the window's pixels out of what is
	// captured whole: a recording or a screenshot shows what is behind it.
	wdaExcludeFromCapture = 0x11
)

// setNoCapture keeps hwnd out of what is recorded of the screen, or lets it
// back in, and reports whether the system took it.
func setNoCapture(hwnd uintptr, on bool) bool {
	if hwnd == 0 {
		return false
	}
	if !on {
		procSetWindowDisplayAffinity.Call(hwnd, wdaNone)
		return true
	}
	if r, _, _ := procSetWindowDisplayAffinity.Call(hwnd, wdaExcludeFromCapture); r != 0 {
		return true
	}
	// Older Windows keeps the window out of a capture only by blacking it
	// out there, which is still better than showing the lyrics.
	if r, _, _ := procSetWindowDisplayAffinity.Call(hwnd, wdaMonitor); r != 0 {
		return true
	}
	return false
}
