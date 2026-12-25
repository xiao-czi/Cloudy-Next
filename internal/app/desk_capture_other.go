//go:build !windows

package app

// setNoCapture is Windows's alone: elsewhere the desktop lyrics are part of
// what is on the screen, and are recorded as anything else is.
func setNoCapture(hwnd uintptr, on bool) bool { return false }
