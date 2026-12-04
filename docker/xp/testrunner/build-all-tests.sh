#!/usr/bin/env bash
# Build every package with tests into a windows/386 test binary.
#
#	A test binary does not cd to its package the way `go test` does: run
#	it from the package directory inside a real copy of the tree, which
#	stage-repo.sh lays out.
#
# Usage: GOROOT=/path/to/go-legacy-winxp ./build-all-tests.sh [out-dir]
set -uo pipefail
cd "$(dirname "$0")/../../.."
# Everything below is relative to the repository, and the go.mod check keeps
# a wrong working directory from building somebody else's tree.
[ -f go.mod ] || { echo "$0: run from the repository root" >&2; exit 1; }

: "${GOROOT:?set GOROOT to the Windows XP aware Go toolchain}"
export GOTOOLCHAIN=local GOOS=windows GOARCH=386 CGO_ENABLED=0
OUT=${1:-/tmp/mygo-xp-tests}
mkdir -p "$OUT"
: > "$OUT/status.txt"

mod=$("$GOROOT/bin/go" list -m)
while IFS= read -r pkg; do
  # Only packages that have tests.
  if ! "$GOROOT/bin/go" list -f '{{if or .TestGoFiles .XTestGoFiles}}y{{end}}' "$pkg" | grep -q y; then
    continue
  fi
  rel=${pkg#"$mod"}
  rel=${rel#/}
  [ -z "$rel" ] && rel=.
  safe=$(echo "$rel" | tr '/' '_')
  [ "$rel" = "." ] && safe=root
  bin="$OUT/${safe}.test.exe"
  if "$GOROOT/bin/go" test -c -ldflags "-s -w" -o "$bin" "$pkg" >"$OUT/.build.log" 2>&1; then
    echo "OK $pkg" >> "$OUT/status.txt"
  else
    echo "FAIL $pkg" >> "$OUT/status.txt"
    { echo "=== $pkg ==="; cat "$OUT/.build.log"; } >> "$OUT/fail.txt"
  fi
done < <("$GOROOT/bin/go" list ./...)

rm -f "$OUT/.build.log"
echo "built: $(grep -c '^OK' "$OUT/status.txt")  failed: $(grep -c '^FAIL' "$OUT/status.txt")"
