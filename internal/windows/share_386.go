//go:build windows && 386

package windows

// Windows XP (386) builds do not have the share sheet (DataTransferManager
// is Windows 10+): the window keeps the field for share.go's bookkeeping,
// and Window.Share itself stays unimplemented, so the core reports
// platform.ErrUnsupported (see platform.Sharer).

type sharing struct{}
