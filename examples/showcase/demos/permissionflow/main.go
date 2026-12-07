// Permissionflow lists the permissions the system keeps for apps, with
// their status, and asks for them: with the system's prompt, or by
// guiding the user to System Settings, where a panel under its window
// holds the app to drag into the list (plugins/permissionflow).
//
//	go run ./examples/permissionflow
//
// Run from a terminal, macOS gives the permissions to the terminal: build
// the app (go run ./cmd/mygo build examples/permissionflow) to see them
// given to it.
package permissionflow

import (

	"github.com/egoist/mygo/plugins/permissionflow"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// row is a permission the system has, and what is known of it.
type row struct {
	p     permissionflow.Permission
	state *ui.Signal[rowState]
}

// rowState is what is known of a permission: its status, the error
// asking for it ended with, and whether it is being asked for.
type rowState struct {
	status permissionflow.Status
	err    error
	busy   bool
}

func newRow(p permissionflow.Permission, s permissionflow.Status) *row {
	return &row{p: p, state: ui.NewSignal(rowState{status: s})}
}

// model is the state the window shows, and how it reaches the system,
// which the test replaces.
type model struct {
	rows    []*row
	request func(permissionflow.Permission)
	guide   func(permissionflow.Permission)
}

var (
	fill    = s.Of(s.Width(s.Fill), s.Height(s.Fill))
	header  = s.Of(s.Padding(16, 16, 8, 16), s.Gap(4))
	title   = s.Of(s.FontSize(20), s.FontWeight(s.Bold))
	muted   = s.TextColor(s.Palette.TextMuted)
	list    = s.Of(s.Padding(0, 16, 16, 16), s.Gap(8))
	card    = s.Of(s.Direction(s.Horizontal), s.Gap(12), s.Padding(10, 12), s.Align(s.Center), s.Radius(8), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	name    = s.FontWeight(s.Bold)
	empty   = s.Of(s.Grow(1), s.Align(s.Center), s.Justify(s.Center))
	details = s.Of(s.Grow(1), s.Gap(2))
)

func (m *model) view() {
	ui.Column().Style(fill).Children(func() {
		ui.Column().Style(header).Children(func() {
			ui.Text("Permissions").Style(title)
			ui.Text("Request asks with the system's prompt. Guide opens the system's settings, with the app to drag where they take it.").Style(muted)
		})
		if len(m.rows) == 0 {
			ui.Column().Style(empty).Children(func() {
				ui.Text("This system keeps none of these permissions for apps.").Style(muted)
			})
			return
		}
		ui.ScrollView().Style(s.Grow(1)).Children(func() {
			ui.Column().Style(list).Children(func() {
				for _, r := range m.rows {
					m.rowView(r)
				}
			})
		})
	})
}

func (m *model) rowView(r *row) {
	ui.Row().Style(card).Children(func() {
		ui.Column().Style(details).Children(func() {
			ui.Text(r.p.Title()).Style(name)
			status := ui.Text(func() string {
				if s := r.state.Get(); s.err != nil {
					return s.err.Error()
				}
				return r.state.Get().status.String()
			})
			status.Style(s.Dynamic(func() s.Attr {
				st := r.state.Get()
				color := s.Palette.TextMuted
				switch {
				case st.err != nil:
					color = s.Palette.Danger
				case st.status == permissionflow.Granted:
					color = s.Palette.Success
				}
				return s.Of(s.FontSize(12), s.TextColor(color))
			}))
		})
		off := func() bool { s := r.state.Get(); return s.status == permissionflow.Granted || s.busy }
		ask := func(fn func(permissionflow.Permission)) func() {
			return func() {
				r.state.Update(func(s rowState) rowState { s.busy = true; return s })
				fn(r.p)
			}
		}
		ui.Button("Request").Label("Request " + r.p.Title()).Key(string(r.p) + "-request").Disabled(off).OnClick(ask(m.request))
		ui.PrimaryButton("Guide").Label("Guide to " + r.p.Title()).Key(string(r.p) + "-guide").Disabled(off).OnClick(ask(m.guide))
	})
}

// refresh checks every permission again.
func (m *model) refresh() {
	for _, r := range m.rows {
		status, err := permissionflow.Check(r.p)
		r.state.Update(func(s rowState) rowState { s.status, s.err = status, err; return s })
	}
}

