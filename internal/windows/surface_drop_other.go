//go:build windows && (amd64 || arm64)

package windows

import "syscall"

// An IDropTarget method takes a POINTL by value. On 64-bit Windows those 8
// bytes travel in a single register slot, so x and y are packed into one
// uintptr. pageDrop and friends hand a point to the composition controller
// the same way.

func dropEnterCallback() uintptr {
	return syscall.NewCallback(func(this, data, keys, pt, effect uintptr) uintptr {
		dropTargets[this].dragEnter(data, keys, lowLong(pt), highLong(pt), effect)
		return sOK
	})
}

func dropOverCallback() uintptr {
	return syscall.NewCallback(func(this, keys, pt, effect uintptr) uintptr {
		dropTargets[this].dragOver(keys, lowLong(pt), highLong(pt), effect)
		return sOK
	})
}

func dropCallback() uintptr {
	return syscall.NewCallback(func(this, data, keys, pt, effect uintptr) uintptr {
		dropTargets[this].dragDrop(data, keys, lowLong(pt), highLong(pt), effect)
		return sOK
	})
}

func pageDragEnter(comp3 uintptr, data, keys uintptr, p point, effect uintptr) uintptr {
	return comCall(comp3, comp3DragEnter, data, keys, packPoint(p.X, p.Y), effect)
}

func pageDragOver(comp3 uintptr, keys uintptr, p point, effect uintptr) uintptr {
	return comCall(comp3, comp3DragOver, keys, packPoint(p.X, p.Y), effect)
}

func pageDrop(comp3 uintptr, data, keys uintptr, p point, effect uintptr) uintptr {
	return comCall(comp3, comp3Drop, data, keys, packPoint(p.X, p.Y), effect)
}

// sizeArgs returns the argument words of a SIZE passed by value: one here.
func sizeArgs(size int32) []uintptr { return []uintptr{packPoint(size, size)} }

// sendMouseInput passes a point to the composition controller as one word.
func sendMouseInput(comp uintptr, m uint32, keys, data uintptr, x, y int32) uintptr {
	return comCall(comp, compSendMouseInput, uintptr(m), keys, data, packPoint(x, y))
}

// callDropTargetWithPoint invokes a drop-target method that takes a POINTL by
// value, for callers that drive the target themselves.
func callDropTargetWithPoint(obj uintptr, method int, data uintptr, p point, effect uintptr) uintptr {
	if method == 4 { // DragOver has no data object
		return comCall(obj, method, 0, packPoint(p.X, p.Y), effect)
	}
	return comCall(obj, method, data, 0, packPoint(p.X, p.Y), effect)
}

// lowLong and highLong split a packed pair of longs, as a POINTL is passed.
func lowLong(pt uintptr) int32  { return int32(uint32(pt)) }
func highLong(pt uintptr) int32 { return int32(uint32(pt >> 32)) }
