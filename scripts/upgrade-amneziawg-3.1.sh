#!/usr/bin/env bash
# Explicit, disruptive migration from the older AmneziaWG kernel module to the
# 3.1 source embedded by this Stargate-ui build. Run only after installing the
# new Stargate-ui binary and during a maintenance window.
set -euo pipefail

EXPECTED_VERSION="3.1.20261113-02"
DKMS_VERSION="1.0.0"
SOURCE_DIR="/usr/src/stargate-ui-amneziawg"
DKMS_SOURCE_DIR="/usr/src/amneziawg-1.0.0"
UNIT="${STARGATE_UI_UNIT:-stargate-ui.service}"

if [[ "${EUID}" -ne 0 ]]; then
  echo "Run as root: sudo bash scripts/upgrade-amneziawg-3.1.sh" >&2
  exit 1
fi

if ! command -v systemctl >/dev/null 2>&1 || ! systemctl cat "$UNIT" >/dev/null 2>&1; then
  echo "Could not find $UNIT. Stop the Stargate-ui process manually before upgrading." >&2
  exit 1
fi

WAS_ACTIVE=0
if systemctl is-active --quiet "$UNIT"; then
  WAS_ACTIVE=1
fi

STAMP="$(date -u +%Y%m%dT%H%M%SZ)"
BACKUP="/root/stargate-awg-pre-3.1-$STAMP"
mkdir -p "$BACKUP"
if [[ -d "$SOURCE_DIR" ]]; then
  cp -a "$SOURCE_DIR" "$BACKUP/extracted-source"
fi
if [[ -d "$DKMS_SOURCE_DIR" ]]; then
  cp -a "$DKMS_SOURCE_DIR" "$BACKUP/dkms-source"
fi
if command -v dkms >/dev/null 2>&1; then
  dkms status >"$BACKUP/dkms-status.txt" 2>&1 || true
fi
if [[ -r /sys/module/amneziawg/version ]]; then
  cat /sys/module/amneziawg/version >"$BACKUP/loaded-version.txt"
fi

echo "Stopping $UNIT (all AmneziaWG tunnels will disconnect)..."
systemctl stop "$UNIT"

if command -v ip >/dev/null 2>&1; then
  while read -r iface; do
    [[ -n "$iface" ]] || continue
    ip link delete "$iface" || true
  done < <(ip -o link show | awk -F': ' '$2 ~ /^awg[0-9]+(@.*)?$/ {sub(/@.*/, "", $2); print $2}')
fi

if lsmod | grep -q '^amneziawg '; then
  if ! modprobe -r amneziawg; then
    echo "Could not unload amneziawg. No DKMS files were removed." >&2
    [[ "$WAS_ACTIVE" -eq 1 ]] && systemctl start "$UNIT" || true
    exit 1
  fi
fi

if lsmod | grep -q '^amneziawg '; then
  echo "The old amneziawg module is still in use. No DKMS files were removed." >&2
  [[ "$WAS_ACTIVE" -eq 1 ]] && systemctl start "$UNIT" || true
  exit 1
fi

if command -v dkms >/dev/null 2>&1; then
  dkms remove -m amneziawg -v "$DKMS_VERSION" --all || true
fi
rm -rf "$SOURCE_DIR"
rm -f /etc/modules-load.d/amneziawg.conf

echo "Old module removed. Starting Stargate-ui so the new embedded 3.1 source is built..."
if [[ "$WAS_ACTIVE" -eq 1 ]]; then
  systemctl start "$UNIT"
  sleep 3
  if [[ -r /sys/module/amneziawg/version ]]; then
    ACTUAL="$(tr -d '[:space:]' </sys/module/amneziawg/version)"
    echo "Loaded AmneziaWG module version: $ACTUAL"
    if [[ "$ACTUAL" != "$EXPECTED_VERSION" ]]; then
      echo "Expected $EXPECTED_VERSION; inspect: journalctl -u $UNIT -n 150 --no-pager" >&2
      exit 1
    fi
  else
    echo "AmneziaWG did not load. Other Stargate-ui protocols remain available."
    echo "Inspect: journalctl -u $UNIT -n 150 --no-pager"
    exit 1
  fi
else
  echo "$UNIT was not active before the migration; start it when ready."
fi

echo "Migration complete. Backup: $BACKUP"
echo "Existing inbounds retain their saved generation. Re-export profiles only for inbounds switched to 3.1."
