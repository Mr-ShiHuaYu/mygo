//go:build windows && 386

package windows

import "unsafe"

// streamSeek moves a stream's cursor. IStream::Seek takes a 64-bit offset,
// which on 386 goes on the stack as two 32-bit words, where a 64-bit
// machine passes it in one register.
func streamSeek(s uintptr, offset int64, origin uint32, newpos *uint64) uintptr {
	lo, hi := uint32(uint64(offset)), uint32(uint64(offset)>>32)
	return comCall(s, 5, uintptr(lo), uintptr(hi), uintptr(origin), uintptr(unsafe.Pointer(newpos)))
}
