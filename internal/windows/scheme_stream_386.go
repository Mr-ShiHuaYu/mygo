//go:build windows && 386

package windows

// bodyStreamSeek is IStream::Seek as a 386 COM callback. The 64-bit move
// goes on the stack as two 32-bit words, so every argument after it is one
// word further down than on a 64-bit machine; reading them as on amd64
// would take the high word for the origin and fail every seek.
func bodyStreamSeek(this, lo, hi, origin, newPos uintptr) uintptr {
	return bodyStreamSeekAt(this, int64(uint64(lo)|uint64(hi)<<32), origin, newPos)
}
