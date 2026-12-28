//go:build !windows

package app

// Only Windows checks whether another maximized window covers the main one.
func mainWindowOccluded(uintptr) bool { return false }
