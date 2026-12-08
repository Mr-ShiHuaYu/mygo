//go:build windows && 386

package ui

import (
	"errors"

	"github.com/egoist/mygo/internal/platform"
)

// Windows XP has no Direct3D 11, so 386 builds never register a GPU renderer.
// prepareGPU stays nil and makeGPU returns early; windows draw in memory and
// the backend presents each frame with GDI (SetDIBitsToDevice). This mirrors
// setting MYGO_GPU=0, but is compiled in rather than requiring an env var.
func newGPURenderer(platform.SurfaceNative) (gpuRenderer, error) {
	return nil, errors.New("mygo: no GPU renderer on Windows XP; drawing in memory")
}
