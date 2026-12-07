// Command vtest opens a window with text, to compare the architectures.
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title: "vtest", Width: 400, Height: 300,
			Content: ui.View(func() { ui.Text("中文测试 hello") }),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
