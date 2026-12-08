//go:build windows && 386

// Package d3d9 draws scenes with Direct3D 9 into a window, called through
// syscall like the rest of the Windows backend (no cgo). It is what a 386
// build uses where the system has no Direct3D 11, as Windows XP does: every
// op of a scene is an instanced quad drawn by one pixel shader, clips are
// scissor rectangles, and the swap chain is the window's own.
//
// Direct3D 9's device is one COM object with state set on it directly,
// where Direct3D 11's renderer makes a state object per concern: this one
// sets what a frame needs before it draws, and keeps the objects a frame
// reuses between frames.
package d3d9

import (
	"errors"
	"fmt"
	"syscall"
	"unsafe"

	"github.com/egoist/mygo/internal/scene"
)

// com is a COM object's vtable call: the first word of the object points at
// its vtable, and method i is that many words into it.
func com(p uintptr, i int, args ...uintptr) uintptr {
	vt := *(*uintptr)(unsafe.Pointer(p))
	fn := *(*uintptr)(unsafe.Pointer(vt + uintptr(i)*4))
	return call(fn, p, args)
}

// call invokes fn with this and args.
//
// Every arity up to twelve is spelled out, and the arguments go through a
// fixed array rather than the slice they came in: on a 386 build, a call
// that falls through to syscall.SyscallN loses its output pointers, which
// left CreateVertexBuffer and CreateTexture returning handles into nothing
// and the driver faulting on the first use of them.
func call(fn, this uintptr, args []uintptr) uintptr {
	var a [16]uintptr
	n := len(args)
	if n > len(a) {
		n = len(a)
	}
	copy(a[:], args[:n])
	switch n {
	case 0:
		r, _, _ := syscall.Syscall(fn, 1, this, 0, 0)
		return r
	case 1:
		r, _, _ := syscall.Syscall(fn, 2, this, a[0], 0)
		return r
	case 2:
		r, _, _ := syscall.Syscall(fn, 3, this, a[0], a[1])
		return r
	case 3:
		r, _, _ := syscall.Syscall6(fn, 4, this, a[0], a[1], a[2], 0, 0)
		return r
	case 4:
		r, _, _ := syscall.Syscall6(fn, 5, this, a[0], a[1], a[2], a[3], 0)
		return r
	case 5:
		r, _, _ := syscall.Syscall6(fn, 6, this, a[0], a[1], a[2], a[3], a[4])
		return r
	case 6:
		r, _, _ := syscall.Syscall9(fn, 7, this, a[0], a[1], a[2], a[3], a[4], a[5], 0, 0)
		return r
	case 7:
		r, _, _ := syscall.Syscall9(fn, 8, this, a[0], a[1], a[2], a[3], a[4], a[5], a[6], 0)
		return r
	case 8:
		r, _, _ := syscall.Syscall9(fn, 9, this, a[0], a[1], a[2], a[3], a[4], a[5], a[6], a[7])
		return r
	case 9:
		r, _, _ := syscall.Syscall12(fn, 10, this, a[0], a[1], a[2], a[3], a[4], a[5], a[6], a[7], a[8], 0, 0)
		return r
	case 10:
		r, _, _ := syscall.Syscall12(fn, 11, this, a[0], a[1], a[2], a[3], a[4], a[5], a[6], a[7], a[8], a[9], 0)
		return r
	case 11:
		r, _, _ := syscall.Syscall12(fn, 12, this, a[0], a[1], a[2], a[3], a[4], a[5], a[6], a[7], a[8], a[9], a[10])
		return r
	}
	r, _, _ := syscall.Syscall15(fn, 13, this, a[0], a[1], a[2], a[3], a[4], a[5], a[6], a[7], a[8], a[9], a[10], a[11], 0, 0)
	return r
}

func failed(hr uintptr) bool { return int32(uint32(hr)) < 0 }

// hresultError is a failure of a call, named.
func hresultError(what string, hr uintptr) error {
	return fmt.Errorf("d3d9: %s failed: 0x%08x", what, uint32(hr))
}

var (
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	user32   = syscall.NewLazyDLL("user32.dll")

	procGetClientRect = user32.NewProc("GetClientRect")
	procDefWindowProcW = user32.NewProc("DefWindowProcW")
	procRegisterClassW = user32.NewProc("RegisterClassW")
	procCreateWindowExW = user32.NewProc("CreateWindowExW")
	procDestroyWindow   = user32.NewProc("DestroyWindow")
	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	procGetParent        = user32.NewProc("GetParent")
	procShowWindow       = user32.NewProc("ShowWindow")
	procIsWindowVisible  = user32.NewProc("IsWindowVisible")
)

// swShow is SW_SHOW.
const swShow = 5

// visOf reports whether a window is visible.
func visOf(h uintptr) bool {
	v, _, _ := procIsWindowVisible.Call(h)
	return v != 0
}

var d3d9dll = syscall.NewLazyDLL("d3d9.dll")

// create9 is Direct3DCreate9, which d3d9.dll exports.
var create9 = d3d9dll.NewProc("Direct3DCreate9")

// errorNoDevice is why a renderer could not be made.
var errorNoDevice = errors.New("d3d9: no device for the window")

// Available reports whether a Direct3D 9 device can be made here, in
// hardware. A system without Direct3D 9, or with a driver that has no 3D of
// its own, says no; so does one whose adapter denies a device.
//
// It makes a device on a window of its own, since the adapter VMware's
// driver reports counts as no adapter (GetAdapterCount returns 0) while
// still giving a device. Making it takes a moment, and a window's style
// depends on the answer, so the answer is asked once, before the first
// window is made.
func Available() bool {
	if err := create9.Find(); err != nil {
		return false
	}
	hwnd, err := probeWindow()
	if err != nil {
		return false
	}
	defer procDestroyWindow.Call(hwnd)
	obj, _, _ := create9.Call(d3dSDKVersion)
	if obj == 0 {
		return false
	}
	defer com(obj, d3dRelease)
	dev := createDeviceOn(obj, hwnd)
	if dev == 0 {
		return false
	}
	com(dev, d3dRelease)
	return true
}

// Renderer draws a window's scenes with Direct3D 9.
type Renderer struct {
	hwnd uintptr
	d3d  uintptr // IDirect3D9
	dev  uintptr // IDirect3DDevice9
	// shown says that Present has shown the window, once.
	shown bool
	w, h int
	// vertexVB holds the frame's vertices, and vertexCap how many it
	// holds; pending is the frame being laid out.
	vertexVB  uintptr
	vertexCap int
	pending   verts
	// shaders are the vertex and pixel shader.
	shaders shaders
	// atlases and images hold the texture of each atlas and image drawn
	// from.
	atlases  map[*scene.Atlas]*texture
	images   map[*scene.Image]*texture
	canvases map[*scene.Image]*texture
	// frame counts the frames drawn, which sweepCanvases tells a transient
	// canvas still shown from one no longer shown.
	frame uint64
	// maskAtlas and colorAtlas are the textures the glyphs of the frame
	// just drawn sampled.
	maskAtlas, colorAtlas uintptr
}

// New makes a renderer for hwnd, or fails where the system has no device
// for it.
func New(hwnd uintptr) (*Renderer, error) {
	if hwnd == 0 {
		return nil, errors.New("d3d9: no window")
	}
	if err := create9.Find(); err != nil {
		return nil, fmt.Errorf("d3d9: no Direct3D 9 in this system: %w", err)
	}
	obj, _, _ := create9.Call(d3dSDKVersion)
	if obj == 0 {
		return nil, errors.New("d3d9: Direct3DCreate9 returned nothing")
	}
	dev := createDeviceOn(obj, hwnd)
	if dev == 0 {
		com(obj, d3dRelease)
		return nil, errorNoDevice
	}
	r := &Renderer{hwnd: hwnd, d3d: obj, dev: dev}
	r.setStaticState()
	r.measure()
	if err := r.shaders.init(dev); err != nil {
		r.Release()
		return nil, err
	}
	return r, nil
}

// measure reads the window's client area, in pixels.
func (r *Renderer) measure() {
	var rc clientRect
	procGetClientRect.Call(r.hwnd, uintptr(unsafe.Pointer(&rc)))
	r.w, r.h = int(rc.Right-rc.Left), int(rc.Bottom-rc.Top)
	if r.w <= 0 || r.h <= 0 {
		r.w, r.h = 1, 1
	}
	r.setViewport()
}

// setViewport fills the whole back buffer.
func (r *Renderer) setViewport() {
	vp := viewport{Width: uint32(r.w), Height: uint32(r.h), MaxZ: 1}
	com(r.dev, devSetViewport, uintptr(unsafe.Pointer(&vp)))
}

// setStaticState sets the states that no frame changes: no depth, no
// lighting, no culling, no alpha test, and premultiplied alpha blending,
// which every op of a scene is drawn with.
func (r *Renderer) setStaticState() {
	set := func(state, value uintptr) { com(r.dev, devSetRenderState, state, value) }
	set(d3dRSZEnable, 0)
	set(d3dRSZWriteEnable, 0)
	set(d3dRSCullMode, d3dCullNone)
	set(d3dRSLighting, 0)
	set(d3dRSColorVertex, 0)
	set(d3dRSAlphaTestEnable, 0)
	set(d3dRSScissorTestEnable, 1)
	set(d3dRSMultisampleAntialias, 0)
	set(d3dRSSeparateAlphaBlendEnable, 0)
	set(d3dRSAlphaBlendEnable, 1)
	set(d3dRSSrcBlend, d3dBlendOne)
	set(d3dRSDestBlend, d3dBlendInvSrcAlpha)
	set(d3dRSBlendOp, d3dBlendOpAdd)
	set(d3dRSSrcBlendAlpha, d3dBlendOne)
	set(d3dRSDestBlendAlpha, d3dBlendInvSrcAlpha)
	set(d3dRSBlendOpAlpha, d3dBlendOpAdd)
	com(r.dev, devSetFVF, d3dFVFXYZ)
	// One texture stage that passes its texture through, which the pixel
	// shader samples itself; the rest are off.
	com(r.dev, devSetTextureStageState, 0, d3dTSSColorOp, d3dTOPSelectArg1)
	com(r.dev, devSetTextureStageState, 0, d3dTSSColorArg1, d3dTATexture)
	for i := uintptr(1); i < 8; i++ {
		com(r.dev, devSetTextureStageState, i, d3dTSSColorOp, d3dTOPDisable)
	}
}

// Clear fills the window with c, premultiplied, and presents it: a frame
// with nothing drawn in it yet.
func (r *Renderer) Clear(c [4]float32) error {
	if r.dev == 0 {
		return errorNoDevice
	}
	if hr := com(r.dev, devClear, 0, 0, d3dClearTarget, dword(c), 1, 0); failed(hr) {
		return hresultError("Clear", hr)
	}
	return nil
}

// Present shows the frame drawn since the last one.
func (r *Renderer) Present() error {
	if r.dev == 0 {
		return errorNoDevice
	}
	if !r.shown {
		// Direct3D 9 drops the presents of a window that is not visible, and
		// the window this draws into is shown after its first frame: it is
		// shown here, once, so that frame reaches the screen.
		r.shown = true
		if p, _, _ := procGetParent.Call(r.hwnd); p != 0 && !visOf(p) {
			procShowWindow.Call(p, swShow)
		}
		if !visOf(r.hwnd) {
			procShowWindow.Call(r.hwnd, swShow)
		}
	}
	hr := com(r.dev, devPresent, 0, 0, 0, 0)
	if hr == d3dErrDeviceLost {
		return errDeviceLost
	}
	if failed(hr) {
		return hresultError("Present", hr)
	}
	return nil
}

// Resize tells the renderer that the window's client area changed.
func (r *Renderer) Resize(w, h int) {
	if w <= 0 || h <= 0 || (w == r.w && h == r.h) {
		return
	}
	r.resize(w, h)
}

// resize makes the back buffer w×h, as the window's client area is, and
// sets the viewport over it: Direct3D 9's back buffer keeps the size it was
// made with until the device is reset.
func (r *Renderer) resize(w, h int) {
	if w <= 0 || h <= 0 {
		return
	}
	r.w, r.h = w, h
	pp := presentParams{
		BackBufferWidth:  uint32(w),
		BackBufferHeight: uint32(h),
		BackBufferFormat: d3dFmtA8R8G8B8,
		BackBufferCount:  1,
		SwapEffect:       d3dSwapEffectDiscard,
		DeviceWindow:     r.hwnd,
		Windowed:         1,
	}
	if hr := com(r.dev, devReset, uintptr(unsafe.Pointer(&pp)), 0); failed(hr) {
		return
	}
	// A reset drops what the device made, textures included, and a managed
	// one comes back empty rather than as it was: every texture is made
	// again on the next frame.
	r.forgetTextures()
	r.setViewport()
}

// Size returns the size of the frame drawn, in pixels.
func (r *Renderer) Size() (int, int) { return r.w, r.h }

// Release frees the device and what the renderer made. It is safe to call
// more than once.
func (r *Renderer) Release() {
	if r.vertexVB != 0 {
		com(r.vertexVB, d3dRelease)
		r.vertexVB = 0
	}
	for _, t := range r.atlases {
		t.release()
	}
	r.atlases = nil
	for _, t := range r.images {
		t.release()
	}
	r.images = nil
	r.shaders.release()
	if r.dev != 0 {
		com(r.dev, d3dRelease)
		r.dev = 0
	}
	if r.d3d != 0 {
		com(r.d3d, d3dRelease)
		r.d3d = 0
	}
}

// dword packs a color of the scene, premultiplied, into the ARGB a device
// clears with.
func dword(c [4]float32) uintptr {
	b := func(v float32) uint32 {
		if v <= 0 {
			return 0
		}
		if v >= 1 {
			return 255
		}
		return uint32(v*255 + 0.5)
	}
	a := b(c[3])
	if a > 0 {
		// The color is straight; a clear takes premultiplied when the
		// window is layered, and straight otherwise.
	}
	return uintptr(a<<24 | b(c[0])<<16 | b(c[1])<<8 | b(c[2]))
}

var errDeviceLost = errors.New("d3d9: the device was lost")
