//go:build windows && 386

package windows

// Windows XP (386) builds without WebView2, so a page has no file chooser
// to intercept: the link hook does nothing and the interception toggle
// completes at once, leaving the platform's default file picker path.

// setFileChooserInterceptHook is (*window).setFileChooserIntercept once
// FileChooserPage is linked, which 386 never does (no WebView2).
var setFileChooserInterceptHook func(*window, bool, func())

// LinkFileChoosers links the code of pages' file choosers, when the app
// first listens to them (Page.OnFileChooser).
func LinkFileChoosers() {}

// SetFileChooserIntercept toggles CDP file chooser interception for w's
// page (platform.FileChooserPage). 386 has no WebView2, so it is a no-op.
func (w *window) SetFileChooserIntercept(enabled bool, done func()) {
	if done != nil {
		done()
	}
}
