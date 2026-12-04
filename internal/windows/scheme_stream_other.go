//go:build windows && (amd64 || arm64)

package windows

// bodyStreamSeek is IStream::Seek as a COM callback, where the 64-bit move
// takes one register.
func bodyStreamSeek(this, move, origin, newPos uintptr) uintptr {
	return bodyStreamSeekAt(this, int64(move), origin, newPos)
}
