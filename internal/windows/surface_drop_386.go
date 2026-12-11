//go:build windows && 386

package windows

import "syscall"

// An IDropTarget method takes a POINTL by value. On 32-bit Windows those 8
// bytes travel as two stack words, so the point arrives as x and y and every
// argument after it sits one word further right than its 64-bit counterpart.
// Taking the point as a single uintptr here would make the effect out-parameter
// hold the y coordinate, which the handlers then write through.
//
// pageDrop and friends hand a point to the composition controller the same way.

func dropEnterCallback() uintptr {
	return syscall.NewCallback(func(this, data, keys, ptx, pty, effect uintptr) uintptr {
		dropTargets[this].dragEnter(data, keys, int32(uint32(ptx)), int32(uint32(pty)), effect)
		return sOK
	})
}

func dropOverCallback() uintptr {
	return syscall.NewCallback(func(this, keys, ptx, pty, effect uintptr) uintptr {
		dropTargets[this].dragOver(keys, int32(uint32(ptx)), int32(uint32(pty)), effect)
		return sOK
	})
}

func dropCallback() uintptr {
	return syscall.NewCallback(func(this, data, keys, ptx, pty, effect uintptr) uintptr {
		dropTargets[this].dragDrop(data, keys, int32(uint32(ptx)), int32(uint32(pty)), effect)
		return sOK
	})
}

func pageDragEnter(comp3 uintptr, data, keys uintptr, p point, effect uintptr) uintptr {
	return comCall(comp3, comp3DragEnter, data, keys, word(p.X), word(p.Y), effect)
}

func pageDragOver(comp3 uintptr, keys uintptr, p point, effect uintptr) uintptr {
	return comCall(comp3, comp3DragOver, keys, word(p.X), word(p.Y), effect)
}

func pageDrop(comp3 uintptr, data, keys uintptr, p point, effect uintptr) uintptr {
	return comCall(comp3, comp3Drop, data, keys, word(p.X), word(p.Y), effect)
}

// word returns v as a signed 32-bit stack word.
func word(v int32) uintptr { return uintptr(uint32(v)) }

// sizeArgs returns the argument words of a SIZE passed by value: two here.
func sizeArgs(size int32) []uintptr { return []uintptr{word(size), word(size)} }

// sendMouseInput passes a point to the composition controller as two words.
func sendMouseInput(comp uintptr, m uint32, keys, data uintptr, x, y int32) uintptr {
	return comCall(comp, compSendMouseInput, uintptr(m), keys, data, word(x), word(y))
}

// callDropTargetWithPoint invokes a drop-target method that takes a POINTL by
// value, for callers that drive the target themselves.
func callDropTargetWithPoint(obj uintptr, method int, data uintptr, p point, effect uintptr) uintptr {
	if method == 4 { // DragOver has no data object
		return comCall(obj, method, 0, word(p.X), word(p.Y), effect)
	}
	return comCall(obj, method, data, 0, word(p.X), word(p.Y), effect)
}
