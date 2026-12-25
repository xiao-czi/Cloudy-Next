//go:build !windows

package app

// arrowKeyState cannot tell off Windows: a hold of → goes by the repeats of
// the key held.
func arrowKeyState() (down, known bool) { return false, false }