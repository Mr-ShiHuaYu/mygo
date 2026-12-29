//go:build windows && 386

package windows

// Windows XP has no DirectManipulation, the precision-touchpad gesture
// API. surface.go refers to the viewport and this message on every arch,
// so give 386 a nil viewport and no-op methods: scrolling on XP keeps
// using the ordinary mouse-wheel path.

const wmPointerHitTest = 0x0250 // DM_POINTERHITTEST

// timerDManip is the surface's timer for DirectManipulation updates; 386
// never arms it, but surface.go handles its WM_TIMER on every arch.
const timerDManip = 7

type dmViewport struct{}

func newDMViewport(s *surface) *dmViewport { return nil }

func (d *dmViewport) close()               {}
func (d *dmViewport) resize(w, h int32)    {}
func (d *dmViewport) hitTest(wp uintptr)   {}
func (d *dmViewport) updateNow()           {}
