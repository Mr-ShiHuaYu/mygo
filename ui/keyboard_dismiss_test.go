package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

func TestContextBlurClearsFocusAndTextInput(t *testing.T) {
	val := NewSignal("hello")
	var focused bool
	var ctx *Context
	tt := NewTester(func() {
		ctx = Current()
		Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			TextInput(val).Label("Note").OnFocus(func(f bool) { focused = f }).Style(style.Width(200), style.Height(36))
		})
	}, 320, 240)
	defer tt.Close()

	// Blurring when nothing is focused is a no-op.
	ctx.Blur()
	if focused || tt.h.input.Active {
		t.Fatalf("unexpected focus after initial blur: focused=%v active=%v", focused, tt.h.input.Active)
	}

	if err := tt.Click("Note"); err != nil {
		t.Fatal(err)
	}
	if !focused || !tt.h.input.Active {
		t.Fatalf("input did not focus: focused=%v active=%v", focused, tt.h.input.Active)
	}

	ctx.Blur()
	if focused || tt.h.input.Active {
		t.Fatalf("Blur did not clear focus/text input: focused=%v active=%v", focused, tt.h.input.Active)
	}

	// Nil receiver and closed contexts are safe no-ops.
	var nilCtx *Context
	nilCtx.Blur()
	tt.Close()
	ctx.Blur()
}

func TestContextBlurFromButtonClick(t *testing.T) {
	val := NewSignal("hello")
	var focused bool
	tt := NewTester(func() {
		Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Gap(8)).Children(func() {
			TextInput(val).Label("Note").OnFocus(func(f bool) { focused = f }).Style(style.Width(200), style.Height(36))
			Button("Done").KeepFocus().OnClick(func() { Current().Blur() }).Style(style.Width(80), style.Height(32))
		})
	}, 320, 240)
	defer tt.Close()

	if err := tt.Click("Note"); err != nil {
		t.Fatal(err)
	}
	if !focused || !tt.h.input.Active {
		t.Fatalf("input did not focus: focused=%v active=%v", focused, tt.h.input.Active)
	}
	if err := tt.Click("Done"); err != nil {
		t.Fatal(err)
	}
	if focused || tt.h.input.Active {
		t.Fatalf("Blur from button OnClick did not clear focus: focused=%v active=%v", focused, tt.h.input.Active)
	}
}

func TestKeyboardDismissEdgeCases(t *testing.T) {
	t.Run("disabled_container_and_disabled_child", func(t *testing.T) {
		val := NewSignal("draft")
		var focused bool
		tt := NewTester(func() {
			Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
				ScrollView().KeyboardDismiss().Disabled(true).Style(style.Width(style.Fill), style.Height(90)).Children(func() {
					Column().Style(style.Width(style.Fill), style.Height(300)).Children(func() {
						Text("Disabled area").Style(style.Height(40))
					})
				})
				ScrollView().KeyboardDismiss().Style(style.Width(style.Fill), style.Height(90)).Children(func() {
					Column().Style(style.Width(style.Fill), style.Height(300)).Children(func() {
						Button("Inactive").Disabled(true).Style(style.Width(style.Fill), style.Height(90))
					})
				})
				TextInput(val).Label("Composer").OnFocus(func(f bool) { focused = f }).Style(style.Width(style.Fill), style.Height(40))
			})
		}, 320, 240)
		defer tt.Close()

		tt.FingerDown(Point{160, 200})
		tt.FingerUp(Point{160, 200})
		if !focused || !tt.h.input.Active {
			t.Fatalf("composer did not focus on tap: focused=%v active=%v", focused, tt.h.input.Active)
		}

		// Panning inside a disabled KeyboardDismiss container does not blur.
		tt.FingerDown(Point{160, 45})
		tt.FingerMove(Point{160, 10})
		tt.FingerUp(Point{160, 10})
		if !focused || !tt.h.input.Active {
			t.Fatalf("pan in disabled KeyboardDismiss container blurred focus: focused=%v active=%v", focused, tt.h.input.Active)
		}

		// Panning over a disabled child inside an enabled KeyboardDismiss container blurs.
		tt.FingerDown(Point{160, 135})
		tt.FingerMove(Point{160, 100})
		tt.FingerUp(Point{160, 100})
		if focused || tt.h.input.Active {
			t.Fatalf("pan over disabled child inside enabled KeyboardDismiss kept focus: focused=%v active=%v", focused, tt.h.input.Active)
		}
	})

	t.Run("short_scroll_and_tap_keep_focus", func(t *testing.T) {
		val := NewSignal("draft")
		var focused bool
		var clicks int
		tt := NewTester(func() {
			Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
				ScrollView().KeyboardDismiss().Style(style.Width(style.Fill), style.Height(180)).Children(func() {
					Button("Pin").KeepFocus().OnClick(func() { clicks++ }).Style(style.Width(style.Fill), style.Height(60))
				})
				TextInput(val).Label("Composer").OnFocus(func(f bool) { focused = f }).Style(style.Width(style.Fill), style.Height(40))
			})
		}, 320, 240)
		defer tt.Close()

		tt.FingerDown(Point{160, 200})
		tt.FingerUp(Point{160, 200})
		if !focused || !tt.h.input.Active {
			t.Fatalf("composer did not focus on tap: focused=%v active=%v", focused, tt.h.input.Active)
		}

		// Tapping a KeepFocus button inside KeyboardDismiss without panning keeps focus.
		tt.FingerDown(Point{160, 30})
		tt.FingerUp(Point{160, 30})
		if clicks != 1 || !focused || !tt.h.input.Active {
			t.Fatalf("tap without pan should click and keep focus: clicks=%d focused=%v active=%v", clicks, focused, tt.h.input.Active)
		}

		// Panning the short (non-overflowing) scroll view still dismisses focus.
		tt.FingerDown(Point{160, 120})
		tt.FingerMove(Point{160, 80})
		tt.FingerUp(Point{160, 80})
		if focused || tt.h.input.Active {
			t.Fatalf("pan in short KeyboardDismiss scroll view kept focus: focused=%v active=%v", focused, tt.h.input.Active)
		}
	})
}

func TestKeyboardDismissOnTouchPan(t *testing.T) {
	for _, dismiss := range []bool{false, true} {
		name := "disabled"
		if dismiss {
			name = "enabled"
		}
		t.Run(name, func(t *testing.T) {
			val := NewSignal("draft")
			var focused bool
			tt := NewTester(func() {
				Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
					scroll := ScrollView().Style(style.Width(style.Fill), style.Height(180))
					if dismiss {
						scroll.KeyboardDismiss()
					}
					scroll.Children(func() {
						Column().Style(style.Width(style.Fill), style.Height(500)).Children(func() {
							Text("Message list").Style(style.Height(40))
						})
					})
					TextInput(val).Label("Composer").OnFocus(func(f bool) { focused = f }).Style(style.Width(style.Fill), style.Height(40))
				})
			}, 320, 240)
			defer tt.Close()

			tt.FingerDown(Point{160, 200})
			tt.FingerUp(Point{160, 200})
			if !focused || !tt.h.input.Active {
				t.Fatalf("composer did not focus on tap: focused=%v active=%v", focused, tt.h.input.Active)
			}

			// Drag the scroll view past touch slop.
			tt.FingerDown(Point{160, 120})
			tt.FingerMove(Point{160, 80})
			tt.FingerUp(Point{160, 80})

			if dismiss {
				if focused || tt.h.input.Active {
					t.Fatalf("pan with KeyboardDismiss kept focus: focused=%v active=%v", focused, tt.h.input.Active)
				}
			} else {
				if !focused || !tt.h.input.Active {
					t.Fatalf("pan without KeyboardDismiss cleared focus: focused=%v active=%v", focused, tt.h.input.Active)
				}
			}
		})
	}
}

// A finger that scrolls the focused text itself is still at work in it: the
// keyboard stays, and goes as the finger scrolls what is around the text.
func TestKeyboardDismissWhileScrollingFocusedText(t *testing.T) {
	long := strings.Repeat("A line of the rules.\n", 40)
	for _, tc := range []struct {
		name     string
		text     string
		focus    string
		own      bool // the text area has KeyboardDismiss itself
		from, to float32
		keeps    bool // the focus and the keyboard
		scrolls  bool // the text
	}{
		{name: "focused text", text: long, focus: "Rules", from: 120, to: 60, keeps: true, scrolls: true},
		{name: "on past the text's end", text: strings.Repeat("A line.\n", 8), focus: "Rules", from: 150, to: -150, keeps: true, scrolls: true},
		{name: "focused text at its top", text: long, focus: "Rules", from: 60, to: 120},
		{name: "focused text that fits", text: "One line", focus: "Rules", from: 120, to: 60},
		{name: "form around the text", text: long, focus: "Rules", from: 220, to: 160},
		{name: "text without the focus", text: long, focus: "Name", from: 120, to: 60, scrolls: true},
		{name: "text with KeyboardDismiss", text: long, focus: "Rules", own: true, from: 120, to: 60, scrolls: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			withOverscroll(t, overscrollBounce)
			rules, name := NewSignal(tc.text), NewSignal("")
			tt := NewTester(func() {
				ScrollView().KeyboardDismiss().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
					Column().Style(style.Width(style.Fill), style.Height(600)).Children(func() {
						TextInput(name).Label("Name").Style(style.Width(style.Fill), style.Height(40))
						area := TextArea(rules).Label("Rules").Style(style.Width(style.Fill), style.Height(120))
						if tc.own {
							area.KeyboardDismiss()
						}
					})
				})
			}, 320, 300)
			defer tt.Close()

			if err := tt.Focus(tc.focus); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			ed := editOf(t, tt, "Rules")
			before := ed.scrollY
			tt.FingerDown(Point{160, tc.from})
			step := (tc.to - tc.from) / 4
			tt.FingerMove(Point{160, tc.from + step})
			tt.FingerMove(Point{162, tc.from + step}) // no finger goes straight
			for i := range 3 {
				tt.FingerMove(Point{162, tc.from + step*float32(i+2)})
			}
			tt.FingerUp(Point{162, tc.to})
			if got := tt.Focused(tc.focus) && tt.TextInputState().Active; got != tc.keeps {
				t.Errorf("focus and keyboard stay: %v, want %v", got, tc.keeps)
			}
			if got := ed.scrollY > before; got != tc.scrolls {
				t.Errorf("the text scrolls: %v (%v to %v), want %v", got, before, ed.scrollY, tc.scrolls)
			}
		})
	}
}

// An editor that draws its text and scrolls it in OnScroll keeps the
// keyboard for the scrolls it takes, as a TextArea does.
func TestKeyboardDismissWhileScrollingFocusedClient(t *testing.T) {
	for _, takes := range []bool{true, false} {
		client := &readOnlyTouchClient{text: "draft"}
		tt := NewTester(func() {
			ScrollView().KeyboardDismiss().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
				Column().Style(style.Width(style.Fill), style.Height(600)).Children(func() {
					Box().Label("Code").TextInputClient(client).OnScroll(func(ScrollEvent) bool { return takes }).
						Style(style.Width(style.Fill), style.Height(120))
				})
			})
		}, 320, 300)
		if err := tt.Focus("Code"); err != nil {
			t.Fatal(err)
		}
		tt.FingerDown(Point{160, 100})
		tt.FingerMove(Point{160, 80})
		tt.FingerMove(Point{160, 60})
		tt.FingerUp(Point{160, 60})
		if got := tt.Focused("Code") && tt.TextInputState().Active; got != takes {
			t.Errorf("OnScroll returns %v: focus and keyboard stay: %v", takes, got)
		}
		tt.Close()
	}
}

// A focused text input that is itself a scroll container or virtual List
// (as richtext.Editor is) locks the pan as target: scrolling it keeps the
// keyboard, while panning when it fits or when it has KeyboardDismiss itself
// dismisses the keyboard.
func TestKeyboardDismissWhileScrollingFocusedContainer(t *testing.T) {
	for _, tc := range []struct {
		name     string
		list     bool // virtual List (like richtext.Editor) vs ScrollView
		overflow bool
		own      bool
		keeps    bool
	}{
		{name: "list overflows", list: true, overflow: true, keeps: true},
		{name: "list fits", list: true, overflow: false, keeps: false},
		{name: "list with KeyboardDismiss", list: true, overflow: true, own: true, keeps: false},
		{name: "scrollview overflows", list: false, overflow: true, keeps: true},
		{name: "scrollview fits", list: false, overflow: false, keeps: false},
		{name: "scrollview with KeyboardDismiss", list: false, overflow: true, own: true, keeps: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			withOverscroll(t, overscrollBounce)
			client := &readOnlyTouchClient{text: "draft"}
			rows := make([]int, 2)
			if tc.overflow {
				rows = make([]int, 30)
			}
			for i := range rows {
				rows[i] = i
			}
			items := NewSignalFunc(rows, func(a, b []int) bool { return false })
			tt := NewTester(func() {
				ScrollView().KeyboardDismiss().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
					Column().Style(style.Width(style.Fill), style.Height(600)).Children(func() {
						var el Element
						if tc.list {
							el = List(items, func(i int) int { return i }, func(i int, _ ListRow) {
								Text("Line").Style(style.Height(24))
							}).Element
						} else {
							h := float32(40)
							if tc.overflow {
								h = 400
							}
							el = ScrollView().Children(func() {
								Box().Style(style.Width(style.Fill), style.Height(h))
							})
						}
						el.Label("Rich").TextInputClient(client).Style(style.Width(style.Fill), style.Height(120))
						if tc.own {
							el.KeyboardDismiss()
						}
					})
				})
			}, 320, 300)
			defer tt.Close()

			if err := tt.Focus("Rich"); err != nil {
				t.Fatal(err)
			}
			tt.FingerDown(Point{160, 100})
			tt.FingerMove(Point{160, 80})
			tt.FingerMove(Point{160, 60})
			tt.FingerUp(Point{160, 60})
			if got := tt.Focused("Rich") && tt.TextInputState().Active; got != tc.keeps {
				t.Errorf("focus and keyboard stay: %v, want %v", got, tc.keeps)
			}
		})
	}
}

// A single-move pan or flick past touch slop starting on a focused input
// dismisses the keyboard when the input does not scroll (single-line TextInput
// or short TextArea), and keeps it when a flick flings a long TextArea.
func TestKeyboardDismissSingleMovePanOnFocusedInput(t *testing.T) {
	long := strings.Repeat("A line of text.\n", 40)
	for _, tc := range []struct {
		name  string
		kind  string // "input", "short-area", "long-area"
		flick bool
		keeps bool
	}{
		{name: "single-line TextInput slow", kind: "input", flick: false, keeps: false},
		{name: "single-line TextInput flick", kind: "input", flick: true, keeps: false},
		{name: "short TextArea slow", kind: "short-area", flick: false, keeps: false},
		{name: "short TextArea flick", kind: "short-area", flick: true, keeps: false},
		{name: "long TextArea flick", kind: "long-area", flick: true, keeps: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			withOverscroll(t, overscrollBounce)
			val := NewSignal("One line")
			if tc.kind == "long-area" {
				val.Set(long)
			}
			outer := NewScrollState()
			tt := NewTester(func() {
				ScrollView().TrackScroll(outer).KeyboardDismiss().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
					Column().Style(style.Width(style.Fill), style.Height(800)).Children(func() {
						if tc.kind == "input" {
							TextInput(val).Label("Field").Style(style.Width(style.Fill), style.Height(120))
						} else {
							TextArea(val).Label("Field").Style(style.Width(style.Fill), style.Height(120))
						}
					})
				})
			}, 320, 300)
			defer tt.Close()

			if err := tt.Focus("Field"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			tt.FingerDown(Point{160, 100})
			if !tc.flick {
				// Exceed touchHorizon without triggering longPressDelay so
				// lifting starts no fling.
				tt.Advance(200 * time.Millisecond)
			} else {
				tt.Advance(16 * time.Millisecond)
			}
			tt.FingerMove(Point{160, 40})
			tt.FingerUp(Point{160, 40})
			for range 10 {
				tt.Advance(16 * time.Millisecond)
			}
			if got := tt.Focused("Field") && tt.TextInputState().Active; got != tc.keeps {
				t.Errorf("focus and keyboard stay: %v, want %v (outer scrollY=%v)", got, tc.keeps, outer.Y())
			}
			if tc.kind == "long-area" {
				if ed := editOf(t, tt, "Field"); ed.scrollY <= 0 {
					t.Errorf("long TextArea did not fling: scrollY=%v", ed.scrollY)
				}
			} else if tc.flick && outer.Y() <= 0 {
				t.Errorf("outer ScrollView did not fling: scrollY=%v", outer.Y())
			}
		})
	}
}
