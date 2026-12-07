#!/usr/bin/env python3
"""Copy the native UI examples into examples/showcase/demos as importable
packages, so that one window can draw them all.

The originals stay exactly as they are: this is a copy, not a refactor, so
`go run ./examples/<name>` keeps working and the tests keep passing. Each
copy gets the example's own package name and a Show function, which draws it.

    python examples/showcase/copy.py
"""
import pathlib
import re
import shutil
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]
EXAMPLES = ROOT / "examples"
OUT = pathlib.Path(__file__).resolve().parent / "demos"

# The examples a Windows XP build can show: native UI only. The web page ones
# (hello, frameless, native, todo) and those that bring in a WebView
# (embed-webview, liquid-glass, mobile, tabs) need WebView2, which XP does not
# have. render writes a video to a path it takes from its flags; launcher and
# notes read and write the user's own files; gallery is this very window.
SKIP = {
    "hello", "frameless", "native", "todo",
    "embed-webview", "liquid-glass", "mobile", "tabs",
    "showcase", "render", "launcher", "notes",
}


def drop_unused_imports(src: str) -> str:
    """Remove the imports nothing in src names any more.

    main() goes with its imports, and the setup it did may have been the only
    user of a few others, so each import is checked against the rest of the
    file rather than left for the compiler to refuse. Only the import block is
    edited: a path that appears elsewhere in the file is not a path.
    """
    m = re.search(r"^import \(\n.*?^\n?\)\n", src, re.M | re.S)
    if not m:
        return src
    block = m.group(0)
    body = src[:m.start()] + src[m.end():]
    lines = block.split("\n")
    kept = []
    for line in lines:
        im = re.match(r'^\t(?:([\w.]+) )?"([^"]+)"', line)
        if im:
            alias, path = im.group(1), im.group(2)
            # A blank import brings no name to look for, and its effect is the
            # reason it is there: keep it.
            if alias == "_":
                kept.append(line)
                continue
            # A blank import brings no name to look for, and its effect is the
            # reason it is there: keep it.
            if alias == "_":
                kept.append(line)
                continue
            # An alias is how the file names the package, so that is what to
            # look for; a plain import is named by its last path element.
            pkg = alias or path.rsplit("/", 1)[-1]
            # A version suffix is not the package's name: math/rand/v2 is
            # rand.
            if not alias and re.fullmatch(r"v\d+", pkg):
                pkg = path.rsplit("/", 2)[-2]
            # A version suffix is not the package's name: math/rand/v2 is
            # rand.
            if not alias and re.fullmatch(r"v\d+", pkg):
                pkg = path.rsplit("/", 2)[-2]
            # Match a use of the package, not a mention in a string: a MIME
            # type or a URL naming the project is not the package.
            code = re.sub(r'"(?:[^"\\]|\\.)*"', '""', body)
            code = re.sub(r"`[^`]*`", '""', code)
            # Nor is a mention in a comment a use.
            code = re.sub(r"//[^\n]*", "", code)
            # Nor is a mention in a comment a use.
            code = re.sub(r"//[^\n]*", "", code)
            if not re.search(r"(?<![\w.])" + re.escape(pkg) + r"\.", code):
                continue
        kept.append(line)
    return src[:m.start()] + "\n".join(kept) + src[m.end():]


def pkg_name(dirname: str) -> str:
    return re.sub(r"[^a-z0-9]", "", dirname)


def show_func(pkg: str, ctor: str) -> str:
    # A view holds its own state in the retained engine, so Show makes the
    # example and hands its view over; the window calls that view on the
    # frames it needs, and the state lives as long as the window shows it.
    return (
        f"\n// Show returns the example's view.\n"
        f"func Show() func() {{\n"
        f"\treturn {ctor}.view\n}}\n"
    )


def find_ctor(text: str):
    """The example's constructor call, taken whole from its main.

    It is the statement that makes the app, balanced over as many lines as it
    spans, so that one whose fields fill several lines builds the way its own
    main does. A leading := is dropped; what is left is the value.
    """
    lines = text.split("\n")
    for i, line in enumerate(lines):
        m = re.match(r"^\t\w+ := (.*)$", line)
        if not m:
            continue
        expr = m.group(1)
        j = i
        while expr.count("{") > expr.count("}") or expr.count("(") > expr.count(")"):
            j += 1
            if j >= len(lines):
                break
            expr += "\n" + lines[j]
        name = re.split(r"[({\s]", expr.strip().lstrip("&"), 1)[0]
        if name.startswith("new") or (name[:1].isupper() and "{" in expr):
            return expr.strip()
    return None


# Constructors the pattern cannot read: these examples set up more than an
# app in main (a temporary directory, flags, native modules), so what the
# window needs is written here instead.
HANDWRITTEN = {
    "chart-streaming": ('newWaveform("polyline", 15000)', None),
    "native-module": ("newApp()", "native"),
    "permissionflow": ("newModel()", "permission"),
    "drag-drop": ("nil", "drag"),
    "sf-symbols": ("newGallery(sfsymbols.Names())", None),
    "text-buffer": ("nil", "textbuffer"),
    "wind": ("newApp(rand.Uint32())", None),
    "counter-native": ("nil", "plainview"),
    # gallery is its own window: a router, a sidebar and thirteen pages. It
    # shows whole, with its sidebar, so that a page picked there opens.
    "gallery": ("nil", "galleryview"),
    # gallery is its own window: a router, a sidebar and thirteen pages. It
    # shows whole, with its sidebar, so that a page picked there opens.
    "gallery": ("nil", "galleryview"),
    "counter-native": ("nil", "plainview"),
    # gallery is its own window: a router, a sidebar and thirteen pages. It
    # shows whole, with its sidebar, so that a page picked there opens.
    "gallery": ("nil", "galleryview"),
    # gallery is its own window: a router, a sidebar and thirteen pages. It
    # shows whole, with its sidebar, so that a page picked there opens.
    "gallery": ("nil", "galleryview"),
    "sf-symbols": ("newGallery(sfsymbols.Names())", None),
    "text-buffer": ("nil", "textbuffer"),
    "wind": ("newApp(rand.Uint32())", None),
    "counter-native": ("nil", "plainview"),
    # gallery is its own window: a router, a sidebar and thirteen pages. It
    # shows whole, with its sidebar, so that a page picked there opens.
    "gallery": ("nil", "galleryview"),
    # gallery is its own window: a router, a sidebar and thirteen pages. It
    # shows whole, with its sidebar, so that a page picked there opens.
    "gallery": ("nil", "galleryview"),
    "counter-native": ("nil", "plainview"),
    # gallery is its own window: a router, a sidebar and thirteen pages. It
    # shows whole, with its sidebar, so that a page picked there opens.
    "gallery": ("nil", "galleryview"),
    # gallery is its own window: a router, a sidebar and thirteen pages. It
    # shows whole, with its sidebar, so that a page picked there opens.
    "gallery": ("nil", "galleryview"),
}


def handwritten_show(name: str, pkg: str, ctor: str, kind: str | None) -> str:
    """The Show for an example whose setup main does, written out.

    Each one repeats what its main does, but on the view alone: a demo has
    no temporary files to write, no flags to read, and no window to close.
    """
    if kind == "native":
        return f"""package {pkg}

import (
\t"github.com/egoist/mygo/examples/showcase/demos/{name}/modules/language"
\t"github.com/egoist/mygo/examples/showcase/demos/{name}/modules/motion"
\t"github.com/egoist/mygo/examples/showcase/demos/{name}/modules/places"
\t"github.com/egoist/mygo/native"
\t"github.com/egoist/mygo/ui"
)

// Show returns the example's view, with the modules its main loads: a
// language analyzer, an animation for the map's hues, and the map itself,
// each kept only where the platform has one.
func Show() func() {{
\ta := &app{{
\t\ttext:   ui.NewSignal("Bonjour tout le monde. Comment allez-vous ?"),
\t\tcenter: ui.NewSignal(places.Place{{}}),
\t}}
\ta.analyzer, a.err = language.NewAnalyzer()
\tif anim, err := motion.NewAnimation(); err == nil {{
\t\ta.hues = native.NewTexture()
\t\ta.animated = anim.Attach(a.hues, 320)
\t}}
\tif m, err := places.NewMap(); err == nil {{
\t\ta.m = m
\t\ta.sharing, _ = places.NewSharing()
\t\tm.Show(places.Place{{Latitude: 48.8566, Longitude: 2.3522}}, 0.2)
\t}}
\treturn a.view
}}
"""
    if kind == "permission":
        return f"""package {pkg}

import (
\t"context"
\t"errors"

\t"github.com/egoist/mygo"
\t"github.com/egoist/mygo/plugins/permissionflow"
)

// Show returns the example's view, listing the permissions this system
// keeps for apps: none on a system that has no notion of them, which the
// view says.
func Show() func() {{
\tm := &model{{}}
\tfor _, p := range permissionflow.All() {{
\t\tif _, err := permissionflow.Check(p); !errors.Is(err, errors.ErrUnsupported) {{
\t\t\tm.rows = append(m.rows, newRow(p, permissionflow.NotDetermined))
\t\t}}
\t}}
\tdone := func(p permissionflow.Permission, err error) {{
\t\tmygo.RunOnMain(func() {{
\t\t\tm.refresh()
\t\t\tfor _, r := range m.rows {{
\t\t\t\tif r.p == p {{
\t\t\t\t\tr.state.Update(func(s rowState) rowState {{
\t\t\t\t\t\ts.busy = false
\t\t\t\t\t\ts.err = err
\t\t\t\t\t\tif err == nil {{
\t\t\t\t\t\t\ts.status = permissionflow.Granted
\t\t\t\t\t\t}}
\t\t\t\t\t\treturn s
\t\t\t\t\t}})
\t\t\t\t}}
\t\t\t}}
\t\t}})
\t}}
\tm.request = func(p permissionflow.Permission) {{
\t\tgo func() {{
\t\t\t_, err := permissionflow.Request(context.Background(), p)
\t\t\tdone(p, err)
\t\t}}()
\t}}
\tm.guide = func(p permissionflow.Permission) {{
\t\tgo func() {{
\t\t\t_, err := permissionflow.Guide(context.Background(), p, permissionflow.GuideOptions{{}})
\t\t\tdone(p, err)
\t\t}}()
\t}}
\treturn m.view
}}
"""
    if kind == "galleryview":
        return f"""package {pkg}

import "github.com/egoist/mygo"

// Show returns the gallery's view: the toolkit's own window, with its
// sidebar of pages, its toolbar and the history of the pages visited. It
// shows whole rather than a page alone, since the pages are what its
// sidebar offers.
func Show() func() {{
\tg := newGallery(pagePath("Controls"))
\t// The languages its Languages page offers, as its main sets them.
\tmygo.App.SetLanguages(galleryLanguages...)
\treturn g.view
}}
"""
    if kind == "galleryview":
        return f"""package {pkg}

import "github.com/egoist/mygo"

// Show returns the gallery's view: the toolkit's own window, with its
// sidebar of pages, its toolbar and the history of the pages visited. It
// shows whole rather than a page alone, since the pages are what its
// sidebar offers.
func Show() func() {{
\tg := newGallery(pagePath("Controls"))
\t// The languages its Languages page offers, as its main sets them.
\tmygo.App.SetLanguages(galleryLanguages...)
\treturn g.view
}}
"""
    if kind == "plainview":
        return f"""package {pkg}

// Show returns the example's view: the counter its main hands the window.
func Show() func() {{
\treturn counter
}}
"""
    if kind == "galleryview":
        return f"""package {pkg}

import "github.com/egoist/mygo"

// Show returns the gallery's view: the toolkit's own window, with its
// sidebar of pages, its toolbar and the history of the pages visited. It
// shows whole rather than a page alone, since the pages are what its
// sidebar offers.
func Show() func() {{
\tg := newGallery(pagePath("Controls"))
\t// The languages its Languages page offers, as its main sets them.
\tmygo.App.SetLanguages(galleryLanguages...)
\treturn g.view
}}
"""
    if kind == "galleryview":
        return f"""package {pkg}

import "github.com/egoist/mygo"

// Show returns the gallery's view: the toolkit's own window, with its
// sidebar of pages, its toolbar and the history of the pages visited. It
// shows whole rather than a page alone, since the pages are what its
// sidebar offers.
func Show() func() {{
\tg := newGallery(pagePath("Controls"))
\t// The languages its Languages page offers, as its main sets them.
\tmygo.App.SetLanguages(galleryLanguages...)
\treturn g.view
}}
"""
    if kind == "plainview":
        return f"""package {pkg}

// Show returns the example's view: the counter its main hands the window.
func Show() func() {{
\treturn counter
}}
"""
    if kind == "textbuffer":
        return f"""package {pkg}

// Show returns the example's view over a buffer of 100000 lines: what its
// main opens, without the window.
func Show() func() {{
\treturn view(newState(100000))
}}
"""
    if kind == "galleryview":
        return f"""package {pkg}

import "github.com/egoist/mygo"

// Show returns the gallery's view: the toolkit's own window, with its
// sidebar of pages, its toolbar and the history of the pages visited. It
// shows whole rather than a page alone, since the pages are what its
// sidebar offers.
func Show() func() {{
\tg := newGallery(pagePath("Controls"))
\t// The languages its Languages page offers, as its main sets them.
\tmygo.App.SetLanguages(galleryLanguages...)
\treturn g.view
}}
"""
    if kind == "galleryview":
        return f"""package {pkg}

import "github.com/egoist/mygo"

// Show returns the gallery's view: the toolkit's own window, with its
// sidebar of pages, its toolbar and the history of the pages visited. It
// shows whole rather than a page alone, since the pages are what its
// sidebar offers.
func Show() func() {{
\tg := newGallery(pagePath("Controls"))
\t// The languages its Languages page offers, as its main sets them.
\tmygo.App.SetLanguages(galleryLanguages...)
\treturn g.view
}}
"""
    if kind == "plainview":
        return f"""package {pkg}

// Show returns the example's view: the counter its main hands the window.
func Show() func() {{
\treturn counter
}}
"""
    if kind == "galleryview":
        return f"""package {pkg}

import "github.com/egoist/mygo"

// Show returns the gallery's view: the toolkit's own window, with its
// sidebar of pages, its toolbar and the history of the pages visited. It
// shows whole rather than a page alone, since the pages are what its
// sidebar offers.
func Show() func() {{
\tg := newGallery(pagePath("Controls"))
\t// The languages its Languages page offers, as its main sets them.
\tmygo.App.SetLanguages(galleryLanguages...)
\treturn g.view
}}
"""
    if kind == "galleryview":
        return f"""package {pkg}

import "github.com/egoist/mygo"

// Show returns the gallery's view: the toolkit's own window, with its
// sidebar of pages, its toolbar and the history of the pages visited. It
// shows whole rather than a page alone, since the pages are what its
// sidebar offers.
func Show() func() {{
\tg := newGallery(pagePath("Controls"))
\t// The languages its Languages page offers, as its main sets them.
\tmygo.App.SetLanguages(galleryLanguages...)
\treturn g.view
}}
"""
    if kind == "plainview":
        return f"""package {pkg}

// Show returns the example's view: the counter its main hands the window.
func Show() func() {{
\treturn counter
}}
"""
    if kind == "textbuffer":
        return f"""package {pkg}

// Show returns the example's view over a buffer of 100000 lines: what its
// main opens, without the window.
func Show() func() {{
\treturn view(newState(100000))
}}
"""
    if kind == "drag":
        return f"""package {pkg}

import "github.com/egoist/mygo/ui"

// Show returns the example's view: one pane that cards drag out of and into.
// Its main opens two windows, which a window already divided has no room
// for, so this shows the left one. The sample files main writes to a
// temporary directory stay with main; what the pane carries here is the text
// it makes, which needs none.
func Show() func() {{
\ta := &demo{{nextID: 2}}
\tp := &pane{{
\t\tname:   "拖放",
\t\tapp:    a,
\t\tstatus: ui.NewSignal("按 Escape 取消拖拽。"),
\t\tnotes:  ui.NewSignalFunc([]*note{{{{ID: 1, Title: "一张便签"}}}}, nil),
\t}}
\treturn p.view
}}
"""
    return ""


def main() -> int:
    if OUT.exists():
        shutil.rmtree(OUT)
    OUT.mkdir(parents=True)

    made = []
    for d in sorted(EXAMPLES.iterdir()):
        if not d.is_dir() or d.name in SKIP:
            continue
        main_go = d / "main.go"
        if not main_go.exists():
            continue
        text = main_go.read_text(encoding="utf-8")
        if "ui.View" not in text and d.name not in HANDWRITTEN:
            continue
        ctor = find_ctor(text)
        kind = None
        if d.name in HANDWRITTEN:
            ctor, kind = HANDWRITTEN[d.name]
        if not ctor:
            continue
        # The type the constructor returns, from its definition.
        pkg = pkg_name(d.name)
        dest = OUT / d.name
        dest.mkdir()
        # Copy every non-test Go file and every asset, package renamed.
        # Subdirectories come along too: an example's own modules live there.
        for f in d.rglob("*"):
            if f.is_dir():
                continue
            target = dest / f.relative_to(d)
            target.parent.mkdir(parents=True, exist_ok=True)
            if f.suffix == ".go":
                if f.name.endswith("_test.go"):
                    continue
                s = f.read_text(encoding="utf-8")
                s = re.sub(r"^package main\b", f"package {pkg}", s, count=1, flags=re.M)
                # An example's own subpackages move with it: a module that
                # imports a sibling now imports the copy.
                s = s.replace(
                    f"github.com/egoist/mygo/examples/{d.name}/",
                    f"github.com/egoist/mygo/examples/showcase/demos/{d.name}/",
                )
                # An example's own subpackages move with it: a module that
                # imports a sibling now imports the copy.
                s = s.replace(
                    f"github.com/egoist/mygo/examples/{d.name}/",
                    f"github.com/egoist/mygo/examples/showcase/demos/{d.name}/",
                )
                # main() has no place in a demo, and the log it alone used
                # goes with it.
                s = re.sub(r"\nfunc main\(\) \{.*?\n\}\n", "\n", s, flags=re.S)
                if "log." not in s:
                    s = re.sub(r'^\t"log"\n', "", s, count=1, flags=re.M)
                # Drop the imports only main used: the window one, and ui
                # when nothing else here names it.
                if "mygo." not in s:
                    s = re.sub(r'^\t"github.com/egoist/mygo"\n', "", s, count=1, flags=re.M)
                if "ui." not in s:
                    s = re.sub(r'^\t"github.com/egoist/mygo/ui"\n', "", s, count=1, flags=re.M)
                if "fmt." not in s:
                    s = re.sub(r'^\t"fmt"\n', "", s, count=1, flags=re.M)
                s = drop_unused_imports(s)
                s = drop_unused_imports(s)
                # Drop the imports only main used: the window one, and ui
                # when nothing else here names it.
                if "mygo." not in s:
                    s = re.sub(r'^\t"github.com/egoist/mygo"\n', "", s, count=1, flags=re.M)
                if "ui." not in s:
                    s = re.sub(r'^\t"github.com/egoist/mygo/ui"\n', "", s, count=1, flags=re.M)
                if "fmt." not in s:
                    s = re.sub(r'^\t"fmt"\n', "", s, count=1, flags=re.M)
                s = drop_unused_imports(s)
                s = drop_unused_imports(s)
                target.write_text(s, encoding="utf-8")
            else:
                shutil.copy2(f, target)
        # The window's way in: a Show that returns the example's view.
        if kind:
            (dest / "showcase.go").write_text(
                handwritten_show(d.name, pkg, ctor, kind), encoding="utf-8")
        else:
            body = show_func(pkg, ctor)
            # The constructor may name packages main imported; Show has to
            # import them itself.
            imports = []
            if "mygo." in body:
                imports.append('"github.com/egoist/mygo"')
            if "ui." in body:
                imports.append('"github.com/egoist/mygo/ui"')
            # Only what the example's own files do not already import, which
            # Show would be redeclaring.
            have = ""
            for g in dest.glob("*.go"):
                if g.name != "showcase.go":
                    have += g.read_text(encoding="utf-8")
            # The example's own package may carry the imported package's name:
            # sf-symbols is package sfsymbols and imports plugins/sfsymbols, so
            # Show names the plugin by an alias.
            if "sfsymbols." in body:
                imports.append('sym "github.com/egoist/mygo/plugins/sfsymbols"')
                body = body.replace("sfsymbols.", "sym.")
            # The seed main reads belongs to main; Show reads one itself.
            if "rand." in body:
                imports.append('"math/rand/v2"')
            # Only what the example's own files do not already import, which
            # Show would be redeclaring.
            have = ""
            for g in dest.glob("*.go"):
                if g.name != "showcase.go":
                    have += g.read_text(encoding="utf-8")
            # The example's own package may carry the imported package's name:
            # sf-symbols is package sfsymbols and imports plugins/sfsymbols, so
            # Show names the plugin by an alias.
            if "sfsymbols." in body:
                imports.append('sym "github.com/egoist/mygo/plugins/sfsymbols"')
                body = body.replace("sfsymbols.", "sym.")
            # The seed main reads belongs to main; Show reads one itself.
            if "rand." in body:
                imports.append('"math/rand/v2"')
            imports = list(dict.fromkeys(imports))
            imports = list(dict.fromkeys(imports))
            head = f"package {pkg}\n"
            if imports:
                head += "\nimport (\n\t" + "\n\t".join(imports) + "\n)\n"
            (dest / "showcase.go").write_text(head + body, encoding="utf-8")
        made.append((d.name, pkg))
    print(f"copied {len(made)}: {' '.join(n for n, _ in made)}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
