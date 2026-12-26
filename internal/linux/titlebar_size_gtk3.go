//go:build linux && !android && (amd64 || arm64) && mygo_gtk3

package linux

// buttonsOf is defined alongside the GTK 4 test hooks (testhooks.go),
// which the mygo_gtk3 tag replaces. The GTK 3 backend draws and measures
// its own title bar (internal/linuxgtk3/titlebar.go), so the GTK 4
// measurement in titlebar_size.go finds no title buttons here.
func buttonsOf(widget ptr) (names []string, buttons []ptr) { return nil, nil }
