//go:build windows

package windows

import (
	"syscall"
	"testing"
	"unsafe"
)

// An IDropTarget method takes a POINTL by value, and how many argument words
// that is depends on the architecture: two on 32-bit Windows, one on 64-bit.
// Reading the point as a single uintptr on 386 shifts every argument after it,
// so the effect out-parameter holds the y coordinate and the handler writes
// through it. That took the whole process down on the first DragOver.
//
// This drives the real vtable the way OLE does and checks the pointer survives.
// dropOverArgs and dropArgs build the frame for the architecture.
func testDropTargetPointArgs(t *testing.T, overArgs, dropArgs func(p, effect uintptr) []uintptr) {
	t.Helper()
	initDropTarget()

	tgt := &dropTarget{vtbl: &dropTargetVtbl, refs: 1}
	p := uintptr(unsafe.Pointer(tgt))
	dropTargets[p] = tgt
	defer delete(dropTargets, p)

	// A dropTarget with no data object and no surface: every handler either
	// returns early or writes the effect, so nothing here needs a window.
	for _, c := range []struct {
		name  string
		index int
		args  func(p, effect uintptr) []uintptr
	}{
		{"DragOver", 4, overArgs},
		{"Drop", 6, dropArgs},
	} {
		effect := uint32(dropEffectCopy)
		syscall.SyscallN(dropTargetVtbl[c.index], c.args(p, uintptr(unsafe.Pointer(&effect)))...)
		if effect != dropEffectNone {
			t.Errorf("%s: effect is %#x, want %#x: the handler did not reach the "+
				"out-parameter, so the point was read as one word", c.name, effect, dropEffectNone)
		}
	}
}
