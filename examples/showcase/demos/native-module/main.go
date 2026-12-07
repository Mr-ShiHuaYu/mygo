// Native-module is an app of native UI that calls native modules, Go
// interfaces implemented in Swift: package language in modules/language,
// with Apple's NaturalLanguage framework, tells the language and the
// sentences of the text typed; package places in modules/places shows a
// map of MapKit, a view of the platform, in the window, and the system's
// share menu.
//
//	go run ./cmd/mygo dev examples/native-module
//
// mygo dev and mygo build generate the modules and build their Swift
// packages into the app (see docs/native-modules.md).
package nativemodule

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/examples/native-module/modules/language"
	"github.com/egoist/mygo/examples/native-module/modules/places"
	"github.com/egoist/mygo/native"
	"github.com/egoist/mygo/ui"
)

type app struct {
	win      *mygo.Window
	analyzer language.Analyzer
	err      error
	text     string

	// The map, a view of the platform, made once and shown by the view.
	m       places.Map
	sharing places.Sharing
	center  places.Place
	moved   io.Closer

	// A texture the motion module draws into on the GPU, which the view
	// shows as any image.
	hues     *native.Texture
	animated io.Closer
}

func (a *app) view(c *ui.Context) {
	t := c.Theme()
	ui.Row(c).Fill().Padding(24).Gap(24).Children(func() {
		ui.Column(c).Grow(1).AlignSelf(ui.Stretch).Gap(12).Children(func() { a.text_(c, t) })
		if a.m == nil {
			return
		}
		ui.Column(c).Grow(1).AlignSelf(ui.Stretch).Gap(12).Children(func() {
			// What the view paints after the map shows over it.
			ui.NativeView(c, a.m).Grow(1).Radius(12).Children(func() {
				ui.Textf(c, "%.3f, %.3f", a.center.Latitude, a.center.Longitude).
					Absolute().Right(8).Bottom(8).Padding(8).Background(t.Surface).Radius(6)
			})
			ui.Row(c).Gap(8).Children(func() {
				share := ui.Button(c.Key("share"), "Share").Disabled(a.sharing == nil)
				if share.Clicked() && a.sharing != nil {
					a.sharing.Share(a.win, share.Bounds(), a.text)
				}
				if ui.Button(c.Key("paris"), "Paris").Clicked() {
					a.visit(places.Place{Latitude: 48.8566, Longitude: 2.3522}, 0.2, "Bienvenue à Paris")
				}
				if ui.Button(c.Key("tokyo"), "Tokyo").Clicked() {
					a.visit(places.Place{Latitude: 35.6762, Longitude: 139.6503}, 0.3, "東京へようこそ")
				}
			})
		})
	})
}

// visit shows a place on the map, pinned with a greeting whose language the
// language module tells: the places module calls the analyzer itself.
func (a *app) visit(p places.Place, span float64, greeting string) {
	a.m.Show(p, span)
	if a.analyzer != nil {
		a.m.Pin(p, a.analyzer, greeting)
	}
}

func (a *app) text_(c *ui.Context, t *ui.Theme) {
	if a.hues != nil {
		ui.Box(c).Width(160).Height(160).Children(func() {
			ui.Image(c, a.hues).Fill().Radius(80)
			ui.Text(c, "GPU").Bold().TextColor(ui.RGB(255, 255, 255)).Absolute().Left(62).Top(68)
		})
	}
	ui.TextArea(c.Key("text"), &a.text).Placeholder("Type in any language…").Height(120).AutoFocus()
	if a.err != nil {
		ui.Text(c, a.err.Error()).TextColor(t.TextMuted)
		return
	}
	lang, err := a.analyzer.DetectLanguage(a.text)
	switch {
	case errors.Is(err, language.ErrUndetermined):
		ui.Text(c, "Language: undetermined").TextColor(t.TextMuted)
	case err != nil:
		ui.Text(c, err.Error())
	default:
		ui.Textf(c, "Language: %s", lang).Bold()
	}
	n := 0
	for tok, err := range a.analyzer.Tokens(context.Background(), a.text, language.Sentence) {
		if err != nil {
			break
		}
		n++
		ui.Text(c.Key(fmt.Sprint("s", n)), fmt.Sprintf("%d. %s", n, tok.Text))
	}
}
