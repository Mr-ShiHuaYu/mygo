//go:build windows && 386

package windows

import "time"

// dwmFlushCalls waits for the display's next refresh. Windows XP has no
// usable DwmFlush, so a short sleep stands in; the GDI-presented frame is
// already visible by the time it returns.
func dwmFlushCalls() { time.Sleep(16 * time.Millisecond) }

// xpDWM reports that DWM composition and its visual effects are unavailable
// on Windows XP. Visual paths (vibrancy, cloaking, rounded corners, dark
// mode) check this and skip their DWM calls.
const xpDWM = false
