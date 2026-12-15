//go:build windows && (amd64 || arm64 || 386)

package windows

import (
	"fmt"

	"github.com/egoist/mygo/internal/platform"
)

const (
	wmClipboardUpdate = 0x031D
	wmDrawClipboard   = 0x0308
	wmChangeCBChain   = 0x030D
)

var (
	procAddClipboardFormatListener    = user32.NewProc("AddClipboardFormatListener")
	procRemoveClipboardFormatListener = user32.NewProc("RemoveClipboardFormatListener")
	procGetClipboardSequenceNumber    = user32.NewProc("GetClipboardSequenceNumber")
	// Windows XP has no clipboard format listener; the clipboard viewer
	// chain, which every Windows since 3.1 has, tells a window when the
	// clipboard changes through WM_DRAWCLIPBOARD.
	procSetClipboardViewer   = user32.NewProc("SetClipboardViewer")
	procChangeClipboardChain = user32.NewProc("ChangeClipboardChain")
)

func clipboardSequence() uintptr {
	if !has(procGetClipboardSequenceNumber) {
		return 0
	}
	r, _, _ := procGetClipboardSequenceNumber.Call()
	return r
}

func (c clipboard) WatchChanges(changed func()) (func(), error) {
	sequence := clipboardSequence()
	c.b.clipboardChanged = func() {
		current := clipboardSequence()
		if current != sequence {
			sequence = current
			changed()
		}
	}
	if has(procAddClipboardFormatListener) {
		if ok, _, err := procAddClipboardFormatListener.Call(c.b.appHwnd); ok == 0 {
			c.b.clipboardChanged = nil
			return nil, fmt.Errorf("mygo: watch clipboard: %w", err)
		}
		return func() {
			c.b.clipboardChanged = nil
			procRemoveClipboardFormatListener.Call(c.b.appHwnd)
		}, nil
	}
	// Windows XP and earlier: join the clipboard viewer chain.
	if !has(procSetClipboardViewer) {
		c.b.clipboardChanged = nil
		return nil, platform.Unsupported("mygo: watching the clipboard is unavailable on Windows XP")
	}
	next, _, _ := procSetClipboardViewer.Call(c.b.appHwnd)
	c.b.clipboardNext = next
	return func() {
		c.b.clipboardChanged = nil
		next := c.b.clipboardNext
		c.b.clipboardNext = 0
		procChangeClipboardChain.Call(c.b.appHwnd, next)
	}, nil
}
