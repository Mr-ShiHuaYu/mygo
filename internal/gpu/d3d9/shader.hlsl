// The shader of the Direct3D 9 renderer, written for Shader Model 3.0.
//
// VMware's adapter, and the drivers of the era this renderer serves, give
// no vertex declaration: CreateVertexDeclaration fails there, and a vertex
// shader takes its input from a fixed function vertex format (FVF) instead.
// An FVF holds eight texture coordinate pairs, so the shape a vertex
// belongs to comes in as eight float2s, paired here into the float4s the
// rest of the shader works with.
//
// It is shader.hlsl of package d3d11 lowered to Shader Model 3.0: the
// instance constants come in per vertex, and the pixel shader instructions
// 3.0 lacks are done with what it has.

// Globals holds the viewport, in pixels.
float2 gViewport : register(c0);

struct VSOut {
	float4 pos    : POSITION;
	float2 pt     : TEXCOORD0;  // the position in pixels
	float4 rect   : TEXCOORD1;
	float4 radii  : TEXCOORD2;
	float4 color  : TEXCOORD3;
	float4 params : TEXCOORD4;  // kind, dashed or grayscale, sigma, opacity
};

// vs places one vertex. The eight float2s are rect, radii, color and
// params, each as two halves, in the order the stream lays them out.
VSOut vs(float3 pos : POSITION,
         float2 r01 : TEXCOORD0, float2 r23 : TEXCOORD1,
         float2 d01 : TEXCOORD2, float2 d23 : TEXCOORD3,
         float2 c01 : TEXCOORD4, float2 c23 : TEXCOORD5,
         float2 p01 : TEXCOORD6, float2 p23 : TEXCOORD7) {
	VSOut o;
	o.pos = float4(pos.x / gViewport.x * 2 - 1, 1 - pos.y / gViewport.y * 2, 0, 1);
	o.pt = pos.xy;
	o.rect = float4(r01, r23);
	o.radii = float4(d01, d23);
	o.color = float4(c01, c23);
	o.params = float4(p01, p23);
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

// ps paints the shape: its area in its color, its coverage as alpha, the
// color premultiplied as the blend state expects.
float4 ps(VSOut i) : COLOR {
	float a = rectCoverage(i.pt, i.rect, i.radii);
	if (a <= 0)
		discard;
	float4 c = i.color;
	c.rgb *= c.a;
	return c * a;
}
