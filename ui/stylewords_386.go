//go:build 386

package ui

import "unsafe"

// wordsInto fills w with the words of s, and returns it.
//
// A 32-bit Go type is at most four-byte aligned, so reading a Style eight
// bytes at a time through a *uint64 would be a misaligned read: the bytes go
// through a byte slice instead. A Style's size need not divide into words
// there either — its pointers are four bytes — so the tail is padded with
// zeros, which keeps equal styles equal.
//
// The words go into the caller's array: one of the function's own would be
// gone as it returned.
func (s *cstyle) wordsInto(w *[styleWords]uint64) *[styleWords]uint64 {
	b := unsafe.Slice((*byte)(unsafe.Pointer(s)), unsafe.Sizeof(*s))
	for i := range w {
		var word uint64
		for j := 0; j < 8; j++ {
			if k := i*8 + j; k < len(b) {
				word |= uint64(b[k]) << (j * 8)
			}
		}
		w[i] = word
	}
	return w
}
