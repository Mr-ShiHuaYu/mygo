//go:build windows && (amd64 || arm64 || 386)

package windows

import (
	"bytes"
	"image"
	"image/draw"
	"image/png"
	"math"
	"unsafe"

	"github.com/egoist/mygo/internal/platform"
)

// iconFromPNGImage decodes a PNG in Go and makes an icon of size by size
// pixels of it, with a 32-bit DIB rather than the PNG data.
//
// CreateIconFromResourceEx takes PNG-compressed icons only from Vista on;
// Windows XP fails on them and wants the older icon resource: a
// BITMAPINFOHEADER and the pixels, bottom-up with straight alpha, then the
// AND mask. The icon is returned as the caller's is, to destroy.
func iconFromPNGImage(data []byte, size int) uintptr {
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return 0
	}
	return iconFromImage(img, size)
}

// iconFromImage makes an icon of an already decoded image, fit to size by
// size pixels keeping its aspect and centered on transparent pixels. It
// is the path Windows XP takes for the icon of a notification's image,
// webp and all formats Go decodes where Windows Vista and later have WIC,
// and for app and tray icons from PNG.
func iconFromImage(img image.Image, size int) uintptr {
	nrgba := toNRGBA(img)
	if size <= 0 {
		size = nrgba.Bounds().Dx()
	}
	w, h := platform.FitIcon(nrgba.Bounds().Dx(), nrgba.Bounds().Dy(), size)
	if w == 0 || h == 0 {
		return 0
	}
	canvas := nrgba
	if w != nrgba.Bounds().Dx() || h != nrgba.Bounds().Dy() {
		canvas = image.NewNRGBA(image.Rect(0, 0, size, size))
		scaled := resizeNRGBA(nrgba, w, h)
		off := image.Pt((size-w)/2, (size-h)/2)
		draw.Draw(canvas, image.Rect(off.X, off.Y, off.X+w, off.Y+h), scaled, image.Point{}, draw.Src)
	}
	res := iconResource(canvas)
	icon, _, _ := procCreateIconFromResourceEx.Call(uintptr(unsafe.Pointer(&res[0])), uintptr(len(res)), 1, 0x00030000, uintptr(size), uintptr(size), 0)
	return icon
}

// toNRGBA copies img to an NRGBA image at the origin.
func toNRGBA(img image.Image) *image.NRGBA {
	if n, ok := img.(*image.NRGBA); ok && n.Bounds().Min == (image.Point{}) {
		return n
	}
	b := img.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			dst.Set(x, y, img.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}

// resizeNRGBA scales src to w by h pixels, averaging the source pixels each
// destination pixel covers, with alpha weighted so that transparent pixels
// do not darken the edges.
func resizeNRGBA(src *image.NRGBA, w, h int) *image.NRGBA {
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	if sw <= 0 || sh <= 0 || w <= 0 || h <= 0 {
		return dst
	}
	overlap := func(a0, a1, b0, b1 float64) float64 {
		lo, hi := math.Max(a0, b0), math.Min(a1, b1)
		if hi <= lo {
			return 0
		}
		return hi - lo
	}
	for y := 0; y < h; y++ {
		fy0, fy1 := float64(y)*float64(sh)/float64(h), float64(y+1)*float64(sh)/float64(h)
		y0 := int(math.Floor(fy0))
		y1 := int(math.Ceil(fy1))
		if y1 > sh {
			y1 = sh
		}
		for x := 0; x < w; x++ {
			fx0, fx1 := float64(x)*float64(sw)/float64(w), float64(x+1)*float64(sw)/float64(w)
			x0 := int(math.Floor(fx0))
			x1 := int(math.Ceil(fx1))
			if x1 > sw {
				x1 = sw
			}
			var r, g, b, a, wsum float64
			for sy := y0; sy < y1; sy++ {
				wy := overlap(fy0, fy1, float64(sy), float64(sy+1))
				if wy == 0 {
					continue
				}
				row := sb.Min.Y + sy
				for sx := x0; sx < x1; sx++ {
					wx := overlap(fx0, fx1, float64(sx), float64(sx+1))
					if wx == 0 {
						continue
					}
					wt := wy * wx
					i := (row-sb.Min.Y)*src.Stride + (sx-sb.Min.X)*4
					sa := float64(src.Pix[i+3])
					r += float64(src.Pix[i]) * sa * wt
					g += float64(src.Pix[i+1]) * sa * wt
					b += float64(src.Pix[i+2]) * sa * wt
					a += sa * wt
					wsum += wt
				}
			}
			if wsum == 0 || a == 0 {
				continue
			}
			j := y*dst.Stride + x*4
			dst.Pix[j] = clampByte(r / a)
			dst.Pix[j+1] = clampByte(g / a)
			dst.Pix[j+2] = clampByte(b / a)
			dst.Pix[j+3] = clampByte(a / wsum)
		}
	}
	return dst
}

func clampByte(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(math.Round(v))
}

// iconResource lays out img as CreateIconFromResourceEx takes a 32-bit
// icon on Windows XP: a BITMAPINFOHEADER of twice the height, the pixels
// bottom-up as BGRA with straight alpha, and the AND mask, which marks the
// fully transparent pixels.
func iconResource(img *image.NRGBA) []byte {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	hdr := bitmapInfoHeader{Width: int32(w), Height: int32(2 * h), Planes: 1, BitCount: 32, SizeImage: uint32(w * h * 4)}
	hdr.Size = uint32(unsafe.Sizeof(hdr))
	maskStride := (w + 31) / 32 * 4
	pixels := w * h * 4
	res := make([]byte, int(hdr.Size)+pixels+maskStride*h)
	copy(res, unsafe.Slice((*byte)(unsafe.Pointer(&hdr)), hdr.Size))
	px := res[hdr.Size:]
	mask := px[pixels:]
	for y := 0; y < h; y++ {
		row := h - 1 - y // bottom-up
		src := img.Pix[y*img.Stride:]
		dst := px[row*w*4:]
		bits := mask[row*maskStride:]
		for x := 0; x < w; x++ {
			s := src[x*4:]
			d := dst[x*4:]
			d[0], d[1], d[2], d[3] = s[2], s[1], s[0], s[3]
			if s[3] == 0 {
				bits[x/8] |= 0x80 >> (uint(x) % 8)
			}
		}
	}
	return res
}
