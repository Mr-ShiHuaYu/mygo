package nativemodule

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/examples/showcase/demos/native-module/modules/language"
	"github.com/egoist/mygo/examples/showcase/demos/native-module/modules/motion"
	"github.com/egoist/mygo/examples/showcase/demos/native-module/modules/places"
	"github.com/egoist/mygo/native"
	"github.com/egoist/mygo/ui"
)

// Show returns the example's view, with the modules its main loads: a
// language analyzer, an animation for the map's hues, and the map itself,
// each kept only where the platform has one.
func Show(win *mygo.Window) func() {
	a := &app{
		text:   ui.NewSignal("Bonjour tout le monde. Comment allez-vous ?"),
		center: ui.NewSignal(places.Place{}),
	}
	a.analyzer, a.err = language.NewAnalyzer()
	if anim, err := motion.NewAnimation(); err == nil {
		a.hues = native.NewTexture()
		a.animated = anim.Attach(a.hues, 320)
	}
	if m, err := places.NewMap(); err == nil {
		a.m = m
		a.sharing, _ = places.NewSharing()
		m.Show(places.Place{Latitude: 48.8566, Longitude: 2.3522}, 0.2)
	}
	return a.view
}
