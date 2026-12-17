//go:build !((darwin || linux) && (amd64 || arm64 || loong64 || 386) || windows && (amd64 || arm64 || loong64))

package ffi

import "errors"

const supported = false

func open(string) (uintptr, error)            { return 0, errors.ErrUnsupported }
func symbol(uintptr, string) (uintptr, error) { return 0, errors.ErrUnsupported }
func register(any, uintptr, string) error     { return errors.ErrUnsupported }
