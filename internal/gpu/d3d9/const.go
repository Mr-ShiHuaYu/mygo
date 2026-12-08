//go:build windows && 386

package d3d9

// Vtable indices, from the DirectX 9 headers.
const (
	// IUnknown
	d3dQueryInterface = 0
	d3dAddRef         = 1
	d3dRelease        = 2

	// IDirect3D9
	d3dRegisterSoftwareDevice      = 3
	d3dGetAdapterCount             = 4
	d3dGetAdapterIdentifier        = 5
	d3dGetAdapterModeCount         = 6
	d3dEnumAdapterModes            = 7
	d3dGetAdapterDisplayMode       = 8
	d3dCheckDeviceType             = 9
	d3dCheckDeviceFormat           = 10
	d3dCheckDeviceMultiSampleType  = 11
	d3dCheckDepthStencilMatch      = 12
	d3dCheckDeviceFormatConversion = 13
	d3dGetDeviceCaps               = 14
	d3dGetAdapterMonitor           = 15
	d3dCreateDevice                = 16
)

// IDirect3DDevice9, after IUnknown's three, in the order d3d9.h declares
// them. The ones this renderer calls are anchored by three that were
// checked against a live device: SetRenderState at 57, DrawPrimitive at 81
// and SetPixelShader at 107.
const (
	devTestCooperativeLevel            = 3
	devGetAvailableTextureMem          = 4
	devEvictManagedResources           = 5
	devGetDirect3D                     = 6
	devGetDeviceCaps                   = 7
	devGetDisplayMode                  = 8
	devGetCreationParameters           = 9
	devSetCursorProperties             = 10
	devSetCursorPosition               = 11
	devShowCursor                      = 12
	devPixSetCursorPosition            = 13
	devCreateAdditionalSwapChain       = 14
	devGetSwapChain                    = 15
	devGetNumberOfSwapChains           = 16
	devReset                           = 17
	devPresent                         = 17
	devGetBackBuffer                   = 18
	devGetRasterStatus                 = 19
	devSetDialogBoxMode                = 20
	devSetGammaRamp                    = 21
	devGetGammaRamp                    = 22
	devCreateTexture                   = 23
	devCreateVolumeTexture             = 24
	devCreateCubeTexture               = 25
	devCreateVertexBuffer              = 26
	devCreateIndexBuffer               = 27
	devCreateRenderTarget              = 28
	devCreateDepthStencilSurface       = 29
	devUpdateSurface                   = 30
	devUpdateTexture                   = 31
	devGetRenderTargetData             = 32
	devGetFrontBufferData              = 33
	devStretchRect                     = 34
	devColorFill                       = 35
	devCreateOffscreenPlainSurface     = 36
	devSetRenderTarget                  = 37
	devGetRenderTarget                 = 38
	devSetDepthStencilSurface          = 39
	devGetDepthStencilSurface          = 40
	devBeginScene                      = 41
	devEndScene                        = 42
	devClear                           = 43
	devSetTransform                    = 44

	// The transforms SetTransform takes.
	d3dTSView       = 2
	d3dTSProjection = 3
	d3dTSWorld      = 256
	devGetTransform                    = 45
	devMultiplyTransform               = 46
	devSetViewport                     = 47
	devGetViewport                     = 48
	devSetMaterial                     = 49
	devGetMaterial                     = 50
	devSetLight                        = 51
	devGetLight                        = 52
	devLightEnable                     = 53
	devGetLightEnable                  = 54
	devSetClipPlane                    = 55
	devGetClipPlane                    = 56
	devSetRenderState                  = 57
	devGetRenderState                  = 58
	devCreateStateBlock                = 59
	devBeginStateBlock                 = 60
	devEndStateBlock                   = 61
	devSetClipStatus                   = 62
	devGetClipStatus                   = 63
	devGetTexture                      = 64
	// SetTexture is 65, one past GetTexture: calling 64 with a texture for
	// its output pointer is a GetTexture, which writes into the object it
	// is handed and spoils it.
	devSetTexture                      = 65
	devGetTextureStageState            = 66
	devSetTextureStageState            = 67
	devGetSamplerState                 = 68
	devSetSamplerState                 = 69
	devValidateDevice                  = 70
	devSetPaletteEntries               = 71
	devGetPaletteEntries               = 72
	devSetCurrentTexturePalette        = 73
	devGetCurrentTexturePalette        = 74
	devSetScissorRect                  = 75
	devGetScissorRect                  = 76
	devSetSoftwareVertexProcessing     = 77
	devGetSoftwareVertexProcessing     = 78
	devSetNPatchMode                   = 79
	devGetNPatchMode                   = 80
	devDrawPrimitive                   = 81
	devDrawIndexedPrimitive            = 82
	devDrawPrimitiveUP                 = 83
	devDrawIndexedPrimitiveUP          = 84
	devProcessVertices                 = 85
	devCreateVertexDeclaration         = 86
	devSetVertexDeclaration            = 87
	devGetVertexDeclaration            = 88
	devSetFVF                          = 89
	devGetFVF                          = 90
	devCreateVertexShader              = 91
	devSetVertexShader                 = 92
	devGetVertexShader                 = 93
	devSetVertexShaderConstantF        = 94
	devGetVertexShaderConstantF        = 95
	devSetVertexShaderConstantI        = 96
	devGetVertexShaderConstantI        = 97
	devSetVertexShaderConstantB        = 98
	devGetVertexShaderConstantB        = 99
	devSetStreamSource                 = 100
	devGetStreamSource                 = 101
	devSetStreamSourceFreq             = 102
	devGetStreamSourceFreq             = 103
	devSetIndices                      = 104
	devGetIndices                      = 105
	devCreatePixelShader               = 106
	devSetPixelShader                  = 107
	devGetPixelShader                  = 108
	devSetPixelShaderConstantF         = 109
)

// Direct3D 9's values, from the headers.
const (
	d3dSDKVersion = 32

	d3dDevTypeHAL = 1
	d3dDevTypeREF = 2

	// Behavior flags of CreateDevice.
	d3dCreateFpuPreserve              = 0x00000002
	d3dCreateMultithreaded            = 0x00000004
	d3dCreatePureDevice               = 0x00000010
	d3dCreateSoftwareVertexProcessing = 0x00000020
	d3dCreateHardwareVertexProcessing = 0x00000040

	// Formats. A8R8G8B8 is 32 bits with alpha, which the scenes draw with.
	d3dFmtA8R8G8B8 = 21
	d3dFmtX8R8G8B8 = 22
	d3dFmtA8       = 50
	d3dFmtL8       = 50

	d3dSwapEffectDiscard = 1
	d3dSwapEffectCopy    = 2

	d3dClearTarget          = 1
	d3dClearZBuffer         = 2
	d3dClearStencil          = 4

	d3dPoolDefault   = 0
	d3dPoolManaged   = 1
	d3dPoolSystemMem = 2

	d3dUsageRenderTarget       = 0x00000001
	d3dUsageWriteOnly          = 0x00000008
	d3dUsageDepthStencil       = 0x00000002
	d3dUsageDynamic            = 0x00000200
	d3dUsageSoftwareProcessing = 0x00000020

	d3dLockDiscard  = 0x00002000
	d3dLockNoOverwrite = 0x00001000
	d3dLockReadOnly = 0x00000010

	d3dFVFXYZ  = 0x00000002
	d3dFVFXYZRHW = 0x00000004
	d3dFVFTexturedXYZ = 0x00000102

	d3dPTTriangleList  = 4
	d3dPTTriangleStrip = 5

	d3dMaxStreams = 16

	// d3dErrDeviceLost is what Present returns as the device goes.
	d3dErrDeviceLost = 0x88760868
)

// Render states.
const (
	d3dRSZEnable                  = 7
	d3dRSFillMode                 = 8
	d3dRSShadeMode                = 9
	d3dRSZWriteEnable             = 14
	d3dRSAlphaTestEnable          = 15
	d3dRSSrcBlend                 = 19
	d3dRSDestBlend                = 20
	d3dRSCullMode                 = 22
	d3dRSAlphaBlendEnable         = 27
	d3dRSFogEnable                = 28
	d3dRSSpecularEnable           = 29
	d3dRSStencilEnable            = 52
	d3dRSLighting                 = 137
	d3dRSColorVertex              = 139
	d3dRSScissorTestEnable        = 147
	d3dRSMultisampleAntialias     = 161
	d3dRSBlendOp                  = 171
	d3dRSColorWriteEnable         = 190
	d3dRSSeparateAlphaBlendEnable = 206
	d3dRSSrcBlendAlpha            = 207
	d3dRSDestBlendAlpha           = 208
	d3dRSBlendOpAlpha             = 209
	d3dRSSRGBWriteEnable          = 194
	d3dRSVertexBlend              = 151
	d3dRSIndexedVertexBlendEnable = 125
	d3dRSPointSpriteEnable        = 156
	d3dRSPointSize                = 154
)

// Blend factors, blend operations, and culling.
const (
	d3dBlendZero         = 1
	d3dBlendOne          = 2
	d3dBlendSrcColor     = 3
	d3dBlendInvSrcColor  = 4
	d3dBlendSrcAlpha     = 5
	d3dBlendInvSrcAlpha  = 6
	d3dBlendDestAlpha    = 7
	d3dBlendInvDestAlpha = 8
	d3dBlendDestColor    = 9
	d3dBlendInvDestColor = 10
	d3dBlendSrcAlphaSat  = 11

	d3dBlendOpAdd             = 1
	d3dBlendOpSubtract        = 2
	d3dBlendOpRevSubtract     = 3
	d3dBlendOpMin             = 4
	d3dBlendOpMax             = 5

	d3dCullNone  = 1
	d3dCullCW    = 2
	d3dCullCCW   = 3

	d3dFillPoint = 1
	d3dFillWireframe = 2
	d3dFillSolid = 3
)

// Texture stage states, and the arguments of a stage.
const (
	d3dTSSColorOp    = 1
	d3dTSSColorArg1  = 2
	d3dTSSColorArg2  = 3
	d3dTSSAlphaOp    = 4
	d3dTSSAlphaArg1  = 5
	d3dTSSAlphaArg2  = 6
	d3dTSSColorArg0  = 7
	d3dTSSAlphaArg0  = 8
	d3dTSSResultArg  = 9
	d3dTSSTexture    = 16
	d3dTSSColorOp2   = 17

	d3dTOPDisable   = 1
	d3dTOPSelectArg1 = 2
	d3dTOPSelectArg2 = 3
	d3dTOPModulate  = 4
	d3dTOPMultiplyAdd = 5
	d3dTOPDotProduct3 = 14

	d3dTATexture  = 2
	d3dTADiffuse  = 0
	d3dTACurrent  = 0
	d3dTASpecular = 3
	d3dTATemp     = 4
)

// Sampler states, and their values.
const (
	d3dSampAddressU    = 1
	d3dSampAddressV    = 2
	d3dSampAddressW    = 3
	d3dSampBorderColor = 4
	d3dSampMagFilter   = 5
	d3dSampMinFilter   = 6
	d3dSampMipFilter   = 7
	d3dSampMipMapLodBias = 8
	d3dSampMaxMipLevel = 9
	d3dSampMaxAnisotropy = 10
	d3dSampSRGBTexture = 11
	d3dSampElementIndex = 12
	d3dSampDMapDepth   = 13

	// D3DTEXF: the filter of a sampler.
	d3dTexFilterNone          = 0
	d3dTexFilterPoint         = 1
	d3dTexFilterLinear        = 2
	d3dTexFilterAnisotropic   = 3
	d3dTexFilterPyramidalQuad = 6
	d3dTexFilterGaussianQuad  = 7

	// D3DTADDRESS: how a sampler reads outside its texture.
	d3dTexAddressWrap   = 1
	d3dTexAddressMirror = 2
	d3dTexAddressClamp  = 3
	d3dTexAddressBorder = 4
	d3dTexAddressMirrorOnce = 5

	d3dColorArgBorder = 0x00000000
	d3dColorArgWhite  = 0x00001000

	// d3dSampBorderColor is a dword, which the states take directly.
	d3dBorderTransparentBlack = 0x00000000
	d3dBorderOpaqueBlack      = 0xFF000000
	d3dBorderOpaqueWhite      = 0xFFFFFFFF
)

// Types this package lays out, matching the DirectX 9 headers in a 386
// build.
type presentParams struct {
	BackBufferWidth, BackBufferHeight   uint32
	BackBufferFormat, BackBufferCount   uint32
	MultiSampleType, MultiSampleQuality uint32
	SwapEffect                          uint32
	DeviceWindow                        uintptr
	Windowed                            int32
	EnableAutoDepthStencil              int32
	AutoDepthStencilFormat              uint32
	Flags                               uint32
	FullScreenRefreshRateInHz           uint32
	PresentationInterval                uint32
}

type clientRect struct{ Left, Top, Right, Bottom int32 }

type viewport struct {
	X, Y          uint32
	Width, Height uint32
	MinZ, MaxZ    float32
}

type scissorRect struct{ Left, Top, Right, Bottom int32 }

// caps is D3DCAPS9's head, through the shader fields: the order is the
// header's.
type caps struct {
	DeviceType, AdapterOrdinal   uint32
	Caps, Caps2, Caps3           uint32
	PresentationIntervals        uint32
	CursorCaps                   uint32
	DevCaps                      uint32
	PrimitiveMiscCaps            uint32
	RasterCaps                   uint32
	ZCmpCaps, SrcBlendCaps       uint32
	DestBlendCaps                uint32
	AlphaCmpCaps                 uint32
	ShadeCaps                    uint32
	TextureCaps                  uint32
	TextureFilterCaps            uint32
	CubeTextureFilterCaps        uint32
	VolumeTextureFilterCaps      uint32
	TextureAddressCaps           uint32
	VolumeTextureAddressCaps     uint32
	LineCaps                     uint32
	MaxTextureWidth              uint32
	MaxTextureHeight             uint32
	MaxVolumeExtent              uint32
	MaxTextureRepeat             uint32
	MaxTextureAspectRatio        uint32
	MaxAnisotropy                uint32
	MaxVertexW                   float32
	GuardBandLeft                float32
	GuardBandTop                 float32
	GuardBandRight               float32
	GuardBandBottom              float32
	ExtentsAdjust                float32
	StencilCaps                  uint32
	FVFCaps                      uint32
	TextureOpCaps                uint32
	MaxTextureBlendStages        uint32
	MaxSimultaneousTextures      uint32
	VertexProcessingCaps         uint32
	MaxActiveLights              uint32
	MaxUserClipPlanes            uint32
	MaxVertexBlendMatrices       uint32
	MaxVertexBlendMatrixIndex    uint32
	MaxPointSize                 float32
	MaxPrimitiveCount            uint32
	MaxVertexIndex               uint32
	MaxStreams                   uint32
	MaxStreamStride              uint32
	VertexShaderVersion          uint32
	MaxVertexShaderConst         uint32
	PixelShaderVersion           uint32
	PixelShader1xMaxValue        float32
}

// Shader model versions a renderer checks.
const (
	vs20 = 0xFFFE0200
	vs30 = 0xFFFE0300
	ps20 = 0xFFFF0200
	ps30 = 0xFFFF0300
)

// IDirect3DVertexBuffer9 and IDirect3DTexture9, after IUnknown's three.
//
// A vertex buffer is a resource, whose eight methods come first, then its
// own Lock and Unlock.
//
// A texture is a resource too, then a base texture, then a texture. The
// indices are checked against a live device: index 3 answers the device the
// texture was made by, index 10 answers D3DRTYPE_TEXTURE, and index 15
// answers a filter type without writing an argument, which is what
// GetAutoGenFilterType does.
const (
	vbLock   = 11
	vbUnlock = 12

	texGetDevice            = 3  // the eight of IDirect3DResource9
	texSetPrivateData       = 4
	texGetPrivateData       = 5
	texFreePrivateData      = 6
	texSetPriority          = 7
	texGetPriority          = 8
	texPreLoad              = 9
	texGetType              = 10
	texSetLOD               = 11 // the six of IDirect3DBaseTexture9
	texGetLOD               = 12
	texGetLevelCount        = 13
	texSetAutoGenFilterType = 14
	texGetAutoGenFilterType = 15
	texGenerateMipSubLevels = 16
	// IDirect3DTexture9's own. The header lists four, but this driver
	// answers at five: GetLevelDesc(17), LockRect(18), AddDirtyRect(19),
	// two more the interface of the era has, and UnlockRect at 21, which
	// the header puts at 19. Found by calling each with a level and seeing
	// which one does not fault: 19 and 20 take arguments a null one lacks.
	texGetLevelDesc = 17
	texLockRect     = 19
	texUnlockRect   = 20
	texAddDirtyRect = 18

	// Checked by dumping what each method writes into a clean buffer: 17
	// answers a D3DSURFACE_DESC (format 21, 64x64), 18 answers a pointer,
	// and 19 answers {256, pointer}, which is the pitch and the memory a
	// 64x64 A8R8G8B8 level locks into.
)
