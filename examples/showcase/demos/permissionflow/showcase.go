package permissionflow

import (
	"context"
	"errors"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/permissionflow"
)

// Show returns the example's view, listing the permissions this system
// keeps for apps: none on a system that has no notion of them, which the
// view says.
func Show(win *mygo.Window) func() {
	m := &model{}
	for _, p := range permissionflow.All() {
		if _, err := permissionflow.Check(p); !errors.Is(err, errors.ErrUnsupported) {
			m.rows = append(m.rows, newRow(p, permissionflow.NotDetermined))
		}
	}
	done := func(p permissionflow.Permission, err error) {
		mygo.RunOnMain(func() {
			m.refresh()
			for _, r := range m.rows {
				if r.p == p {
					r.state.Update(func(s rowState) rowState {
						s.busy = false
						s.err = err
						if err == nil {
							s.status = permissionflow.Granted
						}
						return s
					})
				}
			}
		})
	}
	m.request = func(p permissionflow.Permission) {
		go func() {
			_, err := permissionflow.Request(context.Background(), p)
			done(p, err)
		}()
	}
	m.guide = func(p permissionflow.Permission) {
		go func() {
			_, err := permissionflow.Guide(context.Background(), p, permissionflow.GuideOptions{})
			done(p, err)
		}()
	}
	return m.view
}
