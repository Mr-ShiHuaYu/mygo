//go:build windows && 386

// Command ffi-probe checks purego's 386 Windows calling convention against
// msvcrt: a 32-bit argument and result, then a 64-bit one.
package main

import (
	"fmt"
	"syscall"

	"github.com/ebitengine/purego"
)

func main() {
	lib, err := syscall.LoadLibrary("msvcrt.dll")
	if err != nil {
		fmt.Println("load:", err)
		return
	}
	proc := func(name string) uintptr {
		p, err := syscall.GetProcAddress(lib, name)
		if err != nil {
			fmt.Println("proc", name, err)
			return 0
		}
		return uintptr(p)
	}

	var abs func(int32) int32
	purego.RegisterFunc(&abs, proc("abs"))
	fmt.Printf("abs(-7)=%d\n", abs(-7))

	var labs func(int64) int64
	purego.RegisterFunc(&labs, proc("labs"))
	fmt.Printf("labs(-3)=%d\n", labs(-3))
	fmt.Printf("labs(-7000000000)=%d\n", labs(-7000000000))
}
