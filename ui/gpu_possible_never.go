//go:build windows && 386

package ui

// gpuPossible is false where the build has no GPU renderer: Windows XP has
// no Direct3D 11, so 386 builds draw in memory and the backend presents each
// frame through GDI (SetDIBitsToDevice).
const gpuPossible = false
