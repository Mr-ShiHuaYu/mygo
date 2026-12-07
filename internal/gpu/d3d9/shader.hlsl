// The shader of the Direct3D 9 renderer, written for Shader Model 3.0.
//
// VMware's adapter gives no vertex declaration: CreateVertexDeclaration
// fails there, and a vertex shader takes its input from a fixed function
// vertex format (FVF) instead. An FVF holds eight texture coordinate pairs,
// so a vertex carries sixteen floats besides its position, packed here into
// the four float4s that describe the shape.
//
// It is shader.hlsl of package d3d11 lowered to Shader Model 3.0: the
// instance constants come in per vertex, glyphs sample their atlas through
// the same texture the images do, and the pixel shader instructions 3.0
// lacks are done with what it has.

float2 gViewport : register(c0);

// The atlas a glyph or an image is sampled from: coverage masks in its
// alpha, colored glyphs and images premultiplied.
sampler2D gAtlas : register(s0);

struct VSOut {
	float4 pos    : POSITION;
	float2 pt     : TEXCOORD0;  // the position in pixels
	float4 rect   : TEXCOORD1;
	float4 radii  : TEXCOORD2;
	float4 color  : TEXCOORD3;
	float4 params : TEXCOORD4;  // kind, dashed or grayscale, sigma, opacity
	float4 uv     : TEXCOORD5;  // the texture rectangle, normalized
};

// vs places one vertex. The eight float2s carry rect, radii, color, params,
// uv and the border color, in the order the stream lays them out.
VSOut vs(float3 pos : POSITION,
         float2 r01 : TEXCOORD0, float2 r23 : TEXCOORD1,
         float2 d01 : TEXCOORD2, float2 d23 : TEXCOORD3,
         float2 c01 : TEXCOORD4, float2 c23 : TEXCOORD5,
         float2 u01 : TEXCOORD6, float2 u23 : TEXCOORD7) {
	VSOut o;
	o.pos = float4(pos.x / gViewport.x * 2 - 1, 1 - pos.y / gViewport.y * 2, 0, 1);
	o.pt = pos.xy;
	o.rect = float4(r01, r23);
	o.radii = float4(d01, d23);
	o.color = float4(c01, c23);
	o.uv = float4(u01, u23);
	// The kind is in the texture rectangle's z: a fill has none, and the
	// shader tells them apart by whether the rectangle is empty.
	o.params = float4(o.uv.z > 0 ? 2 : 0, 0, 0, 0);
	return o;
}

// sdRoundRect is the signed distance to a rounded rectangle: negative
// inside.
float sdRoundRect(float2 p, float4 rect, float4 radii) {
	float2 h = rect.zw * 0.5;
	float2 q = p - rect.xy - h;
	float r = q.x < 0 ? (q.y < 0 ? radii.x : radii.w) : (q.y < 0 ? radii.y : radii.z);
	float2 a = abs(q) - h + r;
	return length(max(a, 0)) + min(max(a.x, a.y), 0) - r;
}

// coverage turns a signed distance into how much of the pixel it covers.
float coverage(float d) { return saturate(0.5 - d); }

// rectCoverage returns how much of the pixel at p a rounded rectangle
// covers: by the distance to its edge near rounded corners, and exactly,
// the area of the pixel inside it, near square ones.
float rectCoverage(float2 p, float4 rect, float4 radii) {
	float2 q = p - rect.xy - rect.zw * 0.5;
	float r = q.x < 0 ? (q.y < 0 ? radii.x : radii.w) : (q.y < 0 ? radii.y : radii.z);
	if (r > 0)
		return coverage(sdRoundRect(p, rect, radii));
	float2 c = saturate(min(rect.xy + rect.zw, p + 0.5) - max(rect.xy, p - 0.5));
	return c.x * c.y;
}

// ps paints the shape. A fill is its area in its color; a glyph (kind 2 or
// 3) samples its atlas where the atlas's alpha is the coverage; an image
// (kind 4) samples the whole texture rectangle. Every color comes out
// premultiplied, as the blend state expects.
float4 ps(VSOut i) : COLOR {
	float a = rectCoverage(i.pt, i.rect, i.radii);
	if (a <= 0)
		discard;
	float kind = i.params.x;
	if (kind > 1.5) {
		// A glyph or an image: sample where the vertex is, in texture
		// coordinates.
		float2 t = (i.pt - i.rect.xy) / i.rect.zw;
		float2 uv = lerp(i.uv.xy, i.uv.zw, t);
		float4 s = tex2D(gAtlas, uv);
		if (kind < 3.5) {
			// A coverage mask: its alpha is the coverage, the color the
			// glyph's.
			float4 c = i.color;
			c.rgb *= c.a;
			return c * s.a * a;
		}
		// An image, or a colored glyph: already premultiplied.
		return s * a;
	}
	float4 c = i.color;
	c.rgb *= c.a;
	return c * a;
}
