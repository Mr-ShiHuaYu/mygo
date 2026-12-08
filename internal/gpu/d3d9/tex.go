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
	surface uintptr // the level's surface, for one drawn into
	w, h    int
	bpp     int
	version uint64
	// frame is the last frame a canvas of this texture was drawn or shown
	// in, for a transient one to be freed once frames stop showing it.
	frame uint64
}

// release frees the texture.
func (t *texture) release() {
	if t.surface != 0 {
		com(t.surface, d3dRelease)
		t.surface = 0
	}
	if t.tex != 0 {
		com(t.tex, d3dRelease)
		t.tex = 0
	}
}

// makeTexture makes a texture w×h, bpp bytes a pixel, in the format a
// shader samples: A8R8G8B8, whether the pixels are colors or coverage.
//
// It is managed, the one pool this driver both locks for a write and
// samples: one in the default pool locks to a padding of 64 bytes, and one
// in system memory cannot be sampled at all.
func (r *Renderer) makeTexture(w, h, bpp int) (*texture, error) {
	if w <= 0 || h <= 0 {
		return nil, nil
	}
	format := uintptr(d3dFmtA8R8G8B8)
	t := &texture{w: w, h: h, bpp: bpp}
	hr := com(r.dev, devCreateTexture, uintptr(w), uintptr(h), 1,
		0, format, d3dPoolManaged, uintptr(unsafe.Pointer(&t.tex)), 0)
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
	dst := unsafe.Slice((*byte)(unsafe.Pointer(lr.Bits)), pitch*t.h)
	if t.bpp == 4 {
		for y := 0; y < t.h; y++ {
			copy(dst[y*pitch:y*pitch+row], pix[y*row:(y+1)*row])
		}
	} else {
		// A coverage mask goes up as A8R8G8B8 too, its coverage in the
		// alpha of a white texel: A8 is a format the drivers of the era
		// refuse.
		for y := 0; y < t.h; y++ {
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
	if img.Scene != nil {
		return r.canvasView(img)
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

// lockedRect is D3DLOCKED_RECT: the pitch of a level's rows, then the
// memory they are in. A dump of what the lock writes here shows {256,
// pointer} for a 64x64 A8R8G8B8 level, which is this order.
type lockedRect struct {
	Pitch int32
	Bits  uintptr
}

// forgetTextures drops the renderer's textures: the device has been reset,
// which frees what the default pool held, so what they pointed at is gone.
func (r *Renderer) forgetTextures() {
	for _, t := range r.atlases {
		t.release()
	}
	for _, t := range r.images {
		t.release()
	}
	r.atlases = nil
	r.images = nil
	r.maskAtlas, r.colorAtlas = 0, 0
}

// canvasView returns the texture a canvas was drawn into: the frame draws
// the canvases it shows before it builds its own, so this only looks it up.
func (r *Renderer) canvasView(img *scene.Image) uintptr {
	if t := r.canvases[img]; t != nil {
		return t.tex
	}
	return 0
}

// drawCanvases draws the canvases a scene shows into their textures, unless
// they hold their versions already.
func (r *Renderer) drawCanvases(s *scene.Scene) (err error) {
	s.EachCanvas(func(c *scene.Image) {
		if err == nil {
			err = r.drawCanvas(c)
		}
	})
	return err
}

// drawCanvas draws one canvas into its texture.
func (r *Renderer) drawCanvas(c *scene.Image) error {
	t := r.canvases[c]
	if t == nil {
		if r.canvases == nil {
			r.canvases = map[*scene.Image]*texture{}
		}
		t = &texture{}
		r.canvases[c] = t
	}
	if t.tex != 0 && t.w == c.W && t.h == c.H && t.version == c.Version() {
		return nil
	}
	if t.tex == 0 || t.w != c.W || t.h != c.H {
		t.release()
		made, err := r.makeRenderTarget(c.W, c.H)
		if err != nil {
			return err
		}
		*t = *made
		t.version = 0
	}
	cs := c.Scene
	cs.Width, cs.Height = c.W, c.H
	// The canvas may bring atlases of its own, which the glyphs in it draw
	// from, and which this frame's own glyphs do not share.
	mask, color := r.maskAtlas, r.colorAtlas
	if cs.MaskAtlas != nil && cs.MaskAtlas != nil {
		if a, err := r.syncAtlas(cs.MaskAtlas); err == nil && a != nil {
			r.maskAtlas = a.tex
		}
	}
	if cs.ColorAtlas != nil {
		if a, err := r.syncAtlas(cs.ColorAtlas); err == nil && a != nil {
			r.colorAtlas = a.tex
		}
	}
	err := r.drawTo(t, cs)
	r.maskAtlas, r.colorAtlas = mask, color
	if err != nil {
		return err
	}
	t.version = c.Version()
	return nil
}


// makeRenderTarget makes a texture a scene can be drawn into, with the
// surface that stands for it in a SetRenderTarget.
func (r *Renderer) makeRenderTarget(w, h int) (*texture, error) {
	if w <= 0 || h <= 0 {
		return nil, nil
	}
	t := &texture{w: w, h: h, bpp: 4}
	hr := com(r.dev, devCreateTexture, uintptr(w), uintptr(h), 1,
		d3dUsageRenderTarget, d3dFmtA8R8G8B8, d3dPoolDefault,
		uintptr(unsafe.Pointer(&t.tex)), 0)
	if failed(hr) || t.tex == 0 {
		return nil, fmt.Errorf("d3d9: cannot make a %dx%d render target: 0x%08x", w, h, uint32(hr))
	}
	hr = com(t.tex, texGetSurfaceLevel, 0, uintptr(unsafe.Pointer(&t.surface)))
	if failed(hr) || t.surface == 0 {
		com(t.tex, d3dRelease)
		return nil, fmt.Errorf("d3d9: no surface for a %dx%d render target: 0x%08x", w, h, uint32(hr))
	}
	return t, nil
}

// drawTo draws a scene into a texture, and puts the device's render target
// back afterwards.
func (r *Renderer) drawTo(t *texture, s *scene.Scene) error {
	var was uintptr
	if hr := com(r.dev, devGetRenderTarget, 0, uintptr(unsafe.Pointer(&was))); failed(hr) {
		return hresultError("GetRenderTarget", hr)
	}
	if hr := com(r.dev, devSetRenderTarget, 0, t.surface); failed(hr) {
		return hresultError("SetRenderTarget", hr)
	}
	// The viewport follows the target, not the window.
	com(r.dev, devSetViewport, uintptr(unsafe.Pointer(&viewport{
		Width: uint32(t.w), Height: uint32(t.h), MaxZ: 1,
	})))
	err := r.draw(s)
	com(r.dev, devSetRenderTarget, 0, was)
	if was != 0 {
		com(was, d3dRelease)
	}
	r.setViewport()
	return err
}

// sweepCanvases frees the textures of transient canvases the frame does not
// draw: an effect layer is drawn anew every frame that shows it, and its
// pixels are of no use once frames stop showing it.
func (r *Renderer) sweepCanvases(s *scene.Scene) {
	seen := map[*texture]bool{}
	s.EachCanvas(func(c *scene.Image) {
		if t := r.canvases[c]; t != nil {
			seen[t] = true
			t.frame = r.frame
		}
	})
	for img, t := range r.canvases {
		if seen[t] {
			continue
		}
		if !img.Transient {
			continue
		}
		if t.frame+2 < r.frame {
			t.release()
			delete(r.canvases, img)
		}
	}
}
