//go:build windows && 386

package d3d9

import (
	"unsafe"

	"github.com/egoist/mygo/internal/gpu"
)

// vertStride is one vertex of the stream: the corner at the frame's
// position, then the shape's fields as eight float2s, which is all a fixed
// function vertex format holds: rect, radii, color and the texture
// rectangle, each pair of float2s making one float4.
const vertStride = 3*4 + 8*2*4

// fvf is the vertex format: a position and eight texture coordinate pairs,
// which is what a vertex shader takes its input from where the device has
// no vertex declaration (see shader.hlsl).
const fvf = d3dFVFXYZ | 8<<8

// quad is the four corners of a triangle strip, in unit coordinates: the
// vertex shader places each at the shape's rectangle.
var quad = [...]float32{
	0, 0,
	1, 0,
	0, 1,
	1, 1,
}

// verts lays the vertices of a frame's instances out for the stream.
type verts struct {
	buf []byte
}

// reset makes room for n quads.
func (v *verts) reset(n int) {
	need := n * 4 * vertStride
	if cap(v.buf) < need {
		v.buf = make([]byte, need)
	}
	v.buf = v.buf[:need]
}

// write lays the four vertices of instance i out at quad index q.
func (v *verts) write(q int, in *gpu.Instance) {
	base := q * 4 * vertStride
	if base+4*vertStride > len(v.buf) {
		return
	}
	for c := 0; c < 4; c++ {
		off := base + c*vertStride
		f := unsafe.Slice((*float32)(unsafe.Pointer(&v.buf[off])), 3+16)
		// The corner, inside the rectangle the instance gives.
		f[0] = in.Rect[0] + quad[c*2]*in.Rect[2]
		f[1] = in.Rect[1] + quad[c*2+1]*in.Rect[3]
		// The kind rides in the position's z: the shader reads it as one
		// and writes the clip space's z as zero, so it is not a depth.
		f[2] = in.Params[0]
		// rect, radii, color and the texture rectangle, each as four floats.
		copy(f[3:7], in.Rect[:])
		copy(f[7:11], in.Radii[:])
		copy(f[11:15], in.Color[:])
		copy(f[15:19], in.UV[:])
	}
}
