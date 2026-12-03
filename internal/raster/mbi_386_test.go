//go:build windows && 386

package raster

// memoryBasicInformation is MEMORY_BASIC_INFORMATION on 32-bit Windows,
// where RegionSize follows AllocationProtect with no PartitionId between
// them: VirtualQuery fills in what it knows, so a padded structure reads
// every field past that one at the wrong offset.
type memoryBasicInformation struct {
	BaseAddress       uintptr
	AllocationBase    uintptr
	AllocationProtect uint32
	RegionSize        uintptr
	State             uint32
	Protect           uint32
	Type              uint32
}
