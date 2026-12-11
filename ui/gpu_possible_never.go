//go:build windows && 386

package ui

import (
	"os"

	"github.com/egoist/mygo/internal/gpu/d3d11/device"
)

// gpuPossible reports whether a 32-bit Windows build can use a GPU renderer.
//
// Upstream registers the same Direct3D 11 renderer on every Windows build and
// lets device creation decide: a machine with no D3D11 falls back to drawing
// in memory. This build does the same. The only thing decided here is whether
// the backend keeps a window's redirection bitmap: XP has no d3d11.dll, so its
// frames go through GDI and that bitmap must stay. A 32-bit process on a
// modern Windows finds the DLL in its system directory (SysWOW64) and draws
// on the GPU as any other Windows build does.
var gpuPossible = hasD3D11()

func hasD3D11() bool {
	_, err := os.Stat(device.SystemDir() + `\d3d11.dll`)
	return err == nil
}
