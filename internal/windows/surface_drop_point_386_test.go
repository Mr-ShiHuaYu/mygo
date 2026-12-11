//go:build windows && 386

package windows

import "testing"

// A POINTL is two stack words here: x, then y.
func TestDropTargetPointArgs(t *testing.T) {
	testDropTargetPointArgs(t,
		func(p, effect uintptr) []uintptr { return []uintptr{p, 0, 100, 516, effect} },
		func(p, effect uintptr) []uintptr { return []uintptr{p, 0, 0, 100, 516, effect} })
}
