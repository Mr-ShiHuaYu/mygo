//go:build windows && 386

package d3d9

import (
	"fmt"
	"unsafe"

	"github.com/egoist/mygo/internal/scene"
)

// texture is a Direct3D 9 texture the renderer made, with the version of
// the atlas it holds: an atlas changes between frames, and the texture is
// uploaded again when its version does.
type texture struct {
	tex     uintptr
	w, h    int
	bpp     int
	version uint64
}

// release frees the texture.
func (t *texture) release() {
	if t.tex != 0 {
		com(t.tex, d3dRelease)
		t.tex = 0
	}
}

// makeTexture makes a texture w×h, bpp bytes a pixel, in the format a
// shader samples: A8 for a coverage mask, A8R8G8B8 for colors, which are
// premultiplied.
func (r *Renderer) makeTexture(w, h, bpp int) (*texture, error) {
	if w <= 0 || h <= 0 {
		return nil, nil
	}
	// A coverage mask goes up as A8R8G8B8 too, its coverage in the alpha
	// of a white texel: A8 is a format drivers of the era refuse.
	format := uintptr(d3dFmtA8R8G8B8)
	t := &texture{w: w, h: h, bpp: bpp}
	levels := uintptr(1)
	// Managed: the driver hands a lock of the whole level for these, while
	// one in the default pool locks to a padding of 64 bytes, which a write
	// of an atlas faults on.
	hr := com(r.dev, devCreateTexture, uintptr(w), uintptr(h), levels,
		0, format, d3dPoolManaged,
		uintptr(unsafe.Pointer(&t.tex)), 0)
	if failed(hr) || t.tex == 0 {
		return nil, fmt.Errorf("d3d9: cannot make a %dx%d texture: 0x%08x", w, h, uint32(hr))
	}
	return t, nil
}

// upload writes pix, rows of w*bpp bytes, into the texture.
func (r *Renderer) uploadTexture(t *texture, pix []byte) error {
	if t == nil || t.tex == 0 || len(pix) == 0 {
		return nil
	}
	// The upload goes through a texture in system memory, which
	// UpdateTexture copies into this one: LockRect on the driver here
	// hands back memory that covers only a padding, and a write there
	// faults.
	var lr lockedRect
	hr := com(t.tex, texLockRect, 0, uintptr(unsafe.Pointer(&lr)), 0, 0)
	if failed(hr) {
		return hresultError("texture LockRect", hr)
	}
	if lr.Bits == 0 {
		com(t.tex, texUnlockRect, 0)
		return fmt.Errorf("d3d9: no memory to upload a %dx%d texture", t.w, t.h)
	}
	row := t.w * 4
	pitch := int(lr.Pitch)
	if pitch < row {
		pitch = row
	}
	// The driver here locks to 64 bytes, whatever the level: the write is
	// cut to what it gives.
	size := pitch * t.h
	if size < row*t.h {
		size = row * t.h
	}
	dst := unsafe.Slice((*byte)(unsafe.Pointer(lr.Bits)), size)
	// The driver here locks to 64 bytes whatever the level, so rows are
	// written while they fit and no further: what it does not give stays
	// whatever the level held.
	rows := t.h
	if pitch > 0 && rows > len(dst)/pitch {
		rows = len(dst) / pitch
	}
	if t.bpp == 4 {
		for y := 0; y < rows; y++ {
			copy(dst[y*pitch:y*pitch+row], pix[y*row:(y+1)*row])
		}
	} else {
		// A coverage mask goes up as A8R8G8B8 too, its coverage in the
		// alpha of a white texel: A8 is a format the drivers of the era
		// refuse.
		for y := 0; y < rows; y++ {
			out := dst[y*pitch : y*pitch+row]
			in := pix[y*t.w : (y+1)*t.w]
			for x := 0; x < t.w; x++ {
				a := in[x]
				out[x*4+0] = a
				out[x*4+1] = a
				out[x*4+2] = a
				out[x*4+3] = a
			}
		}
	}
	com(t.tex, texUnlockRect, 0)
	return nil
}


// syncAtlas keeps the renderer's texture of a holds an atlas in step with
// it: made on first use, and uploaded again when the atlas changes.
func (r *Renderer) syncAtlas(a *scene.Atlas) (*texture, error) {
	if a == nil || a.W <= 0 || a.H <= 0 {
		return nil, nil
	}
	t, ok := r.atlases[a]
	if !ok || t.w != a.W || t.h != a.H {
		if ok {
			t.release()
		}
		var err error
		t, err = r.makeTexture(a.W, a.H, a.BPP)
		if err != nil {
			delete(r.atlases, a)
			return nil, err
		}
		if t == nil {
			return nil, nil
		}
		t.version = 0
		if r.atlases == nil {
			r.atlases = map[*scene.Atlas]*texture{}
		}
		r.atlases[a] = t
	}
	if t.version == 0 || t.version != atlasVersion(a) {
		if err := r.uploadTexture(t, a.Pix); err != nil {
			return nil, err
		}
		t.version = atlasVersion(a)
	}
	return t, nil
}

// atlasVersion returns what tells an atlas's contents apart from an older
// one's, which the atlas keeps for the renderers that cache it.
func atlasVersion(a *scene.Atlas) uint64 {
	return a.Version()
}

// imageView returns the texture of an image, uploading its pixels when the
// image changed: what gpu.Builder takes as its image callback.
func (r *Renderer) imageView(img *scene.Image) uintptr {
	if img == nil || img.W <= 0 || img.H <= 0 {
		return 0
	}
	t, ok := r.images[img]
	if !ok || t.w != img.W || t.h != img.H {
		if ok {
			t.release()
		}
		var err error
		// An image is premultiplied RGBA, as A8R8G8B8 holds.
		t, err = r.makeTexture(img.W, img.H, 4)
		if err != nil {
			if r.images != nil {
				delete(r.images, img)
			}
			return 0
		}
		if t == nil {
			return 0
		}
		if r.images == nil {
			r.images = map[*scene.Image]*texture{}
		}
		r.images[img] = t
		t.version = 0
	}
	if t.version != imageVersion(img) {
		if err := r.uploadTexture(t, img.Pix); err != nil {
			return 0
		}
		t.version = imageVersion(img)
	}
	return t.tex
}

// imageVersion returns what tells an image's pixels apart from an older
// ones.
func imageVersion(img *scene.Image) uint64 { return img.Version() }

// textureOf returns t's texture object, or 0.
func textureOf(t *texture) uintptr {
	if t == nil {
		return 0
	}
	return t.tex
}

// lockRect is a RECT: the area of a texture LockRect takes, or UnlockRect.
type lockRect struct{ Left, Top, Right, Bottom int32 }

// lockedRect is D3DLOCKED_RECT as this driver fills it: the memory a level
// locks into, then the pitch of its rows.
//
// The header writes it the other way round, pitch first. What this driver
// wrote at a pitch's offset was 0x1c95c0, a pointer, and nothing after it:
// the order here is the one it uses.
type lockedRect struct {
	Bits  uintptr
	Pitch int32
}
