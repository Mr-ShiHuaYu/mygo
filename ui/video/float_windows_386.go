//go:build windows && 386

package video

import (
	"math"
	"syscall"
)

// On 32-bit x86, Windows uses the stdcall convention: arguments are pushed
// as 4-byte slots on the stack. A double therefore occupies two consecutive
// slots, low half first. syscall.SyscallN passes each uintptr as one slot, so
// a double is split into its two 32-bit halves here.
//
// Media Foundation is not present on Windows XP, so these helpers are only
// here to keep the package compiling on 386; they are not exercised there.
func loadFloatCalls() error { return nil }

// callSetDouble calls method i of a COM object taking a double.
func callSetDouble(obj uintptr, i int, v float64) uintptr {
	bits := math.Float64bits(v)
	lo := uintptr(uint32(bits))
	hi := uintptr(uint32(bits >> 32))
	r, _, _ := syscall.SyscallN(method(obj, i), obj, lo, hi)
	return r
}

// callGetDouble calls a COM method that returns a double. Windows x86 returns
// doubles in ST0, which syscall cannot read; return zero rather than garbage.
// The Media Foundation code treats 0 as "unknown duration/position", so this
// degrades safely on the only target (386/XP) that reaches it.
func callGetDouble(obj uintptr, i int) float64 {
	return 0
}
