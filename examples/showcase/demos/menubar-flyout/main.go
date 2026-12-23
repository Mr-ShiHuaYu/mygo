// Menubar-flyout is a menu bar app whose icon opens a flyout, the panel of
// the app: below the icon of the macOS menu bar, in a popover of the
// system's, and above an icon of the Windows taskbar. It closes as the
// user clicks elsewhere, presses Escape or clicks the icon again.
//
//	go run ./examples/menubar-flyout
package menubarflyout

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"runtime"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// All state is read and changed on the main thread, by tray callbacks and
// the view.
type app struct {
	tray    *mygo.Tray
	panel   *mygo.Window // the open panel, or nil
	focus   *ui.Signal[bool]
	sound   *ui.Signal[bool]
	minutes *ui.Signal[float64]
	// Embed in the showcase: the panel is owned by the showcase window and
	// opened by a button, and never changes the showcase's root background.
	win      *mygo.Window
	embedded bool
}

func newApp() *app {
	return &app{focus: ui.NewSignal(false), sound: ui.NewSignal(true), minutes: ui.NewSignal(25.0)}
}

var (
	box     = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12))
	title   = s.Of(s.FontSize(17), s.FontWeight(s.Bold))
	setting = s.Of(s.Direction(s.Horizontal), s.Gap(12), s.Align(s.Center))
	grow    = s.Grow(1)
	muted   = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	end     = s.Of(s.Direction(s.Horizontal), s.Justify(s.End))
)

// panelStyle is the flyout's box: over the popover's material on macOS, on
// a surface on Windows, which rounds and outlines the flyout, and in a
// rounded, outlined box elsewhere.
func panelStyle(vibrant bool) s.Attr {
	switch {
	case vibrant:
		return box
	case runtime.GOOS == "windows":
		return s.Of(box, s.Background(s.Palette.Surface))
	}
	return s.Of(box, s.Background(s.Palette.Surface), s.Radius(10), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
}

func (a *app) view() {
	c := ui.Current()
	if !a.embedded {
		c.Root().Style(s.Background(s.Transparent))
	}
	vibrant := c.Vibrancy()
	ui.Column().Style(s.Dynamic(func() s.Attr { return panelStyle(vibrant.Get()) })).Children(func() {
		ui.Text("Focus").Style(title)
		ui.Row().Style(setting).Children(func() {
			ui.Text("Focus mode").Style(grow)
			ui.Switch(a.focus, "").Label("Focus mode")
		})
		ui.Row().Style(setting).Children(func() {
			ui.Text("Sound").Style(grow)
			ui.Switch(a.sound, "").Label("Sound")
		})
		ui.Text(func() string { return fmt.Sprintf("Sessions of %d minutes", int(a.minutes.Get())) }).Style(muted)
		ui.Slider(a.minutes, 5, 60).Label("Session length")
		ui.Spacer()
		ui.Row().Style(end).Children(func() {
			if a.embedded {
				ui.Button("关闭面板").OnClick(func() {
					if a.panel != nil {
						a.panel.Close()
					}
				})
			} else {
				ui.Button("Quit").OnClick(mygo.App.Quit)
			}
		})
	})
}

// showcaseView is the page inside the showcase: the panel belongs to a
// tray icon in the standalone app, so here a button opens it next to the
// button, and the showcase window's root is left alone.
func (a *app) showcaseView() func() {
	return func() {
		var opener ui.Element
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(16), s.Padding(24))).Children(func() {
			ui.Text("菜单栏面板").Style(s.Of(s.FontSize(20), s.FontWeight(s.Bold)))
			ui.Text("独立运行时由托盘图标打开；在示例中点击按钮弹出面板。").Style(muted)
			opener = ui.Button("打开菜单栏面板").OnClick(func() { a.toggleFrom(opener.Bounds()) })
		})
	}
}

// toggle opens the panel next to the icon, or closes it.
func (a *app) toggle() {
	if a.panel != nil {
		a.panel.Close()
		return
	}
	a.open(mygo.FlyoutOptions{
		Tray:      a.tray,
		Placement: mygo.PlacementBottom,
		Gap:       4,
		Width:     280,
		Height:    230,
		Focusable: true,
		Shadow:    true,
		Popover:   true,
	})
}

// toggleFrom opens the panel against anchor in the showcase window, or
// closes it, without a tray icon.
func (a *app) toggleFrom(anchor ui.Rect) {
	if a.panel != nil {
		a.panel.Close()
		return
	}
	a.open(mygo.FlyoutOptions{
		Parent:    a.win,
		Anchor:    mygo.Rectangle{X: int(anchor.X), Y: int(anchor.Y), Width: int(anchor.W), Height: int(anchor.H)},
		Placement: mygo.PlacementBottom,
		Gap:       4,
		Width:     280,
		Height:    230,
		Focusable: true,
		Shadow:    true,
		Popover:   true,
	})
}

func (a *app) open(opts mygo.FlyoutOptions) {
	opts.Content = ui.View(a.view)
	a.panel = mygo.NewFlyout(opts)
	a.panel.OnClosed(func() { a.panel = nil })
}

func (a *app) ready() {
	var err error
	a.tray, err = mygo.NewTray(mygo.TrayOptions{
		Icon:           trayIcon(),
		IconIsTemplate: true,
		ToolTip:        "Focus",
	})
	if err != nil {
		log.Fatal("tray: ", err)
	}
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{Label: "Open Focus", Click: func(*mygo.MenuItem, *mygo.Window) { a.toggle() }},
		mygo.Separator(),
		{Role: mygo.RoleQuit},
	})
	if runtime.GOOS == "linux" {
		// AppIndicator only shows menus, and tells nothing of clicks.
		a.tray.SetMenu(menu)
	} else {
		a.tray.OnClick(a.toggle)
		a.tray.OnRightClick(func() {
			if a.panel != nil {
				a.panel.Close()
			}
			// The menu for this popup only, so that clicks keep toggling
			// the panel.
			a.tray.SetMenu(menu)
			defer a.tray.SetMenu(nil)
			a.tray.PopUpMenu()
		})
	}
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { a.tray.Destroy() })
}

// trayIcon draws a target, black on transparent for macOS to tint, blue
// elsewhere, which shows on light and dark taskbars.
func trayIcon() []byte {
	img := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	ink := color.NRGBA{R: 79, G: 124, B: 255, A: 255}
	if runtime.GOOS == "darwin" {
		ink = color.NRGBA{A: 255}
	}
	for y := range 32 {
		for x := range 32 {
			dx, dy := float64(x)-15.5, float64(y)-15.5
			d := dx*dx + dy*dy
			if d < 15*15 && d > 11*11 || d < 7*7 && d > 4*4 || d < 1.5*1.5 {
				img.Set(x, y, ink)
			}
		}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}

