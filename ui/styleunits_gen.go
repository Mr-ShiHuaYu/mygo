package ui

// StyleUnitsSource returns the source of internal/styleattr/units.go for this
// build's cstyle, which differs by architecture: a 32-bit Style has
// four-byte pointers, so its offsets and unit count are not a 64-bit
// build's.
//
// It is what cmd/genunits writes, for the builds `go test` cannot make on a
// 32-bit target: the table has to match the style the build decodes.
func StyleUnitsSource() []byte {
	units, maskAt, ptrs := styleUnits()
	return unitsSource(units, maskAt, ptrs)
}
