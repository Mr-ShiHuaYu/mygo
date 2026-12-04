//go:build !js

package mygo

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestWriteTypeScriptBindsNothing writes no client for an app that binds
// no services and declares no events, as one of native UI, which has
// nothing for a frontend to call: generate mode leaves no file behind.
func TestWriteTypeScriptBindsNothing(t *testing.T) {
	ipc.Lock()
	services, events := ipc.services, ipc.events
	ipc.services, ipc.events = nil, nil
	ipc.Unlock()
	t.Cleanup(func() {
		ipc.Lock()
		ipc.services, ipc.events = services, events
		ipc.Unlock()
	})
	// Services of MyGo's own, as plugins bind, are no reason for one.
	ipc.Lock()
	ipc.services = []*service{{name: "internal", internal: true}}
	ipc.Unlock()

	out := filepath.Join(t.TempDir(), "src", "mygo.ts")
	if err := WriteTypeScript(out); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		b, _ := os.ReadFile(out)
		t.Fatalf("binding nothing wrote %s: %q", out, b)
	}
	if _, err := os.Stat(filepath.Dir(out)); !os.IsNotExist(err) {
		t.Errorf("binding nothing made the directory %s", filepath.Dir(out))
	}
}

// TestDocumentServiceTypeScript generates the client of a document
// service: the content's type and the state. (Without the sources, as in
// a test binary run elsewhere, parameters are named arg0.)
func TestDocumentServiceTypeScript(t *testing.T) {
	if !sourceTreeOnDisk() {
		t.Skip("the binary's source tree is not on this machine")
	}
	ipc.Lock()
	services, events := ipc.services, ipc.events
	ipc.services, ipc.events = nil, nil
	ipc.Unlock()
	t.Cleanup(func() {
		ipc.Lock()
		ipc.services, ipc.events = services, events
		ipc.Unlock()
	})
	type Note struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	}
	ds := &Documents[Note]{}
	if err := bind("Note", ds.Service(), false); err != nil {
		t.Fatal(err)
	}
	src, err := GenerateTypeScript()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`content: bind<[], Note>("Note.Content", () => [])`,
		`setContent: bind<[Note], void>("Note.SetContent", (content: Note) => [content])`,
		`state: bind<[], DocumentState>("Note.State", () => [])`,
		`save: bind<[], void>("Note.Save", () => [])`,
		"readOnly: boolean",
	} {
		if !strings.Contains(string(src), want) {
			t.Errorf("the client lacks %q:\n%s", want, src)
		}
	}
}

// sourceTreeOnDisk reports whether the source files the test binary was
// built from are readable here. Parameter names come from the sources'
// syntax trees, which the binary locates by its build paths: on another
// machine, as Windows XP reading a tree staged elsewhere, they are gone
// and every name falls back to argN.
func sourceTreeOnDisk() bool {
	pc, _, _, ok := runtime.Caller(0)
	if !ok {
		return false
	}
	fn := runtime.FuncForPC(pc)
	if fn == nil {
		return false
	}
	file, _ := fn.FileLine(pc)
	if file == "" {
		return false
	}
	_, err := os.Stat(file)
	return err == nil
}
