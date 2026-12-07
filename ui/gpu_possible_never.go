//go:build windows && 386

package ui

import "github.com/egoist/mygo/internal/gpu/d3d9"

// gpuPossible is asked on 386 rather than fixed: Windows XP has a Direct3D
// 9 device on a display whose driver has 3D, and none on one whose driver
// does not. A window's style depends on the answer (a frame drawn in memory
// needs the redirection bitmap that presents it), so it is asked once,
// before the first window is made, and kept.
func gpuPossible() bool { return d3d9.Available() }
