package ui

import (
	"bytes"
	"flag"
	"fmt"
	"go/format"
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/internal/styleattr"
)

var update = flag.Bool("update", false, "write generated files again")

// TestStyleUnits checks that internal/styleattr/units.go holds the units
// of cstyle; -update writes it again.
func TestStyleUnits(t *testing.T) {
	src := styleUnitsSource()
	const path = "../internal/styleattr/units.go"
	if *update {
		if err := os.WriteFile(path, src, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, src) {
		t.Fatal("internal/styleattr/units.go is out of date: go test ./ui -run TestStyleUnits -update")
	}
	checkStyleUnits() // and Mem has its pointers where cstyle does
}

