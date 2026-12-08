//go:build windows && 386

package d3d9

import (
	"unsafe"

	"github.com/egoist/mygo/internal/gpu"
	"github.com/egoist/mygo/internal/scene"
)

// shaders are the vertex and pixel shader the renderer binds.
type shaders struct {
	vs, ps   uintptr
	compiled bool
}

// init makes the shader objects from the byte code gen.go wrote.
func (s *shaders) init(dev uintptr) error {
	if s.compiled {
		return nil
	}
	// The byte code is copied out of the package's array, and its address
	// kept alive across the call: Direct3D reads it as the call runs.
	vsCode := append([]byte(nil), vsFill...)
	psCode := append([]byte(nil), psFill...)
	hr := com(dev, devCreateVertexShader, uintptr(unsafe.Pointer(&vsCode[0])), uintptr(unsafe.Pointer(&s.vs)))
	keepAlive(vsCode)
	if failed(hr) {
		return hresultError("CreateVertexShader", hr)
	}
	hr = com(dev, devCreatePixelShader, uintptr(unsafe.Pointer(&psCode[0])), uintptr(unsafe.Pointer(&s.ps)))
	keepAlive(psCode)
	if failed(hr) {
		return hresultError("CreatePixelShader", hr)
	}
	s.compiled = true
	return nil
}

// release frees the shader objects.
func (s *shaders) release() {
	if s.vs != 0 {
		com(s.vs, d3dRelease)
		s.vs = 0
	}
	if s.ps != 0 {
		com(s.ps, d3dRelease)
		s.ps = 0
	}
	s.compiled = false
}

// drawScene draws the instances of b, each batch within its scissor.
func (r *Renderer) drawScene(b *gpu.Builder) error {
	if err := r.ensureStream(); err != nil {
		return err
	}
	if hr := com(r.dev, devBeginScene); failed(hr) {
		return hresultError("BeginScene", hr)
	}
	defer com(r.dev, devEndScene)

	com(r.dev, devSetVertexShader, r.shaders.vs)
	com(r.dev, devSetPixelShader, r.shaders.ps)
	com(r.dev, devSetFVF, fvf)
	// The vertex shader writes clip space itself, so the fixed function
	// matrices that would transform it again are the identity: Direct3D 9's
	// own default projection is not, and would scale the frame away.
	identity := [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
	com(r.dev, devSetTransform, d3dTSWorld, uintptr(unsafe.Pointer(&identity[0])))
	com(r.dev, devSetTransform, d3dTSView, uintptr(unsafe.Pointer(&identity[0])))
	com(r.dev, devSetTransform, d3dTSProjection, uintptr(unsafe.Pointer(&identity[0])))
	// The viewport is the shader's only constant, in register c0.
	vp := [4]float32{float32(r.w), float32(r.h), 0, 0}
	com(r.dev, devSetVertexShaderConstantF, 0, uintptr(unsafe.Pointer(&vp[0])), 1)
	com(r.dev, devSetStreamSource, 0, r.vertexVB, 0, vertStride)
	bound := uintptr(0)

	for i := range b.Batches {
		bt := &b.Batches[i]
		if bt.Count == 0 {
			continue
		}
		// A batch of glyphs samples the atlas its glyphs came from; one of
		// images, the image's own texture. The builder joins a batch of
		// few pixels into its neighbour whatever their class, so a batch
		// says which from what its first instance is.
		want := bt.Image
		if want == 0 {
			// The builder joins a batch of few pixels into its neighbour
			// whatever their class, so a batch holds fills and glyphs
			// both: the atlas is bound if any instance in it samples one.
			for k := 0; k < bt.Count; k++ {
				switch b.Instances[bt.Start+k].Params[0] {
				case 2:
					want = r.maskAtlas
				case 3:
					want = r.colorAtlas
				}
				if want != 0 {
					break
				}
			}
		}
		if want != bound {
			bound = want
			if bound != 0 {
				com(r.dev, devSetTexture, 0, bound)
			}
		}
		r.setScissor(bt.Scissor)
		// A triangle strip joins its last triangle to the next quad's
		// first, so each instance's four vertices are a draw of their own.
		// Each quad is drawn from its own offset in the stream rather than
		// from a vertex index: a driver of the era ignores the index when
		// the stream's vertex shader is set, and a batch would draw its
		// first quad over and over.
		for k := 0; k < bt.Count; k++ {
			in := &b.Instances[bt.Start+k]
			if want == 0 && (in.Params[0] == 2 || in.Params[0] == 3) {
				want = r.maskAtlas
				if in.Params[0] == 3 {
					want = r.colorAtlas
				}
			}
			if want != 0 && want != bound {
				bound = want
				com(r.dev, devSetTexture, 0, bound)
			}
			off := uintptr((bt.Start + k) * 4 * vertStride)
			com(r.dev, devSetStreamSource, 0, r.vertexVB, off, vertStride)
			if hr := com(r.dev, devDrawPrimitive, d3dPTTriangleStrip, 0, 2); failed(hr) {
				return hresultError("DrawPrimitive", hr)
			}
		}
	}
	return nil
}

// setScissor cuts the frame to sc, in pixels.
func (r *Renderer) setScissor(sc gpu.Scissor) {
	if sc.Right <= sc.Left || sc.Bottom <= sc.Top {
		sc = gpu.Scissor{Right: int32(r.w), Bottom: int32(r.h)}
	}
	rect := scissorRect{sc.Left, sc.Top, sc.Right, sc.Bottom}
	com(r.dev, devSetScissorRect, uintptr(unsafe.Pointer(&rect)))
}

// ensureStream makes the vertex buffer the frame's vertices go to, growing
// it as the frame needs.
func (r *Renderer) ensureStream() error {
	if r.vertexVB != 0 && r.vertexCap >= len(r.pending.buf)/vertStride {
		return nil
	}
	if r.vertexVB != 0 {
		com(r.vertexVB, d3dRelease)
		r.vertexVB = 0
	}
	n := len(r.pending.buf) / vertStride
	if n == 0 {
		n = 4
	}
	capacity := max(n*3/2, 1024)
	// The default pool, not managed: this driver faults on a managed one.
	if hr := com(r.dev, devCreateVertexBuffer, uintptr(capacity*vertStride),
		d3dUsageSoftwareProcessing|d3dUsageWriteOnly|d3dUsageDynamic, 0,
		d3dPoolDefault, uintptr(unsafe.Pointer(&r.vertexVB)), 0); failed(hr) {
		r.vertexCap = 0
		return hresultError("CreateVertexBuffer", hr)
	}
	r.vertexCap = capacity
	return nil
}

// upload copies the frame's vertices into the vertex buffer.
func (r *Renderer) upload() error {
	if len(r.pending.buf) == 0 {
		return nil
	}
	var locked uintptr
	if hr := com(r.vertexVB, vbLock, 0, uintptr(len(r.pending.buf)),
		uintptr(unsafe.Pointer(&locked)), 0); failed(hr) {
		return hresultError("vertex buffer Lock", hr)
	}
	copy(unsafe.Slice((*byte)(unsafe.Pointer(locked)), len(r.pending.buf)), r.pending.buf)
	com(r.vertexVB, vbUnlock)
	return nil
}

// Render draws s, and presents it: the toolkit's name for a frame.
func (r *Renderer) Render(s *scene.Scene) error {
	if r.dev == 0 {
		return errorNoDevice
	}
	if r.w != s.Width || r.h != s.Height {
		r.resize(s.Width, s.Height)
	}
	// The atlases the glyphs come from, uploaded before the frame draws
	// them, and the textures of the images it shows.
	// The canvases the frame shows are drawn first, into textures of their
	// own, since the frame samples them as it builds.
	r.frame++
	if err := r.drawCanvases(s); err != nil {
		return err
	}
	r.sweepCanvases(s)
	mask, err := r.syncAtlas(s.MaskAtlas)
	if err != nil {
		return err
	}
	color, err := r.syncAtlas(s.ColorAtlas)
	if err != nil {
		return err
	}
	r.maskAtlas, r.colorAtlas = textureOf(mask), textureOf(color)
	if err := r.draw(s); err != nil {
		return err
	}
	return r.Present()
}

// draw builds and draws a scene into the render target the device has, with
// no present: a canvas is a scene drawn into a texture of its own, from
// inside the frame that shows it.
func (r *Renderer) draw(s *scene.Scene) error {
	b := &gpu.Builder{}
	// Batches separated by class, so that a batch of glyphs is bound to the
	// atlas its coverage comes from and one of fills to none.
	b.Classes = true
	b.Build(s, r.imageView)
	if len(b.Instances) == 0 {
		return r.Clear(s.Clear.Premul(1))
	}
	r.pending.reset(len(b.Instances))
	for i := range b.Instances {
		r.pending.write(i, &b.Instances[i])
	}
	if err := r.ensureStream(); err != nil {
		return err
	}
	if err := r.upload(); err != nil {
		return err
	}
	if err := r.Clear(s.Clear.Premul(1)); err != nil {
		return err
	}
	return r.drawScene(b)
}

// keepAlive keeps b where it is until the call that read it returns.
func keepAlive(b []byte) { _ = b }
