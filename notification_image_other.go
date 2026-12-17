//go:build !(darwin && !ios) && !(linux && !android && (amd64 || arm64 || loong64)) && !(windows && (amd64 || arm64 || 386))

package mygo

func linkNotificationImages() {}
