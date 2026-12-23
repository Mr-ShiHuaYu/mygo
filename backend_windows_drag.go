//go:build windows && (amd64 || arm64)

package mygo

import win "github.com/egoist/mygo/internal/windows"

var fileDragStarter = win.FileDragStarter
