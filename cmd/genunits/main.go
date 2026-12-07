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

	"github.com/egoist/mygo/ui"
)

func main() {
	if err := os.WriteFile("internal/styleattr/units.go", ui.StyleUnitsSource(), 0o644); err != nil {
		log.Fatal(err)
	}
	log.Print("wrote internal/styleattr/units.go")
}
