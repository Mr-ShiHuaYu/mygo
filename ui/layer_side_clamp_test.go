package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

func TestLayerSideClampKeepsPanelInsideWindow(t *testing.T) {
	const winW, winH = 260, 200
	margin := (Placement{}).margin()

	for _, side := range []Side{SideRight, SideLeft} {
		name := "right"
		if side == SideLeft {
			name = "left"
		}
		t.Run(name+"/fixed_wider_than_either_side", func(t *testing.T) {
			open := NewSignal(true)
			var panelEl Element
			tt := NewTester(func() {
				Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
					anchor := Box().Style(style.Width(60), style.Height(24))
					PopoverBase(anchor, open, func(panel Element) {
						panelEl = panel
						panel.Style(style.Width(180), style.Height(40))
						Text("Panel")
					}, Placement{Side: side, Offset: 4})
				})
			}, winW, winH)
			tt.Frame()
			r := panelEl.Bounds()
			if r.W <= 0 || r.H <= 0 {
				t.Fatalf("empty panel bounds: %+v", r)
			}
			if r.X < margin || r.X+r.W > winW-margin {
				t.Fatalf("side=%s panel %+v overflows horizontal window margin [%.0f, %.0f]", name, r, margin, winW-margin)
			}
			if r.Y < margin || r.Y+r.H > winH-margin {
				t.Fatalf("side=%s panel %+v overflows vertical window margin [%.0f, %.0f]", name, r, margin, winH-margin)
			}
		})

		t.Run(name+"/wrapping_remeasures_to_side_room", func(t *testing.T) {
			open := NewSignal(true)
			var anchorEl, panelEl Element
			tt := NewTester(func() {
				// Anchor near the bottom-right so side placement has 212px on the left and
				// re-measuring wraps the text to fit without overflowing either edge.
				Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.End), style.Justify(style.End), style.Padding(0, 0, 12, 0)).Children(func() {
					anchorEl = Box().Style(style.Width(40), style.Height(24))
					PopoverBase(anchorEl, open, func(panel Element) {
						panelEl = panel
						panel.Style(style.Padding(6))
						Text("A long tooltip or side popover message that wraps into multiple lines when constrained to the side room")
					}, Placement{Side: side, Offset: 4})
				})
			}, winW, winH)
			tt.Frame()
			a, r := anchorEl.Bounds(), panelEl.Bounds()
			if r.W <= 0 || r.H <= 0 {
				t.Fatalf("empty panel bounds: %+v", r)
			}
			if r.X < margin || r.X+r.W > winW-margin {
				t.Fatalf("side=%s wrapped panel %+v overflows horizontal margin [%.0f, %.0f]", name, r, margin, winW-margin)
			}
			if r.X+r.W > a.X-4 {
				t.Fatalf("side=%s wrapped panel %+v overlaps anchor %+v instead of re-measuring to side room", name, r, a)
			}
			if r.Y < margin || r.Y+r.H > winH-margin {
				t.Fatalf("side=%s wrapped panel %+v overflows vertical margin [%.0f, %.0f]", name, r, margin, winH-margin)
			}
		})

		t.Run(name+"/no_side_room_does_not_collapse", func(t *testing.T) {
			open := NewSignal(true)
			var panelEl Element
			tt := NewTester(func() {
				// Anchor spans the full window width so neither side has positive room.
				Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Justify(style.Center)).Children(func() {
					anchor := Box().Style(style.Width(style.Fill), style.Height(24))
					PopoverBase(anchor, open, func(panel Element) {
						panelEl = panel
						panel.Style(style.Width(style.Fill), style.Height(32))
						Text("Panel")
					}, Placement{Side: side, Offset: 4})
				})
			}, winW, winH)
			tt.Frame()
			r := panelEl.Bounds()
			wantW := winW - 2*margin
			if r.W != wantW || r.H <= 0 {
				t.Fatalf("side=%s panel %+v collapsed when side room <= 0, want W=%.0f", name, r, wantW)
			}
			if r.X < margin || r.X+r.W > winW-margin {
				t.Fatalf("side=%s panel %+v overflows horizontal margin [%.0f, %.0f]", name, r, margin, winW-margin)
			}
		})

		t.Run(name+"/match_width_preserved_when_clamped", func(t *testing.T) {
			open := NewSignal(true)
			var panelEl Element
			tt := NewTester(func() {
				Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
					anchor := Box().Style(style.Width(140), style.Height(24))
					PopoverBase(anchor, open, func(panel Element) {
						panelEl = panel
						Text("OK")
					}, Placement{Side: side, Offset: 4, MatchWidth: true})
				})
			}, winW, winH)
			tt.Frame()
			r := panelEl.Bounds()
			if r.W != 140 {
				t.Fatalf("side=%s MatchWidth panel %+v lost anchor width, want W=140", name, r)
			}
			if r.X < margin || r.X+r.W > winW-margin {
				t.Fatalf("side=%s MatchWidth panel %+v overflows horizontal margin [%.0f, %.0f]", name, r, margin, winW-margin)
			}
		})
	}
}
