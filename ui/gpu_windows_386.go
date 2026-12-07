//go:build windows && 386

package ui

import (
	"errors"

	"github.com/egoist/mygo/internal/gpu/d3d9"
	"github.com/egoist/mygo/internal/platform"
)

// newGPURenderer asks for a Direct3D 9 device in the surface's window.
//
// Windows XP has no Direct3D 9 device on every display it can drive, and a
// driver without 3D of its own gives none: the call fails there, and the
// window draws in memory, as it always did. A system with a device draws on
// the GPU.
func newGPURenderer(n platform.SurfaceNative) (gpuRenderer, error) {
	if n.HWND == 0 {
		return nil, errors.New("the surface has no window")
	}
	return d3d9.New(n.HWND)
}
