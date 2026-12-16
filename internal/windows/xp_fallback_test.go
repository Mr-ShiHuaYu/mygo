//go:build windows && (amd64 || arm64 || 386)

package windows

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
	"unsafe"
)

// shFileOpStructW has the layout of SHFILEOPSTRUCTW, which the shell reads
// by pointer: 32 bytes on 386, 56 on amd64 and arm64.
func TestSHFileOpStructWSize(t *testing.T) {
	want := uintptr(32)
	if unsafe.Sizeof(uintptr(0)) == 8 {
		want = 56
	}
	if got := unsafe.Sizeof(shFileOpStructW{}); got != want {
		t.Errorf("sizeof(SHFILEOPSTRUCTW) = %d, want %d", got, want)
	}
}

// recycleEntries and recycleNewEntry find the D item Windows XP made in
// the recycle bin folder between two listings.
func TestRecycleNewEntry(t *testing.T) {
	dir := t.TempDir()
	old := filepath.Join(dir, "D1.txt")
	if err := os.WriteFile(old, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	before := recycleEntries([]string{dir})
	added := filepath.Join(dir, "D2.txt")
	if err := os.WriteFile(added, []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	// An entry that does not start with D is not a recycled item.
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	after := recycleEntries([]string{dir})
	if got := recycleNewEntry(before, after); got != added {
		t.Errorf("recycleNewEntry = %q, want %q", got, added)
	}
	if got := recycleNewEntry(after, after); got != "" {
		t.Errorf("recycleNewEntry with no new item = %q, want none", got)
	}
}

// itemExceeds measures a file and a directory against a limit.
func TestItemExceeds(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file.bin")
	if err := os.WriteFile(file, make([]byte, 10), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "nested.bin"), make([]byte, 10), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path  string
		limit uint64
		want  bool
	}{
		{file, 9, true},
		{file, 10, false},
		{dir, 15, true},
		{dir, 20, false},
	} {
		fi, err := os.Lstat(tc.path)
		if err != nil {
			t.Fatal(err)
		}
		if got := itemExceeds(fi, tc.path, tc.limit); got != tc.want {
			t.Errorf("itemExceeds(%s, %d) = %v, want %v", tc.path, tc.limit, got, tc.want)
		}
	}
}

// keepAwakeXP holds and releases SetThreadExecutionState's request.
func TestKeepAwakeXP(t *testing.T) {
	release := keepAwakeXP(true)
	if release == nil {
		t.Fatal("keepAwakeXP returned nil")
	}
	release()
	release() // once
}

// decodeImageIcon makes an icon from a JPEG, which Windows XP has no WIC
// to decode.
func TestDecodeImageIcon(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	for y := range 8 {
		for x := range 8 {
			img.SetNRGBA(x, y, color.NRGBA{R: 30, G: 160, B: 220, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}
	icon := decodeImageIcon(buf.Bytes(), 16)
	if icon == 0 {
		t.Fatal("decodeImageIcon returned no icon")
	}
	procDestroyIcon.Call(icon)
}
