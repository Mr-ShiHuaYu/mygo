//go:build windows && !386

package windows

// streamRewind seeks a stream to its start (stream_386.go for the 386
// argument layout).
func streamRewind(s uintptr) { comCall(s, 5, 0, streamSeekSet, 0) }
