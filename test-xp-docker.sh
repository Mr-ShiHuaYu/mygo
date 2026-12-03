#!/usr/bin/env bash
# Run the mygo 386 smoke binary inside a real Windows XP guest (dockur/windows).
# The guest UI is at http://127.0.0.1:8006/ (noVNC).
#
# No /dev/kvm here -> TCG emulation (slow: first boot can take 30-90 min).
# Use XP_KVM=Y only on a machine with a healthy /dev/kvm.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
XP_DIR="$ROOT/docker/xp"
SHARED="$XP_DIR/shared"
RESULT="$SHARED/mygo-result.txt"
COMPOSE=(docker compose -f "$XP_DIR/docker-compose.yml")

if ! docker info >/dev/null 2>&1; then
  echo "docker is not available or not permitted for this user" >&2
  exit 1
fi

XP_KVM="${XP_KVM:-N}"
echo "accelerator XP_KVM=${XP_KVM} (guest UI: http://127.0.0.1:8006/)"

# Fetch the XP SP3 ISO if needed (verified by size + sha256).
# Primary source is bobpony (reachable from CN networks); archive.org is a
# fallback for environments where bobpony is blocked. curl -C - resumes.
ISO="$XP_DIR/iso/xp-sp3.iso"
if [[ ! -f "$ISO" ]]; then
  BOBPONY="https://dl.bobpony.com/windows/xp/professional/en_windows_xp_professional_with_service_pack_3_x86_cd_x14-80428.iso"
  ARCHIVE="https://archive.org/download/en_windows_xp_professional_with_service_pack_3_x86_cd_x14-80428/en_windows_xp_professional_with_service_pack_3_x86_cd_x14-80428.iso"
  EXP_SIZE=617756672
  EXP_SHA="62b6c91563bad6cd12a352aa018627c314cfc5162d8e9f8af0756a642e602a46"
  echo "fetching Windows XP SP3 ISO (~590MB) from ${XP_ISO_URL:-$BOBPONY} ..."
  SRC="${XP_ISO_URL:-$BOBPONY}"
  curl -fL --retry 20 --retry-delay 5 -C - -o "$ISO.partial" "$SRC" \
    || { echo "primary source failed, trying archive.org" >&2; curl -fL --retry 10 --retry-delay 10 -C - -o "$ISO.partial" "$ARCHIVE"; }
  ACT_SIZE="$(stat -c%s "$ISO.partial")"
  if [[ "$ACT_SIZE" -ne "$EXP_SIZE" ]]; then
    echo "ISO size mismatch: got $ACT_SIZE want $EXP_SIZE" >&2
    exit 1
  fi
  echo "$EXP_SHA  $ISO.partial" | sha256sum -c - || exit 1
  mv "$ISO.partial" "$ISO"
fi

# Pick a storage dir with enough free space (>=12G).
if [[ -n "${XP_STORAGE:-}" ]]; then
  STORAGE="$XP_STORAGE"
else
  STORAGE="$XP_DIR/storage"
fi
mkdir -p "$STORAGE"

# A disk image without windows.boot is a stale/failed install; wipe it.
if compgen -G "$STORAGE/data.*" >/dev/null || [[ -f "$STORAGE/windows.img" || -f "$STORAGE/windows.base" ]]; then
  if [[ ! -f "$STORAGE/windows.boot" ]]; then
    echo "wiping stale XP disk at $STORAGE (no windows.boot)"
    find "$STORAGE" -mindepth 1 -maxdepth 1 -exec rm -rf {} +
  fi
fi

rm -f "$RESULT" "$SHARED/mygo-smoke.out" "$SHARED/mygo-smoke.exit" "$SHARED/mygo-guest.log"
: > "$SHARED/.keep"

# First boot installs XP + runs install.bat; cached boot runs run.bat via Startup.
if [[ -f "$STORAGE/windows.boot" ]]; then
  TIMEOUT="${XP_TEST_TIMEOUT:-3600}"
else
  TIMEOUT="${XP_TEST_TIMEOUT:-14400}"
fi

echo "starting Windows XP container (web UI on http://127.0.0.1:8006/)"
XP_KVM="$XP_KVM" "${COMPOSE[@]}" up -d --build

cleanup() {
  local code="$1"
  if [[ "${XP_KEEP:-}" == "1" || "$code" -eq 0 ]]; then
    echo "leaving guest running, UI at http://127.0.0.1:8006/"
    return
  fi
  "${COMPOSE[@]}" down --remove-orphans >/dev/null 2>&1 || true
}
trap 'cleanup $?' EXIT

deadline=$((SECONDS + TIMEOUT))
echo "waiting up to ${TIMEOUT}s for PASS/FAIL in $RESULT"
while (( SECONDS < deadline )); do
  if [[ -f "$RESULT" ]]; then
    status="$(tr -d '[:space:]' < "$RESULT" || true)"
    case "$status" in
      PASS|FAIL)
        echo "guest reported: $status"
        echo "---- mygo-smoke.out ----"
        [[ -f "$SHARED/mygo-smoke.out" ]] && cat "$SHARED/mygo-smoke.out"
        echo "------------------------"
        echo "---- mygo-guest.log ----"
        [[ -f "$SHARED/mygo-guest.log" ]] && cat "$SHARED/mygo-guest.log"
        echo "------------------------"
        if [[ "$status" == "PASS" ]]; then
          echo "Windows XP mygo smoke test PASSED"
          exit 0
        fi
        echo "Windows XP mygo smoke test FAILED" >&2
        "${COMPOSE[@]}" logs --no-color | tail -n 80 >&2 || true
        exit 1
        ;;
    esac
  fi
  sleep 10
done

echo "timed out waiting for XP smoke result" >&2
"${COMPOSE[@]}" logs --no-color | tail -n 120 >&2 || true
exit 1
