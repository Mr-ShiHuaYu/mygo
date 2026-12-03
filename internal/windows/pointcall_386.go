//go:build windows && 386

package windows

// On 32-bit Windows a POINT is 8 bytes passed by value as two 32-bit stack
// words, so its x and y are separate arguments. (On 64-bit Windows the same
// 8 bytes travel in a single register, and packPoint packs them.)

func monitorFromPoint(x, y int32, flags uintptr) uintptr {
	r, _, _ := procMonitorFromPoint.Call(uintptr(uint32(x)), uintptr(uint32(y)), flags)
	return r
}

func windowFromPoint(x, y int32) uintptr {
	r, _, _ := procWindowFromPoint.Call(uintptr(uint32(x)), uintptr(uint32(y)))
	return r
}

func childWindowFromPointEx(hwnd uintptr, x, y int32, flags uintptr) uintptr {
	r, _, _ := procChildWindowFromPointEx.Call(hwnd, uintptr(uint32(x)), uintptr(uint32(y)), flags)
	return r
}
