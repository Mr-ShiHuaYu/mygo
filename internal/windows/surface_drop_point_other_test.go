//go:build windows && (amd64 || arm64)

package windows

import "testing"

// A POINTL fits one register slot here, packed into a single word.
func TestDropTargetPointArgs(t *testing.T) {
	testDropTargetPointArgs(t,
		func(p, effect uintptr) []uintptr { return []uintptr{p, 0, packPoint(100, 516), effect} },
		func(p, effect uintptr) []uintptr { return []uintptr{p, 0, 0, packPoint(100, 516), effect} })
}
