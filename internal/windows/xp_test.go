//go:build windows && (amd64 || arm64 || 386)

package windows

import (
	"runtime"
	"testing"
)

// xpShell skips a test of a shell behaviour Windows XP does not have: the
// recycle bin through IFileOperation, ITaskbarList3, the notification
// area refusing an icon. The code reports the missing API itself, but the
// behaviour the test describes cannot happen there.
func xpShell(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" && runtime.GOARCH == "386" {
		t.Skip("Windows XP: the shell does not do this")
	}
}
