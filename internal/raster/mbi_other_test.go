//go:build windows && !386

package raster

// memoryBasicInformation is MEMORY_BASIC_INFORMATION on 64-bit Windows,
// whose PartitionId sits between AllocationProtect and RegionSize
// (mbi_386_test.go for the 32-bit layout).
type memoryBasicInformation struct {
	BaseAddress       uintptr
	AllocationBase    uintptr
	AllocationProtect uint32
	PartitionID       uint16
	_                 uint16
	RegionSize        uintptr
	State             uint32
	Protect           uint32
	Type              uint32
}
