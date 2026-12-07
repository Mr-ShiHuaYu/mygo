#!/usr/bin/env python3
"""Give each copied example a Show function, and write the table the
showcase draws from.

The state each example needs to start is worked out from its original main,
which the copy dropped: `a := newApp()`, `s := &counter{}`, and the few that
build their own structure first.

    python examples/showcase/entry.py
"""
import pathlib
import re
import sys

HERE = pathlib.Path(__file__).resolve().parent
ROOT = HERE.parents[1]
EXAMPLES = ROOT / "examples"
DEMOS = HERE / "demos"

# How each example starts, as its own main does it. The value is the Go
# expression that makes its state, and the type that expression returns.
START = {
    "blackhole":        ("newApp()", "*app"),
    "chart-streaming":  ('newWaveform("polyline", 15000)', "*waveform"),
    "chat-glow":        ("newApp()", "*app"),
    "clipboard":        ('&demo{note: note{Title: "A portable note", Body: "Shared clipboard and drag representations."}}', "*demo"),
    "code-editor":      ("newCodeEditor()", "*app"),
    "confetti":         ("newApp()", "*app"),
    "counter-native":   ("&counter{}", "*counter"),
    "effort-slider":    ("newSlider()", "*slider"),
    "farm":             ("newFarm(true)", "*farm"),
    "flyout":           ('&app{note: ""}', "*app"),
    "loading":          ("&gallery{size: 1}", "*gallery"),
    "markdown-chat":    ("&chat{}", "*chat"),
    "mayoi":            ("newMayoi(true)", "*mayoi"),
    "menubar-flyout":   ("&app{sound: true, minutes: 25}", "*app"),
    "menubar-native":   ("&notes{}", "*notes"),
    "native-module":    ("&app{text: \"Bonjour tout le monde. Comment allez-vous ?\"}", "*app"),
    "permissionflow":   ("&model{}", "*model"),
    "piano":            ("newPiano()", "*piano"),
    "rust-native":      ("&state{}", "*state"),
    "text-input":       ("&field{}", "*field"),
    "timeline":         ("&app{}", "*app"),
    "vibrancy":         ("&app{}", "*app"),
}

# The method that draws an example, where it is not view.
VIEWFN = {
    "drag-drop": "view",
}

# Examples whose state needs building up before the view runs, which a
# single expression cannot say: the code here returns it.
CTOR = {
    "code-editor": """func newCodeEditor() *app {
	a := &app{inline: "Words", selected: "server.go"}
	for _, s := range samples {
		a.files = append(a.files, newFile(s.name, s.text))
	}
	return a
}""",
}

DESC = {
    "blackhole":      "A black hole drawn with shaders, on a camera you drag",
    "chart-streaming": "A streaming waveform, 15000 samples per series",
    "chat-glow":      "A chat whose messages glow in their sender's color",
    "clipboard":      "A note with its own copy and drag representations",
    "code-editor":    "A code editor with a file list and syntax colors",
    "confetti":       "Confetti bursting under the pointer",
    "counter-native": "A counter in native UI, drawn from Go with no web page",
    "effort-slider":  "A slider with an effort scale and its own labels",
    "farm":           "A field of crops growing, drawn from Go",
    "flyout":         "A panel that flies out from its anchor",
    "loading":        "Loading placeholders of every kind",
    "markdown-chat":  "A chat that renders Markdown as it arrives",
    "mayoi":          "A character drawn from Go, breathing",
    "menubar-flyout": "A menu bar panel, as a timer's",
    "menubar-native": "A menu bar app with its own menu",
    "native-module":  "Native modules: a language analyzer, textures, a map",
    "permissionflow": "A permission prompt and the flow that follows it",
    "piano":          "A playable piano, with its keys drawn from Go",
    "rust-native":    "A Rust module called from Go",
    "text-input":     "Text fields of every kind",
    "timeline":       "A timeline of events along a track",
    "vibrancy":       "Translucent materials behind the content",
}


def main() -> int:
    rows = []
    for d in sorted(DEMOS.iterdir()):
        if not d.is_dir():
            continue
        name = d.name
        if name not in START:
            print(f"skip {name}: no start", file=sys.stderr)
            continue
        expr, typ = START[name]
        viewfn = VIEWFN.get(name, "view")
        pkg = re.sub(r"[^a-z0-9]", "", name)
        entry = d / "showcase.go"
        extra = ""
        if name in CTOR:
            extra = "\n" + CTOR[name] + "\n"
        entry.write_text(
            f"package {pkg}\n\n"
            f"import \"github.com/egoist/mygo/ui\"\n\n"
            f"// Show draws the example in c, on a state it starts the first time\n"
            f"// and keeps after that.\n"
            f"func Show(c *ui.Context) {{\n"
            f"\tif shown == nil {{\n\t\tshown = {expr}\n\t}}\n"
            f"\tshown.{viewfn}(c)\n}}\n\n"
            f"// shown is the example's state, nil until it is first drawn.\n"
            f"var shown {typ}\n"
            + extra,
            encoding="utf-8",
        )
        rows.append((name, pkg, DESC.get(name, name)))
    print(f"entries {len(rows)}")
    # The table of demos, which main.go holds.
    table = "\n".join(
        f'\t{{name: "{n}", desc: {go_str(dsc)}, show: {p}.Show}},' for n, p, dsc in rows
    )
    print(table)
    return 0


def go_str(s: str) -> str:
    return '"' + s.replace('"', '\\"') + '"'


if __name__ == "__main__":
    raise SystemExit(main())
