#!/usr/bin/env bash
# Build a MyGo native-UI app for Windows XP (32-bit).
#
# Usage:
#   ./build-xp.sh <package> <output.exe>
#   ./build-xp.sh ./examples/counter-native counter-xp.exe
#
# Requires the go-legacy-winxp toolchain (go1.27.4, XP-aware) in GOROOT_XP.
set -euo pipefail

if [[ $# -lt 2 ]]; then
  echo "usage: $0 <package> <output.exe>" >&2
  exit 1
fi

PKG="$1"
OUT="$2"

GOROOT_XP="${GOROOT_XP:-/path/to/go-legacy-winxp}"
if [[ ! -x "$GOROOT_XP/bin/go" ]]; then
  echo "set GOROOT_XP to your go-legacy-winxp toolchain (go1.27.4)" >&2
  exit 1
fi

# 386 builds automatically disable WebView2, D3D11 and DirectWrite;
# no build tags are required.
GOROOT="$GOROOT_XP" GOTOOLCHAIN=local \
  GOOS=windows GOARCH=386 CGO_ENABLED=0 \
  "$GOROOT_XP/bin/go" build -o "$OUT" "$PKG"

echo "built $OUT"
python3 "$(dirname "$0")/check-xp-pe.py" "$OUT"
