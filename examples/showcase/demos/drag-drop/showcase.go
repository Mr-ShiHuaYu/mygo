package dragdrop

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Show returns the example's view: one pane that cards drag out of and into.
// Its main opens two windows, which a window already divided has no room
// for, so this shows the left one. The sample files main writes to a
// temporary directory stay with main; what the pane carries here is the text
// it makes, which needs none.
func Show(win *mygo.Window) func() {
	a := &demo{nextID: 2}
	p := &pane{
		name:   "拖放",
		app:    a,
		status: ui.NewSignal("按 Escape 取消拖拽。"),
		notes:  ui.NewSignalFunc([]*note{{ID: 1, Title: "一张便签"}}, nil),
	}
	return p.view
}
