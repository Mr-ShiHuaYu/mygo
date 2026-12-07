//go:build windows && 386

package d3d9

import (
	"errors"
	"syscall"
	"unsafe"
)

// createDeviceOn makes a HAL device on hwnd, or returns 0 when the driver
// gives none.
//
// It tries hardware vertex processing first, then software vertex
// processing: a driver that has no hardware transform of its own, as
// VMware's adapter has, still gives a device that way, and the scenes draw
// with a vertex shader, so the transform they need is the one the shader
// does.
func createDeviceOn(obj, hwnd uintptr) uintptr {
	var rc clientRect
	procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
	w, h := rc.Right-rc.Left, rc.Bottom-rc.Top
	if w <= 0 {
		w = 1
	}
	if h <= 0 {
		h = 1
	}
	pp := presentParams{
		BackBufferWidth:  uint32(w),
		BackBufferHeight: uint32(h),
		BackBufferFormat: d3dFmtA8R8G8B8,
		BackBufferCount:  1,
		SwapEffect:       d3dSwapEffectDiscard,
		DeviceWindow:     hwnd,
		Windowed:         1,
	}
	for _, flags := range []uintptr{
		d3dCreateHardwareVertexProcessing,
		d3dCreateSoftwareVertexProcessing,
	} {
		var dev uintptr
		hr := com(obj, d3dCreateDevice, 0, d3dDevTypeHAL, hwnd, flags,
			uintptr(unsafe.Pointer(&pp)), uintptr(unsafe.Pointer(&dev)))
		if !failed(hr) && dev != 0 {
			return dev
		}
	}
	return 0
}

// probeClass is the window class the probe makes, once per process.
var (
	probeClassOnce bool
	probeClassName = mustUTF16("mygoD3D9Probe")
)

func mustUTF16(s string) *uint16 {
	p, err := syscall.UTF16PtrFromString(s)
	if err != nil {
		panic(err)
	}
	return p
}

// wndClass is WNDCLASSW, which RegisterClassW takes in a 386 build.
type wndClass struct {
	Style     uint32
	WndProc   uintptr
	ClsExtra  int32
	WndExtra  int32
	Instance  uintptr
	Icon      uintptr
	Cursor    uintptr
	Background uintptr
	MenuName  *uint16
	ClassName *uint16
}

// probeWindow makes a hidden window to ask for a device on, which is what
// a driver that reports no adapter still answers to.
func probeWindow() (uintptr, error) {
	hinst, _, _ := procGetModuleHandleW.Call(0)
	if !probeClassOnce {
		wc := wndClass{
			WndProc:   procDefWindowProcW.Addr(),
			Instance:  hinst,
			ClassName: probeClassName,
		}
		if r, _, err := procRegisterClassW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
			if errno(err) != errClassExists {
				return 0, errors.New("d3d9: cannot register the probe window")
			}
		}
		probeClassOnce = true
	}
	const wsPopup = 0x80000000
	hwnd, _, _ := procCreateWindowExW.Call(0,
		uintptr(unsafe.Pointer(probeClassName)),
		uintptr(unsafe.Pointer(probeClassName)),
		wsPopup, 0, 0, 64, 64, 0, 0, hinst, 0)
	if hwnd == 0 {
		return 0, errors.New("d3d9: cannot make the probe window")
	}
	return hwnd, nil
}

// errClassExists is what RegisterClassW fails with when the class is there.
const errClassExists = syscall.Errno(1410)

func errno(err error) error {
	if e, ok := err.(syscall.Errno); ok && e == errClassExists {
		return e
	}
	return err
}

// capsOf reads the device's capabilities.
func capsOf(dev uintptr) (caps, error) {
	var c caps
	hr := com(dev, devGetDeviceCaps, uintptr(unsafe.Pointer(&c)))
	if failed(hr) {
		return c, hresultError("GetDeviceCaps", hr)
	}
	return c, nil
}

// shaderModel names what a device supports, from its caps.
func shaderModel(c caps) (vs, ps uint32) { return c.VertexShaderVersion, c.PixelShaderVersion }

// supports reports whether the device has at least vertex and pixel shader
// 2.0, which the renderer's shader needs.
func supports(dev uintptr) bool {
	c, err := capsOf(dev)
	if err != nil {
		return false
	}
	vs, ps := shaderModel(c)
	return vs >= vs20 && ps >= ps20
}
