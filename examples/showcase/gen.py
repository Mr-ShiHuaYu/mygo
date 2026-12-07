#!/usr/bin/env python3
"""Copy the native UI examples' source into examples/showcase/docs, for the
showcase to embed and show.

Each example becomes one .txt, named after its directory, holding every .go
file of it that is not a test, its package line turned into a comment so the
files read as one listing.

    python examples/showcase/gen.py
"""
import pathlib
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]
EXAMPLES = ROOT / "examples"
OUT = pathlib.Path(__file__).resolve().parent / "docs"

# The examples this window runs: the native UI ones a Windows XP build can
# show. The four web page examples (hello, frameless, native, todo) and the
# four that mix in a WebView (embed-webview, liquid-glass, mobile, tabs) need
# WebView2, which XP does not have.
# rust-native binds a Rust library through package ffi, which Windows 386
# leaves out: syscall.SyscallN there returns only the low word of a 64-bit
# value, so the binding would hand back garbage. The window has no use for an
# example that can only say so.
SKIP = {
    "hello", "frameless", "native", "todo",
    "embed-webview", "liquid-glass", "mobile", "tabs",
    "showcase", "rust-native",
}

# A package clause, with anything after it on the line, as `package main`.
def strip_package(text: str) -> str:
    lines = text.replace("\r\n", "\n").replace("\r", "\n").split("\n")
    for i, line in enumerate(lines):
        if line.startswith("package "):
            lines[i] = "// " + line
            break
    return "\n".join(lines)


def main() -> int:
    if not EXAMPLES.is_dir():
        print(f"no examples at {EXAMPLES}", file=sys.stderr)
        return 1
    OUT.mkdir(parents=True, exist_ok=True)
    for old in OUT.glob("*.txt"):
        old.unlink()

    written = []
    for d in sorted(EXAMPLES.iterdir()):
        if not d.is_dir() or d.name in SKIP:
            continue
        mains = sorted(d.glob("*.go"))
        if not mains:
            continue
        parts = []
        for f in mains:
            if f.name.endswith("_test.go"):
                continue
            body = f.read_text(encoding="utf-8")
            parts.append(strip_package(body).rstrip())
        if not parts:
            continue
        listing = "\n\n".join(parts) + "\n"
        listing = listing.replace("\t", "    ")
        (OUT / f"{d.name}.txt").write_text(listing, encoding="utf-8", newline="\n")
        written.append(d.name)

    print(f"wrote {len(written)}: {' '.join(written)}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
