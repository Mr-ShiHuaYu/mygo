//go:build windows && (amd64 || arm64 || 386)

package windows

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"unsafe"
)

var (
	procGetObjectW     = gdi32.NewProc("GetObjectW")
	procSHGetFileInfoW = shell32.NewProc("SHGetFileInfoW")
	procDrawIconEx     = user32.NewProc("DrawIconEx")

	iidIShellItemImageFactory = guid("bcc18b79-ba16-442f-80c4-8a59c30c463b")
)

// dibSection is DIBSECTION, which GetObject fills for a DIB section.
type dibSection struct {
	bmType, bmWidth, bmHeight, bmWidthBytes int32
	bmPlanes, bmBitsPixel                   uint16
	bmBits                                  uintptr
	biSize                                  uint32
	biWidth, biHeight                       int32
	// The rest of BITMAPINFOHEADER, dsBitfields, dshSection and dsOffset.
	rest [7]uint32
	_    [3]uint32
	_    uintptr
	_    uint32
}

// FileIcon returns the icon Explorer shows for a file, a folder or an
// application, or for a shell item such as shell:AppsFolder\<AppUserModelID>
// (IShellItemImageFactory, without thumbnails), as Windows draws it for
// size by size pixels.
func (shell) FileIcon(path string, size int) ([]byte, error) {
	if !has(procSHCreateItemFromParsingName) {
		// Windows XP has no IShellItemImageFactory: SHGetFileInfoW gives
		// the icon Explorer shows, which DrawIconEx draws at size.
		return shellIconXP(path, size, false)
	}
	var factory uintptr
	if r, _, _ := procSHCreateItemFromParsingName.Call(uintptr(unsafe.Pointer(u16(path))), 0, uintptr(unsafe.Pointer(&iidIShellItemImageFactory)), uintptr(unsafe.Pointer(&factory))); failed(r) || factory == 0 {
		return nil, hresultError(fmt.Sprintf("finding %q", path), r)
	}
	defer release(factory)
	return factoryIcon(factory, size, path)
}

// TypeIcon returns the icon Explorer shows for files with the extension
// ext, that of a simple ID list of such a name, which needs no file, drawn
// as FileIcon draws its icon.
func (shell) TypeIcon(ext string, size int) ([]byte, error) {
	path := filepath.Join(os.TempDir(), "file."+ext)
	if !has(procSHSimpleIDListFromPath) || !has(procSHCreateItemFromIDList) {
		// Windows XP: the icon of the extension, from a name that need
		// not exist, through the shell's file information.
		return shellIconXP(path, size, true)
	}
	pidl, _, _ := procSHSimpleIDListFromPath.Call(uintptr(unsafe.Pointer(u16(path))))
	if pidl == 0 {
		return nil, fmt.Errorf("mygo: no ID list for %q", path)
	}
	defer procCoTaskMemFree.Call(pidl)
	var factory uintptr
	if r, _, _ := procSHCreateItemFromIDList.Call(pidl, uintptr(unsafe.Pointer(&iidIShellItemImageFactory)), uintptr(unsafe.Pointer(&factory))); failed(r) || factory == 0 {
		return nil, hresultError(fmt.Sprintf("finding %q", path), r)
	}
	defer release(factory)
	return factoryIcon(factory, size, path)
}

// factoryIcon draws the icon of an IShellItemImageFactory, without
// thumbnails, for size by size pixels, as a PNG.
func factoryIcon(factory uintptr, size int, path string) ([]byte, error) {
	const iconOnly = 0x4 // SIIGBF_ICONONLY
	var hbm uintptr
	// The SIZE arrives by value: two argument words on 32-bit Windows.
	args := append(sizeArgs(int32(size)), iconOnly, uintptr(unsafe.Pointer(&hbm)))
	if r := comCall(factory, 3, args...); failed(r) || hbm == 0 { // GetImage
		return nil, hresultError(fmt.Sprintf("the icon of %q", path), r)
	}
	defer procDeleteObject.Call(hbm)
	img, err := imageOfDIB(hbm)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// imageOfDIB copies a 32-bit DIB section of the shell, whose pixels are
// BGRA with straight alpha (TestFileIconAlpha), as Go's NRGBA images are.
func imageOfDIB(hbm uintptr) (*image.NRGBA, error) {
	var ds dibSection
	if r, _, _ := procGetObjectW.Call(hbm, unsafe.Sizeof(ds), uintptr(unsafe.Pointer(&ds))); r == 0 || ds.bmBits == 0 || ds.bmBitsPixel != 32 {
		return nil, fmt.Errorf("mygo: the icon is not a 32-bit DIB section (%d bits)", ds.bmBitsPixel)
	}
	w, h := int(ds.bmWidth), int(ds.bmHeight)
	stride := int(ds.bmWidthBytes)
	src := unsafe.Slice((*byte)(native(ds.bmBits)), stride*h)
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		row := y
		if ds.biHeight > 0 { // bottom-up
			row = h - 1 - y
		}
		s := src[row*stride:]
		d := img.Pix[y*img.Stride:]
		for x := range w {
			d[4*x], d[4*x+1], d[4*x+2], d[4*x+3] = s[4*x+2], s[4*x+1], s[4*x], s[4*x+3]
		}
	}
	return img, nil
}

// shFileInfoW is SHFILEINFOW.
type shFileInfoW struct {
	Icon        uintptr
	IconIndex   int32
	Attributes  uint32
	DisplayName [260]uint16
	TypeName    [80]uint16
}

// shellIconXP returns the icon Explorer shows for path, at size pixels, as
// a PNG, through SHGetFileInfoW and DrawIconEx: the Win32 APIs Windows XP
// has, where IShellItemImageFactory does not exist. With useAttributes the
// path need not exist and its extension picks the icon (SHGFI_USEFILEATTRIBUTES).
func shellIconXP(path string, size int, useAttributes bool) ([]byte, error) {
	const (
		shgfiIcon              = 0x100
		shgfiSmallIcon         = 0x1
		shgfiUseFileAttributes = 0x10
		fileAttributeNormal    = 0x80
		diNormal               = 0x3
	)
	if size <= 0 {
		size = 32
	}
	flags := uintptr(shgfiIcon)
	if useAttributes {
		flags |= shgfiUseFileAttributes
	} else if size <= 16 {
		flags |= shgfiSmallIcon
	}
	var sfi shFileInfoW
	r, _, err := procSHGetFileInfoW.Call(
		uintptr(unsafe.Pointer(u16(path))),
		uintptr(fileAttributeNormal),
		uintptr(unsafe.Pointer(&sfi)),
		unsafe.Sizeof(sfi),
		flags,
	)
	if r == 0 || sfi.Icon == 0 {
		return nil, fmt.Errorf("mygo: no icon for %q: %v", path, err)
	}
	defer procDestroyIcon.Call(sfi.Icon)
	bmp := newBitmap(0, int32(size), int32(size))
	if bmp == nil {
		return nil, fmt.Errorf("mygo: cannot draw the icon of %q", path)
	}
	defer bmp.free()
	if r, _, _ := procDrawIconEx.Call(bmp.dc, 0, 0, sfi.Icon, uintptr(size), uintptr(size), 0, 0, diNormal); r == 0 {
		return nil, fmt.Errorf("mygo: cannot draw the icon of %q", path)
	}
	// A 32-bit icon brings its alpha; an older one has none, and
	// DrawIconEx leaves the alpha zero where it drew its colour.
	hasAlpha := false
	for _, px := range bmp.px {
		if px>>24 != 0 {
			hasAlpha = true
			break
		}
	}
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	for i, px := range bmp.px {
		a := uint8(px >> 24)
		if !hasAlpha && px&0xFFFFFF != 0 {
			a = 0xFF
		}
		img.Pix[4*i], img.Pix[4*i+1], img.Pix[4*i+2], img.Pix[4*i+3] = uint8(px>>16), uint8(px>>8), uint8(px), a
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
