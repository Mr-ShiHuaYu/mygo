//go:build !386

package ui

import "unsafe"

// wordsInto fills w with the words of s from s itself, which a 64-bit build's
// alignment lets it read in place, and returns w.
func (s *cstyle) wordsInto(w *[styleWords]uint64) *[styleWords]uint64 {
	return (*[styleWords]uint64)(unsafe.Pointer(s))
}
