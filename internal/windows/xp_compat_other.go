//go:build windows && (amd64 || arm64)

package windows

const xpDWM = true

func dwmSetAttr(args ...uintptr) (uintptr, uintptr, error) {
	return procDwmSetWindowAttribute.Call(args...)
}

func dwmGetAttr(args ...uintptr) (uintptr, uintptr, error) {
	return procDwmGetWindowAttribute.Call(args...)
}

func dwmExtendFrame(args ...uintptr) (uintptr, uintptr, error) {
	return procDwmExtendFrameIntoClientArea.Call(args...)
}

func dwmFlushCalls() { procDwmFlush.Call() }
