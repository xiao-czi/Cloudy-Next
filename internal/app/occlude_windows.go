//go:build windows

package app

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	occlUser32                  = syscall.NewLazyDLL("user32.dll")
	procOcclGetForegroundWindow = occlUser32.NewProc("GetForegroundWindow")
	procOcclIsWindowVisible     = occlUser32.NewProc("IsWindowVisible")
	procOcclIsIconic            = occlUser32.NewProc("IsIconic")
	procOcclIsZoomed            = occlUser32.NewProc("IsZoomed")
	procOcclGetWindowRect       = occlUser32.NewProc("GetWindowRect")
	procOcclGetAncestor         = occlUser32.NewProc("GetAncestor")
	procOcclGetWindowThreadPID  = occlUser32.NewProc("GetWindowThreadProcessId")
)

type occlRect struct{ L, T, R, B int32 }

// mainWindowOccluded reports whether the main window hwnd is fully covered
// by another process's maximized (or full-screen maximized) foreground
// window. A minimized, hidden or zero-sized main window is not occluded.
func mainWindowOccluded(hwnd uintptr) bool {
	if hwnd == 0 {
		return false
	}
	if v, _, _ := procOcclIsWindowVisible.Call(hwnd); v == 0 {
		return false
	}
	if v, _, _ := procOcclIsIconic.Call(hwnd); v != 0 {
		return false
	}
	var own occlRect
	if r, _, _ := procOcclGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&own))); r == 0 || own.R <= own.L || own.B <= own.T {
		return false
	}
	fg, _, _ := procOcclGetForegroundWindow.Call()
	if fg == 0 {
		return false
	}
	// Use the foreground window's root so owned popups/dialogs of a
	// maximized app count as that app covering us.
	root, _, _ := procOcclGetAncestor.Call(fg, 2 /* GA_ROOT */)
	if root == 0 {
		root = fg
	}
	if root == hwnd {
		return false
	}
	if v, _, _ := procOcclIsWindowVisible.Call(root); v == 0 {
		return false
	}
	if v, _, _ := procOcclIsZoomed.Call(root); v == 0 {
		return false
	}
	var pid uint32
	procOcclGetWindowThreadPID.Call(root, uintptr(unsafe.Pointer(&pid)))
	if pid == windows.GetCurrentProcessId() {
		return false
	}
	var cover occlRect
	if r, _, _ := procOcclGetWindowRect.Call(root, uintptr(unsafe.Pointer(&cover))); r == 0 {
		return false
	}
	// The foreground window must cover every pixel of ours (a tiny slack for
	// DWM's invisible resize borders).
	const slack = 2
	return cover.L <= own.L+slack && cover.T <= own.T+slack &&
		cover.R >= own.R-slack && cover.B >= own.B-slack
}
