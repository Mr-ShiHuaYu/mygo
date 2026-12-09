//go:build windows && 386

package windows

// Windows XP has no DirectManipulation, the precision-touchpad gesture
// API. surface.go refers to the viewport and this message on every arch,
// so give 386 a nil viewport and no-op methods: scrolling on XP keeps
// using the ordinary mouse-wheel path.

const wmPointerHitTest = 0x0250 // DM_POINTERHITTEST

type dmViewport struct{}

func newDMViewport(s *surface) *dmViewport { return nil }

func (d *dmViewport) close()               {}
func (d *dmViewport) resize(w, h int32)    {}
func (d *dmViewport) hitTest(wp uintptr)   {}
