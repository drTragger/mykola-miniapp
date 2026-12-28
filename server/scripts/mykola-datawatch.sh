#!/usr/bin/env bash
# Watches the external /data disk. If it drops off USB (dead mount, I/O errors) or is not mounted,
# stops dependent services, remounts the disk by UUID after a quick fsck, and starts services again.
set -uo pipefail

MNT="${MNT:-/data}"
UUID="5229dbaf-2b52-46bb-a903-f0a7a02306d7"
DEV="/dev/disk/by-uuid/$UUID"
SERVICES=(jellyfin qbittorrent sonarr radarr bazarr)
FAILS_NEEDED="${FAILS_NEEDED:-2}"
STATE="/run/mykola-datawatch.fails"
CONF="/etc/mykola-upswatch.conf"
DRY_RUN="${DRY_RUN:-0}"

exec 9>/run/mykola-datawatch.lock
flock -n 9 || exit 0

log() { echo "[datawatch] $*"; }

run() {
  if [ "$DRY_RUN" = "1" ]; then log "DRY-RUN: $*"; return 0; fi
  "$@"
}

# Push to the Mykola PWA. Never fails and never takes longer than 5 s.
PWA_HOOK_URL="${PWA_HOOK_URL:-http://127.0.0.1:8090/api/hooks/system}"
PWA_HEADER_FILE="${PWA_HEADER_FILE:-/etc/mykola-pwa.header}"

pwa_send() {
  [ -r "$PWA_HEADER_FILE" ] || return 0
  curl -sS -f -o /dev/null --max-time 5 -X POST "$PWA_HOOK_URL" -H "@$PWA_HEADER_FILE" \
    --data-urlencode "text=$1" || true
}

tg() {
  [ "$DRY_RUN" = "1" ] && { log "DRY-RUN telegram: $1"; return 0; }
  pwa_send "$1"
  ( # shellcheck disable=SC1090
    source "$CONF" 2>/dev/null || exit 0
    [ -z "${TELEGRAM_BOT_TOKEN:-}" ] && exit 0
    [ -z "${TELEGRAM_CHAT_ID:-}" ] && exit 0
    curl -sS -m 15 -X POST "https://api.telegram.org/bot${TELEGRAM_BOT_TOKEN}/sendMessage" \
      -d "chat_id=${TELEGRAM_CHAT_ID}" -d "parse_mode=Markdown" \
      --data-urlencode "text=$1" >/dev/null 2>&1 || true
  )
}

healthy() {
  mountpoint -q "$MNT" || return 1
  local src
  src="$(findmnt -no SOURCE "$MNT" 2>/dev/null)" || return 1
  [ -b "$src" ] || return 1                       # mounted device node vanished
  [ -e "$DEV" ] || return 1                       # disk not present by UUID
  [ "$(readlink -f "$DEV")" = "$(readlink -f "$src")" ] || return 1   # mounted a stale device
  timeout 10 ls "$MNT" >/dev/null 2>&1 || return 1  # I/O errors / hang
  return 0
}

recover() {
  if [ ! -e "$DEV" ]; then
    log "disk $UUID is not present, waiting"
    return 1
  fi

  log "recovering $MNT"
  tg "⚠️ *Диск /data відпав* — відновлюю (зупиняю сервіси, перевіряю, монтую)."

  run systemctl stop "${SERVICES[@]}"
  run umount "$MNT" 2>/dev/null || run umount -l "$MNT" 2>/dev/null || true
  sleep 2

  run e2fsck -p "$DEV"
  local rc=$?
  if (( rc >= 4 )); then
    log "e2fsck failed rc=$rc, not mounting"
    tg "⛔ */data*: fsck знайшов помилки (код $rc). Диск НЕ змонтовано, потрібне ручне втручання."
    return 1
  fi

  if ! run mount "$MNT"; then
    log "mount failed"
    tg "⛔ */data*: не вдалося змонтувати диск."
    return 1
  fi

  run systemctl start "${SERVICES[@]}"
  log "recovered"
  tg "✅ *Диск /data відновлено*, сервіси запущено."
  return 0
}

if healthy; then
  rm -f "$STATE"
  exit 0
fi

fails=$(( $(cat "$STATE" 2>/dev/null || echo 0) + 1 ))
echo "$fails" > "$STATE"
log "unhealthy ($fails/$FAILS_NEEDED)"

if (( fails >= FAILS_NEEDED )); then
  if recover; then rm -f "$STATE"; fi
fi
exit 0
