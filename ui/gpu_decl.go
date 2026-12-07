package ui

// gpuAvailable reports whether this build may draw a window's frames on a
// GPU. A backend reads it to know whether a window without a redirection
// bitmap can show anything: frames drawn in memory go through GDI, which a
// window without one has nothing to show of.
func gpuAvailable() bool { return gpuPossible() }

// GPURendererAvailable reports whether this build may draw on a GPU at all,
// for a backend that has to keep a window's redirection bitmap where it may
// not: Windows XP, whose Direct3D 11 is none.
func GPURendererAvailable() bool { return gpuAvailable() }
