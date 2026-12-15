//go:build windows && (amd64 || arm64 || 386)

package windows

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// iconFromPNGImage builds the 32-bit DIB icon resource Windows XP accepts,
// from a PNG decoded in Go: CreateIconFromResourceEx makes an icon of it.
func TestIconFromPNGImage(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	for y := range 16 {
		for x := range 16 {
			if x == 0 && y == 0 {
				continue // transparent corner
			}
			img.SetNRGBA(x, y, color.NRGBA{R: 220, G: 40, B: 30, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	icon := iconFromPNGImage(buf.Bytes(), 16)
	if icon == 0 {
		t.Fatal("iconFromPNGImage returned no icon")
	}
	defer procDestroyIcon.Call(icon)

	// The transparent corner stays transparent and the rest opaque when
	// the icon is drawn.
	bmp := newBitmap(0, 16, 16)
	if bmp == nil {
		t.Fatal("no bitmap")
	}
	defer bmp.free()
	if r, _, _ := procDrawIconEx.Call(bmp.dc, 0, 0, icon, 16, 16, 0, 0, 3); r == 0 {
		t.Fatal("DrawIconEx failed")
	}
	if a := uint8(bmp.px[0] >> 24); a != 0 {
		t.Errorf("corner alpha = %d, want 0", a)
	}
	if a := uint8(bmp.px[15] >> 24); a == 0 {
		t.Errorf("painted pixel alpha = 0, want opaque")
	}
}

// iconFromPNGImage scales a larger image to the requested icon size.
func TestIconFromPNGImageScales(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	for i := range img.Pix {
		img.Pix[i] = 0xFF
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	icon := iconFromPNGImage(buf.Bytes(), 32)
	if icon == 0 {
		t.Fatal("iconFromPNGImage returned no icon")
	}
	procDestroyIcon.Call(icon)
}

// shellIconXP draws the icon of a file and of an extension through
// SHGetFileInfoW and DrawIconEx, the path Windows XP takes.
func TestShellIconXP(t *testing.T) {
	path := filepath.Join(os.Getenv("SystemRoot"), "System32", "notepad.exe")
	for _, tc := range []struct {
		name string
		path string
		attr bool
	}{
		{"file", path, false},
		{"type", filepath.Join(os.TempDir(), "file.txt"), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := shellIconXP(tc.path, 32, tc.attr)
			if err != nil {
				t.Fatal(err)
			}
			cfg, err := png.DecodeConfig(bytes.NewReader(data))
			if err != nil {
				t.Fatalf("not a PNG: %v", err)
			}
			if cfg.Width != 32 || cfg.Height != 32 {
				t.Errorf("icon is %dx%d, want 32x32", cfg.Width, cfg.Height)
			}
			img, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatal(err)
			}
			opaque := false
			for y := range 32 {
				for x := range 32 {
					if _, _, _, a := img.At(x, y).RGBA(); a != 0 {
						opaque = true
					}
				}
			}
			if !opaque {
				t.Error("the icon is fully transparent")
			}
		})
	}
}
