package nativemodule

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/examples/native-module/modules/language"
	"github.com/egoist/mygo/examples/native-module/modules/motion"
	"github.com/egoist/mygo/native"
	"github.com/egoist/mygo/ui"
)

// Show draws the example in c, on a state it starts the first time and keeps
// after that.
//
// The example's own main sets the analyzer up before the window opens, and
// records the error where the module has no implementation: on Windows,
// which has no Apple frameworks, every module here is unsupported and the
// view says so. Without that setup the view called DetectLanguage on a nil
// analyzer and the program went down when the example was chosen.
func Show(_ *mygo.Window, c *ui.Context) {
	if shown == nil {
		shown = &app{text: "Bonjour tout le monde. Comment allez-vous ?"}
		// errors.ErrUnsupported where a module has no implementation.
		shown.analyzer, shown.err = language.NewAnalyzer()
		if anim, err := motion.NewAnimation(); err == nil {
			shown.hues = native.NewTexture()
			shown.animated = anim.Attach(shown.hues, 320)
		}
	}
	shown.view(c)
}

// shown is the example's state, nil until it is first drawn.
var shown *app
