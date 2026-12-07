// Command genunits writes internal/styleattr/units.go from this build's
// cstyle.
//
// The table is not the same on every architecture: a 32-bit Style has
// four-byte pointers, so its offsets, its unit count and the size of its
// memory all differ from a 64-bit build's. `go test ./ui -run TestStyleUnits
// -update` writes it for the build it runs in, which a 32-bit target cannot
// do here, so this writes it from a build that can run.
//
//	go run ./cmd/genunits
package main

import (
	"log"
	"os"
	"unsafe"

	"github.com/egoist/mygo/ui"
)

func main() {
	// A 32-bit build's table goes with its own file: the two are compiled
	// side by side, a build tag picking one.
	path := "internal/styleattr/units.go"
	if unsafe.Sizeof(uintptr(0)) == 4 {
		path = "internal/styleattr/units_386.go"
	}
	if err := os.WriteFile(path, ui.StyleUnitsSource(), 0o644); err != nil {
		log.Fatal(err)
	}
	log.Print("wrote " + path)
}
