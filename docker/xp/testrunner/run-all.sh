#!/usr/bin/env bash
# Prepare a full test run for the Windows XP guest: build every test binary,
# build the runner, and lay the tree out where the guest sees it.
#
# Usage: GOROOT=/path/to/go-legacy-winxp ./run-all.sh [--wait]
#
# The run itself starts inside the guest: launch Z:\runall.bat there (double
# click it, or Win+R and type the path). --wait polls the results directory
# until the summary is complete.
set -uo pipefail
cd "$(dirname "$0")/../../.."
# Everything below is relative to the repository, and the go.mod check keeps
# a wrong working directory from building somebody else's tree.
[ -f go.mod ] || { echo "$0: run from the repository root" >&2; exit 1; }

here=docker/xp/testrunner
results=docker/xp/shared/test-results
bins=${BINS:-/tmp/mygo-xp-tests}
wait=no

: "${GOROOT:?set GOROOT to the Windows XP aware Go toolchain}"
export GOTOOLCHAIN=local GOOS=windows GOARCH=386 CGO_ENABLED=0

for arg in "$@"; do
  case $arg in
    --wait) wait=yes ;;
    *) echo "unknown argument: $arg" >&2; exit 2 ;;
  esac
done

echo "== building the test binaries =="
bash "$here/build-all-tests.sh" "$bins" || exit 1

# stage-repo.sh copies the runner out of this directory, so build it here.
echo "== building the runner =="
"$GOROOT/bin/go" build -ldflags "-s -w" -o "$here/xp-testrunner.exe" ./docker/xp/testrunner || exit 1

echo "== staging the tree into the share =="
bash "$here/stage-repo.sh" "$bins" || exit 1

# A stale summary would be read as this run's.
rm -rf "$results"
mkdir -p "$results"

cat <<'EOF'

Ready. In the guest, run Z:\runall.bat (double click it, or Win+R and type
the path). Results land in docker/xp/shared/test-results/:
  summary.txt  one line per package, with the first failing test of each
  <pkg>.log    the whole output
EOF

[ "$wait" = yes ] || exit 0

echo "waiting for summary.txt (up to 4 hours) ..."
for _ in $(seq 1 1440); do
  if grep -qs "^TOTAL " "$results/summary.txt"; then
    echo
    grep -E "^FAIL|^TOTAL|^  - " "$results/summary.txt"
    exit 0
  fi
  sleep 10
done
echo "no summary after 4 hours" >&2
exit 1
