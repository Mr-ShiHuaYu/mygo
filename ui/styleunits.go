package ui

import (
	"reflect"
	"unsafe"

	"bytes"
	"fmt"
	"go/format"
	"strings"

	"github.com/egoist/mygo/internal/styleattr"
	"github.com/egoist/mygo/style"
)

// The units of a resolved style (cstyle) are what package style's
// attributes write and what merges copy one by one: a field each, but
// for edges, set by side (PaddingTop), and a pose, set by part
// (Translate, Scale). Package styleattr holds them as a table generated
// from cstyle (internal/styleattr/units.go), which styleUnits derives
// again in TestStyleUnits: a table out of date fails it, rather than
// have attributes write in the wrong place.

// A namedUnit is a unit with its name (styleattr.UnitNames).
type namedUnit struct {
	name string
	styleattr.Unit
}

// unit returns the unit named name at off, size bytes large, of kind k.
func unit(name string, off, size uintptr, k styleattr.UnitKind) namedUnit {
	if off+size > 0xffff {
		panic("ui: cstyle's unit " + name + " lies past what styleattr.Unit holds")
	}
	return namedUnit{name, styleattr.Unit{Off: uint16(off), Size: uint16(size), Kind: k}}
}

// styleUnits returns the units of cstyle, in order, its mask's offset,
// and the words of cstyle that hold pointers.
func styleUnits() (units []namedUnit, maskAt uintptr, ptrs []bool) {
	t := reflect.TypeFor[cstyle]()
	// A slot is a pointer's width, not a word: on a 32-bit build two fields
	// share a word, and a pointer in one is not a pointer in the other.
	slot := unsafe.Sizeof(uintptr(0))
	ptrs = make([]bool, t.Size()/slot)
	var mark func(t reflect.Type, at uintptr)
	mark = func(t reflect.Type, at uintptr) {
		switch t.Kind() {
		case reflect.Struct:
			for i := range t.NumField() {
				mark(t.Field(i).Type, at+t.Field(i).Offset)
			}
		case reflect.Array:
			for i := range t.Len() {
				mark(t.Elem(), at+uintptr(i)*t.Elem().Size())
			}
		case reflect.Pointer, reflect.UnsafePointer, reflect.Map, reflect.Chan, reflect.Func:
			ptrs[at/slot] = true
		case reflect.String, reflect.Slice:
			// A Slice holds a pointer and two ints; a String a pointer and
			// an int. On a 32-bit build they are four bytes each, so only
			// the first half of the word is a pointer.
			ptrs[at/slot] = true
		case reflect.Interface:
			ptrs[at/slot], ptrs[at/slot+1] = true, true
		}
	}
	mark(t, 0)
	kind := func(f reflect.StructField) styleattr.UnitKind {
		switch {
		case f.Type == reflect.TypeFor[*cstyle]():
			return styleattr.UnitState
		case f.Type.Kind() == reflect.String:
			return styleattr.UnitString
		case f.Type.Kind() == reflect.Interface:
			return styleattr.UnitInterface
		case f.Type.Kind() == reflect.Pointer:
			return styleattr.UnitPointer
		case f.Type.Kind() == reflect.Struct && f.Type.NumField() == 1 &&
			f.Type.Field(0).Type.Kind() == reflect.Pointer:
			// A struct of one pointer, as TrackList: a word on a 64-bit
			// build and half of one on a 32-bit build.
			return styleattr.UnitPointer
		}
		for w := f.Offset / slot; w <= (f.Offset+f.Type.Size()-1)/slot; w++ {
			if ptrs[w] {
				panic("ui: a style's field " + f.Name + " holds pointers among other values")
			}
		}
		return styleattr.UnitBytes
	}
	for i := range t.NumField() {
		f := t.Field(i)
		switch {
		case f.Type.Size() == 0:
			// The field that makes cstyle not comparable.
		case f.Name == "set":
			maskAt = f.Offset
		case f.Type == reflect.TypeFor[style.Edges]():
			for _, side := range [...]string{"Top", "Right", "Bottom", "Left"} {
				sf, _ := f.Type.FieldByName(side)
				units = append(units, unit(f.Name+side, f.Offset+sf.Offset, sf.Type.Size(), styleattr.UnitBytes))
			}
			sf, _ := f.Type.FieldByName("set")
			units = append(units, unit(f.Name+"Flags", f.Offset+sf.Offset, f.Type.Size()-sf.Offset, styleattr.UnitBytes))
		case f.Type == reflect.TypeFor[style.Transform]():
			for j := range f.Type.NumField() {
				sf := f.Type.Field(j)
				units = append(units, unit("Pose"+sf.Name, f.Offset+sf.Offset, sf.Type.Size(), styleattr.UnitBytes))
			}
		default:
			units = append(units, unit(f.Name, f.Offset, f.Type.Size(), kind(f)))
		}
	}
	return units, maskAt, ptrs
}

// checkStyleUnits panics if the table of units package styleattr holds is
// not cstyle's.
func checkStyleUnits() {
	units, maskAt, ptrs := styleUnits()
	if len(units) != len(styleattr.Units) || maskAt != styleattr.OffSet ||
		unsafe.Sizeof(cstyle{}) != styleattr.Size || unsafe.Sizeof(styleattr.Mem{}) != styleattr.Size {
		panic("ui: internal/styleattr/units.go is out of date: go test ./ui -run TestStyleUnits -update")
	}
	for i, u := range units {
		if u.Unit != styleattr.Units[i] || u.name != styleattr.UnitNames[i] {
			panic("ui: internal/styleattr/units.go is out of date at " + u.name + ": go test ./ui -run TestStyleUnits -update")
		}
	}
	mem := reflect.TypeFor[styleattr.Mem]()
	// A slot is a pointer's width: 4 bytes on 386, 8 otherwise. ptrs is
	// indexed by slot (see styleUnits), so the Mem check must be too.
	slot := unsafe.Sizeof(uintptr(0))
	for i := range mem.NumField() {
		f := mem.Field(i)
		p := f.Type.Kind() == reflect.UnsafePointer
		for w := f.Offset / slot; w < (f.Offset+f.Type.Size())/slot; w++ {
			if ptrs[w] != p {
				panic("ui: internal/styleattr/units.go is out of date (Mem): go test ./ui -run TestStyleUnits -update")
			}
		}
	}
}

// styleUnitsSource returns units.go for cstyle.
func styleUnitsSource() []byte {
	units, maskAt, ptrs := styleUnits()
	return unitsSource(units, maskAt, ptrs)
}

// unitsSource returns the source of units.go: the units' constants and
// table, and Mem, a struct of cstyle's size with pointers where it has
// them.
func unitsSource(units []namedUnit, maskAt uintptr, ptrs []bool) []byte {
	var b bytes.Buffer
	// The table is not the same on every architecture: a 32-bit Style has
	// four-byte pointers, so it has a file of its own, written by
	// cmd/genunits from a build of that architecture.
	hdr := "//go:build !386\n\n// Code generated by go test ./ui -run TestStyleUnits -update from ui's cstyle; DO NOT EDIT.\n"
	if unsafe.Sizeof(uintptr(0)) == 4 {
		hdr = "//go:build 386\n\n// Code generated by go run ./cmd/genunits from ui's cstyle; DO NOT EDIT.\n"
	}
	fmt.Fprintf(&b, "%s\npackage styleattr\n\nimport \"unsafe\"\n\n", hdr)
	words := (len(units) + 63) / 64
	fmt.Fprintf(&b, "// MaskWords is the size of a resolved style's mask of set units, in\n// words; OffSet is its offset, Size the size of a resolved style.\nconst (\n\tMaskWords = %d\n\tOffSet uintptr = %d\n\tSize uintptr = %d\n\tNUnits = %d\n)\n\n", words, maskAt, len(ptrs)*int(unsafe.Sizeof(uintptr(0))), len(units))
	b.WriteString("// The units of a resolved style, by their names.\nconst (\n")
	for i, u := range units {
		fmt.Fprintf(&b, "\tU%s = %d\n", upper(u.name), i)
	}
	b.WriteString(")\n\n// The offsets of the units.\nconst (\n")
	for _, u := range units {
		fmt.Fprintf(&b, "\tOff%s uintptr = %d\n", upper(u.name), u.Off)
	}
	b.WriteString(")\n\n// Units are the units of a resolved style.\nvar Units = [NUnits]Unit{\n")
	kinds := [...]string{"UnitBytes", "UnitPointer", "UnitString", "UnitInterface", "UnitState"}
	for _, u := range units {
		fmt.Fprintf(&b, "\t{%d, %d, %s},\n", u.Off, u.Size, kinds[u.Kind])
	}
	b.WriteString("}\n\n// UnitNames are the names of the units, which the inspector reads.\nvar UnitNames = [NUnits]string{\n")
	for _, u := range units {
		fmt.Fprintf(&b, "\t%q,\n", u.name)
	}
	b.WriteString("}\n\n// stateUnits are the bits of the units that are states.\nvar stateUnits = [MaskWords]uint64{")
	var m [8]uint64
	for i, u := range units {
		if u.Kind == styleattr.UnitState {
			m[i/64] |= 1 << (i % 64)
		}
	}
	for w := range words {
		if w > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "%#x", m[w])
	}
	b.WriteString("}\n\n// Mem is a resolved style's memory: as large, with pointers where it\n// has them, so that a style package ui will read is made with them.\ntype Mem struct {\n")
	for i := 0; i < len(ptrs); {
		j := i
		for j < len(ptrs) && ptrs[j] == ptrs[i] {
			j++
		}
		if ptrs[i] {
			for range j - i {
				b.WriteString("\t_ unsafe.Pointer\n")
			}
		} else {
			fmt.Fprintf(&b, "\t_ [%d]uintptr\n", j-i)
		}
		i = j
	}
	b.WriteString("}\n")
	src, err := format.Source(b.Bytes())
	if err != nil {
		panic(err)
	}
	return src
}

func upper(s string) string { return strings.ToUpper(s[:1]) + s[1:] }
