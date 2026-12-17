// Windows on 386 is left out: syscall.SyscallN there reports only the low
// word of a 64-bit return, so purego hands back garbage in the high one,
// and a binding that returns wrong values is worse than none. Binding
// reports ErrUnsupported there instead.
//
//go:build (darwin || linux) && (amd64 || arm64 || loong64 || 386) || windows && (amd64 || arm64 || loong64)

package ffi

import (
	"fmt"

	"github.com/ebitengine/purego"
)

const supported = true

// register makes the function fptr points to call the C function at addr,
// reporting the signatures purego cannot pass as errors rather than panics.
func register(fptr any, addr uintptr, name string) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("ffi: binding %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, addr)
	return nil
}
