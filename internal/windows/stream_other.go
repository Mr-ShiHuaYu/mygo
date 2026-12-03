//go:build windows && !386

package windows

import "unsafe"

// streamSeek moves a stream's cursor (stream_386.go for the 386 argument
// layout).
func streamSeek(s uintptr, offset int64, origin uint32, newpos *uint64) uintptr {
	return comCall(s, 5, uintptr(offset), uintptr(origin), uintptr(unsafe.Pointer(newpos)))
}
