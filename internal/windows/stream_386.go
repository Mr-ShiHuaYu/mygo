//go:build windows && 386

package windows

// streamRewind seeks a stream to its start. IStream::Seek takes a 64-bit
// offset, which on 386 goes on the stack as two 32-bit arguments, where a
// 64-bit machine passes it in one register.
func streamRewind(s uintptr) { comCall(s, 5, 0, 0, streamSeekSet, 0) }
