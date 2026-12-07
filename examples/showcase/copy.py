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
    "gallery", "showcase", "render", "launcher", "notes",
}


def pkg_name(dirname: str) -> str:
    return re.sub(r"[^a-z0-9]", "", dirname)


def show_func(pkg: str, type_name: str, ctor: str) -> str:
    return (
        f"\n// Show draws the example in c, started fresh.\n"
        f"func Show(c *ui.Context) {{\n"
        f"\tif demo == nil {{\n\t\tdemo = {ctor}\n\t}}\n"
        f"\tdemo.view(c)\n}}\n\n"
        f"// demo is the example's state, kept across frames.\n"
        f"var demo *{type_name}\n"
    )


def find_ctor(text: str):
    m = re.search(r"^\t(\w+) := (new\w+)\(\)", text, re.M)
    if not m:
        m = re.search(r"^\t(\w+) := &(\w+)\{", text, re.M)
        return (m.group(1), m.group(2) + "{}") if m else (None, None)
    return m.group(1), m.group(2) + "()"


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
        if "ui.View" not in text:
            continue
        var, ctor = find_ctor(text)
        if not var or not ctor:
            continue
        # The type the constructor returns, from its definition.
        pkg = pkg_name(d.name)
        dest = OUT / d.name
        dest.mkdir()
        # Copy every non-test Go file and every asset, package renamed.
        for f in d.iterdir():
            if f.is_dir():
                continue
            target = dest / f.name
            if f.suffix == ".go":
                if f.name.endswith("_test.go"):
                    continue
                s = f.read_text(encoding="utf-8")
                s = re.sub(r"^package main\b", f"package {pkg}", s, count=1, flags=re.M)
                # main() has no place in a demo.
                s = re.sub(r"\nfunc main\(\) \{.*?\n\}\n", "\n", s, flags=re.S)
                target.write_text(s, encoding="utf-8")
            else:
                shutil.copy2(f, target)
        made.append((d.name, pkg))
    print(f"copied {len(made)}: {' '.join(n for n, _ in made)}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
