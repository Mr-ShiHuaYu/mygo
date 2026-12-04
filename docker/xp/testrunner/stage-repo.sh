#!/usr/bin/env bash
# Lay a copy of the source tree into the SMB share, with each test binary
# sitting in its own package directory.
#
# A test binary does not cd to its package the way `go test` does, so a
# test that opens testdata/ or walks up to go.mod only resolves when the
# working directory is the real package directory inside a real tree.
#
# Usage: GOROOT=... ./stage-repo.sh <bin-dir> [share-repo-dir]
set -uo pipefail
cd "$(dirname "$0")/../../.."
# Everything below is relative to the repository, and the go.mod check keeps
# a wrong working directory from building somebody else's tree.
[ -f go.mod ] || { echo "$0: run from the repository root" >&2; exit 1; }

BINS=${1:?usage: stage-repo.sh <bin-dir> [share-repo-dir]}
OUT=${2:-docker/xp/shared/repo}
mod=$("$GOROOT/bin/go" list -m)

rm -rf "$OUT"
mkdir -p "$OUT"
tar -cf - --exclude=./.git --exclude=./docker --exclude='*.exe' --exclude=node_modules . |
  tar -xf - -C "$OUT"

n=0
while read -r status pkg; do
  [ "$status" = OK ] || continue
  rel=${pkg#"$mod"}
  rel=${rel#/}
  [ -z "$rel" ] && rel=.
  safe=$(echo "$rel" | tr '/' '_')
  [ "$rel" = "." ] && safe=root
  bin="$BINS/${safe}.test.exe"
  if [ -d "$OUT/$rel" ] && [ -f "$bin" ]; then
    cp "$bin" "$OUT/$rel/"
    n=$((n+1))
  fi
done < "$BINS/status.txt"

# The runner goes at the tree's root: it walks the tree and runs each
# binary in place.
cp "$(dirname "$0")/xp-testrunner.exe" "$OUT/" 2>/dev/null || true
echo "binaries: $n  size: $(du -sh "$OUT" | cut -f1)"
