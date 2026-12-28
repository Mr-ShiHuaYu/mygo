//go:build linux && !android && (amd64 || arm64)

package linuxgtk3

import (
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// takesKeyboard tells that the window manager may give the window the
// keyboard: WM_HINTS' input hint.
func (w *window) takesKeyboard() bool {
	return w.opts.Focusable && !(w.trayFlyout() && !w.opts.Flyout.Focusable)
}

var x11Proto struct {
	once                     sync.Once
	ok                       bool
	fn                       ptr
	wmProtocols, wmTakeFocus uint64
}

// installX11ProtocolFilter hooks GDK's X event stream once: for windows
// that never take keyboard focus (DisableFocus, non-focusable tray
// flyouts), WM_TAKE_FOCUS is dropped from WM_PROTOCOLS whenever GDK (or
// anything else) writes it anew, and WM_TAKE_FOCUS client messages are
// dropped before GDK answers them with XSetInputFocus. Under ICCCM
// §4.1.7, WM_HINTS.input=False with WM_TAKE_FOCUS present advertises the
// Globally Active model rather than No Input, so window managers such as
// Openbox send WM_TAKE_FOCUS on click.
func (b *Backend) installX11ProtocolFilter() {
	if !b.onX11 {
		return
	}
	x11Proto.once.Do(func() {
		if !loadX11() || !loadX11Hooks() || x11Hooks.changeProp == nil {
			return
		}
		dpy := xDisplay()
		if dpy == 0 {
			return
		}
		x11Proto.wmProtocols = xAtom(dpy, "WM_PROTOCOLS")
		x11Proto.wmTakeFocus = xAtom(dpy, "WM_TAKE_FOCUS")
		if x11Proto.wmProtocols == 0 || x11Proto.wmTakeFocus == 0 {
			return
		}
		x11Proto.fn = purego.NewCallback(x11ProtocolFilter)
		x11.addFilter(0, x11Proto.fn, 0)
		x11Proto.ok = true
	})
}

// windowOfXID returns the window whose GdkWindow is the X window id.
func (b *Backend) windowOfXID(id uint64) *window {
	if id == 0 || b.x11ID == nil {
		return nil
	}
	for _, w := range b.windows {
		if w == nil || w.closed || w.win == 0 {
			continue
		}
		if gdkWin := gtkWidgetGetWindow(w.win); gdkWin != 0 && uint64(b.x11ID(gdkWin)) == id {
			return w
		}
	}
	return nil
}

// x11ProtocolFilter sees each X event GDK reads, before GDK: it strips
// WM_TAKE_FOCUS from WM_PROTOCOLS on non-focusable windows, and keeps
// GDK from answering WM_TAKE_FOCUS for them.
func x11ProtocolFilter(xevent, event, data ptr) int32 {
	const (
		propertyNotify = 28
		clientMessage  = 33
		filterContinue = 0
		filterRemove   = 2
		xeWindow       = 32 // XAnyEvent's window; XClientMessageEvent's window
		xPropertyAtom  = 40
		xClientType    = 40
		xClientFormat  = 48
		xClientData0   = 56
	)
	if !x11Proto.ok {
		return filterContinue
	}
	b := theBackend
	if b == nil || !b.onX11 {
		return filterContinue
	}
	ev := *(*unsafe.Pointer)(unsafe.Pointer(&xevent))
	switch *(*int32)(ev) {
	case propertyNotify:
		if *(*uint64)(unsafe.Add(ev, xPropertyAtom)) != x11Proto.wmProtocols {
			return filterContinue
		}
		if w := b.windowOfXID(*(*uint64)(unsafe.Add(ev, xeWindow))); w != nil && !w.takesKeyboard() {
			w.keepX11Protocols()
		}
	case clientMessage:
		if *(*uint64)(unsafe.Add(ev, xClientType)) == x11Proto.wmProtocols &&
			*(*int32)(unsafe.Add(ev, xClientFormat)) == 32 &&
			*(*uint64)(unsafe.Add(ev, xClientData0)) == x11Proto.wmTakeFocus {
			if w := b.windowOfXID(*(*uint64)(unsafe.Add(ev, xeWindow))); w != nil && !w.takesKeyboard() {
				return filterRemove
			}
		}
	}
	return filterContinue
}

// keepX11Protocols removes WM_TAKE_FOCUS from WM_PROTOCOLS of a window
// that never takes the keyboard, keeping the remaining protocols in
// order. It does nothing when WM_TAKE_FOCUS is not advertised.
func (w *window) keepX11Protocols() {
	if w == nil || w.closed || w.takesKeyboard() {
		return
	}
	_, id := windowXID(w)
	if id == 0 {
		return
	}
	dpy := xDisplay()
	if dpy == 0 || x11Proto.wmProtocols == 0 || x11Proto.wmTakeFocus == 0 {
		return
	}
	protocols := xCardinals(dpy, id, "WM_PROTOCOLS")
	if len(protocols) == 0 {
		return
	}
	kept := protocols[:0:0]
	changed := false
	for _, a := range protocols {
		if a == x11Proto.wmTakeFocus {
			changed = true
			continue
		}
		kept = append(kept, a)
	}
	if !changed {
		return
	}
	const (
		xaAtom          = 4
		propModeReplace = 0
	)
	if len(kept) > 0 {
		x11Hooks.changeProp(dpy, id, x11Proto.wmProtocols, xaAtom, 32, propModeReplace, &kept[0], int32(len(kept)))
	}
	x11Hooks.flushX(dpy)
}
