// The shader of the Direct3D 9 renderer, written for Shader Model 3.0.
//
// VMware's adapter gives no vertex declaration: CreateVertexDeclaration
// fails there, and a vertex shader takes its input from a fixed function
// vertex format (FVF) instead. An FVF holds eight texture coordinate pairs,
// which is the sixteen floats of rect, radii, color and the texture
// rectangle. The kind a shape is rides in the position's z, which a vertex
// of this renderer has no other use for.
//
// It is shader.hlsl of package d3d11 lowered to Shader Model 3.0.

float2 gViewport : register(c0);

// The atlas a glyph samples its coverage from: one byte a texel in its
// alpha.
sampler2D gAtlas : register(s0);

// The kinds a shape can be, as gpu.Instance.Params.x says.
#define KIND_FILL    0.0
#define KIND_GLYPH   2.0
#define KIND_COLOR   3.0
#define KIND_IMAGE   4.0

struct VSOut {
	float4 pos    : POSITION;
	float2 pt     : TEXCOORD0;  // the position in pixels
	float4 rect   : TEXCOORD1;
	float4 radii  : TEXCOORD2;
	float4 color  : TEXCOORD3;
	float4 uv     : TEXCOORD4;  // the texture rectangle, normalized
	float  kind   : TEXCOORD5;  // what the shape is
};

// vs places one vertex. The eight float2s carry rect, radii, color and the
// texture rectangle, in the order the stream lays them out.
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
	// The kind rides in the position's z. It is not a depth: the clip
	// space's z below is a constant.
	o.kind = pos.z;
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

// ps paints the shape: a fill in its color, a glyph from the atlas, both
// premultiplied, as the blend state expects.
float4 ps(VSOut i) : COLOR {
	float4 c = i.color;
	c.rgb *= c.a;
	if (i.kind > KIND_GLYPH - 0.5 && i.kind < KIND_COLOR + 0.5) {
		// A glyph: its area is the glyph's bitmap, whose alpha is the
		// coverage the text was rasterized with. Its radii are the gamma
		// ratios the coverage is corrected by, not corners, so the shape is
		// the rectangle itself.
		float2 t = (i.pt - i.rect.xy) / i.rect.zw;
		float2 uv = lerp(i.uv.xy, i.uv.zw, t);
		return c * tex2D(gAtlas, uv).a;
	}
	float a = rectCoverage(i.pt, i.rect, i.radii);
	if (a <= 0)
		discard;
	return c * a;
}
