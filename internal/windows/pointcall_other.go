//go:build windows && (amd64 || arm64)

package windows

// On 64-bit Windows a POINT is 8 bytes passed by value in one register,
// which these pack into a single uintptr.

func packPoint(x, y int32) uintptr {
	return uintptr(uint32(x)) | uintptr(uint32(y))<<32
}

func monitorFromPoint(x, y int32, flags uintptr) uintptr {
	r, _, _ := procMonitorFromPoint.Call(packPoint(x, y), flags)
	return r
}

func windowFromPoint(x, y int32) uintptr {
	r, _, _ := procWindowFromPoint.Call(packPoint(x, y))
	return r
}

func childWindowFromPointEx(hwnd uintptr, x, y int32, flags uintptr) uintptr {
	r, _, _ := procChildWindowFromPointEx.Call(hwnd, packPoint(x, y), flags)
	return r
}
