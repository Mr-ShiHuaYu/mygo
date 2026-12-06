#!/usr/bin/env bash
# Run one package's tests inside the XP guest and print what they wrote.
#
#   ./xp-run.sh ui/markdown                  # the whole package
#   ./xp-run.sh ui/markdown TestCodeBlockTabs
#
# The guest runs the binary from its package directory, as go test does, and
# writes the output to the share.
#
# Two things about driving the guest are not obvious:
#
#   - The share is reached by its UNC path. A drive letter has to be mapped
#     in each session, and a reboot drops it.
#   - The command goes through cmd /c. ShellExecute, which Run uses, puts a
#     security warning in front of any script on a network path, and that
#     warning does not take the Enter key.
set -uo pipefail
cd "$(dirname "$0")"

pkg=${1:?usage: xp-run.sh <package> [test name]}
run=${2:-}
name=$(echo "$pkg" | tr '/' '_')
dir=${pkg//\//\\}
log="shared/test-results/${name}.log"
done_file="shared/test-results/${name}.done"

rm -f "$log" "$done_file"
{
  echo '@echo off'
  # pushd maps the share to a free drive letter, and everything after it
  # uses that drive: cmd cannot cd to a UNC path, and a redirect to one
  # fails without a word.
  echo 'pushd "%~dp0"'
  echo 'set HERE=%CD%'
  echo 'if exist "%HERE%zoneinfo.zip" set ZONEINFO=%HERE%zoneinfo.zip'
  echo 'if not exist "%HERE%test-results" mkdir "%HERE%test-results"'
  # Pass the engine's own debug switches through when the caller sets them.
  for v in XP_DEBUG_LINES; do
    if [ -n "${!v:-}" ]; then echo "set $v=${!v}"; fi
  done
  echo "cd /d \"%HERE%repo\\${dir}\""
  if [ -n "$run" ]; then
    # Double quotes: cmd would read a | in the pattern as a pipe.
    echo "\"%HERE%repo\\${dir}\\${name}.test.exe\" -test.run \"${run}\" -test.v > \"%HERE%test-results\\${name}.log\" 2>&1"
  else
    echo "\"%HERE%repo\\${dir}\\${name}.test.exe\" -test.v > \"%HERE%test-results\\${name}.log\" 2>&1"
  fi
  echo "echo done > \"%HERE%test-results\\${name}.done\""
  echo 'popd'
} > shared/r.bat
# cmd.exe reads a batch file line by line and expects CRLF.
sed -i 's/$/\r/' shared/r.bat

python3 vnc.py type 'cmd /c \\host.lan\Data\r.bat' >/dev/null || exit 1
sleep 3

for _ in $(seq 1 480); do
  [ -f "$done_file" ] && break
  sleep 5
done
if [ ! -f "$done_file" ]; then
  echo "no result after 40 minutes" >&2
  exit 1
fi
grep -E '^(--- FAIL|FAIL|ok |panic|PASS)' "$log" | tail -12
echo "failed: $(grep -c '^--- FAIL' "$log")"
