//go:build windows && (amd64 || arm64 || 386)

package windows

import (
	"path/filepath"
	"testing"
	"unsafe"
)

func TestLegacyDialogLayouts(t *testing.T) {
	ptr := unsafe.Sizeof(uintptr(0))
	wantOpen := uintptr(88)
	wantBrowse := uintptr(32)
	if ptr == 8 {
		wantOpen = 152
		wantBrowse = 64
	}
	if got := unsafe.Sizeof(openFileNameW{}); got != wantOpen {
		t.Errorf("openFileNameW size = %d, want %d", got, wantOpen)
	}
	if got := unsafe.Sizeof(browseInfoW{}); got != wantBrowse {
		t.Errorf("browseInfoW size = %d, want %d", got, wantBrowse)
	}
}

func TestParseLegacyOpenPaths(t *testing.T) {
	toW := func(s string) []uint16 {
		return append(utf16z(s), 0)
	}
	single := toW(filepath.Join(`C:/data`, "a.www"))
	if got := parseLegacyOpenPaths(single); len(got) != 1 || got[0] != filepath.Join(`C:/data`, "a.www") {
		t.Errorf("single = %q", got)
	}
	multi := []uint16{}
	for _, s := range []string{`C:/data`, "a.txt", "b.txt", ""} {
		multi = append(multi, utf16z(s)...)
	}
	got := parseLegacyOpenPaths(multi)
	if len(got) != 2 || got[0] != filepath.Join(`C:/data`, "a.txt") || got[1] != filepath.Join(`C:/data`, "b.txt") {
		t.Errorf("multi = %q", got)
	}
	spec, ext := legacyFilterSpec(nil)
	if ext != "" || len(spec) < 4 || spec[len(spec)-1] != 0 || spec[len(spec)-2] != 0 {
		t.Errorf("empty filter spec = %v ext=%q", spec, ext)
	}
}
