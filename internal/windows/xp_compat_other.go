//go:build windows && (amd64 || arm64)

package windows

import "time"

// dwmFlushCalls is the real DwmFlush on supported Windows versions.
func dwmFlushCalls() { procDwmFlush.Call() }

const xpDWM = true
