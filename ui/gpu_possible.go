//go:build !(windows && 386)

package ui

// gpuPossible is true where the build may have a GPU renderer: the platform
// has one, and the driver may still refuse it.
func gpuPossible() bool { return true }
