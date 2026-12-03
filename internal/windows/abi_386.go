//go:build windows && 386

package windows

import (
	"cmp"
	"strconv"
	"unsafe"
)

// On 32-bit x86, COM methods use the stdcall convention: every argument is
// pushed on the stack as a 4-byte slot, and structs are passed by reference.
// A double occupies two consecutive slots, which syscall.SyscallN cannot
// assemble from a single uintptr. WebView2 is not available on Windows XP
// (webViewBuilt is false in mygo_nowebview builds), so the zoom helpers below
// take the same CSS-zoom path as arm64 and are never reached on that target.
func putBounds(controller uintptr, r rect) {
	comCall(controller, ctlPutBounds, uintptr(unsafe.Pointer(&r)))
}

// putZoom is a no-op: zoom is applied through CSS instead, see zoomByScript.
func putZoom(w *window, f float64) {}

const zoomByScript = true

// userZoomed reads the CSS zoom the user chose (Ctrl+wheel, or Ctrl+0 back to
// SetZoom's) and folds it into w.zoom. The WebView2 controller zoom is left
// alone because it cannot be read through a double-returning COM call on 386.
func (w *window) userZoomed() bool {
	old := cmp.Or(w.userZoom, 1)
	if old <= 0 {
		return false
	}
	// No controller zoom to read on this target; keep the value we already have.
	if w.zoom == old {
		return false
	}
	w.userZoom = old
	return false
}

// keep strconv imported for parity with the arm64 implementation's CSS zoom
// formatting, should zoom ever need to be injected as script here.
var _ = strconv.FormatFloat
