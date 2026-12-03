//go:build windows && 386

package windows

import "time"

const eFailHRESULT uintptr = 0x80004005

// Windows XP has no DWM composition APIs. These wrappers keep the visual
// paths (rounded corners, dark mode, backdrop, cloak) compiling and safe:
// they report failure so callers take their existing fallback branches.
const xpDWM = false


func dwmSetAttr(args ...uintptr) (uintptr, uintptr, error) {
	return eFailHRESULT, 0, nil
}

func dwmGetAttr(args ...uintptr) (uintptr, uintptr, error) {
	return eFailHRESULT, 0, nil
}

func dwmExtendFrame(args ...uintptr) (uintptr, uintptr, error) {
	return eFailHRESULT, 0, nil
}

// dwmFlushCalls waits for the display's next refresh. XP has no DwmFlush, so
// a short sleep stands in; GDI-presented frames are already visible by then.
func dwmFlushCalls() { time.Sleep(16 * time.Millisecond) }
