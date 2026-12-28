#!/usr/bin/env bash

set -euo pipefail

WARNING_TEMP=75
CRITICAL_TEMP=85

STATE_DIR="/var/tmp/cpu-temp-guard"
LAST_WARNING_FILE="$STATE_DIR/last_warning"
LAST_CRITICAL_FILE="$STATE_DIR/last_critical"

WARNING_COOLDOWN=1800
CRITICAL_COOLDOWN=1800

HOSTNAME="$(hostname)"

mkdir -p "$STATE_DIR" || true

# Alerts must never stop the script: with "set -e" a failed request would skip the shutdown.
# Push to the Mykola PWA. Never fails and never takes longer than 5 s.
PWA_HOOK_URL="${PWA_HOOK_URL:-http://127.0.0.1:8090/api/hooks/system}"
PWA_HEADER_FILE="${PWA_HEADER_FILE:-/etc/mykola-pwa.header}"

pwa_send() {
  [ -r "$PWA_HEADER_FILE" ] || return 0
  curl -sS -f -o /dev/null --max-time 5 -X POST "$PWA_HOOK_URL" -H "@$PWA_HEADER_FILE" \
    --data-urlencode "text=$1" || true
}

get_cpu_temp() {
  if command -v vcgencmd >/dev/null 2>&1; then
    vcgencmd measure_temp | sed -E "s/temp=([0-9.]+).*/\1/"
    return
  fi

  if [[ -f /sys/class/thermal/thermal_zone0/temp ]]; then
    awk '{printf "%.1f", $1/1000}' /sys/class/thermal/thermal_zone0/temp
    return
  fi

  echo "0"
}

should_send() {
  local file="$1"
  local cooldown="$2"
  local now
  now=$(date +%s)

  if [[ ! -f "$file" ]]; then
    return 0
  fi

  local last
  last=$(cat "$file" 2>/dev/null || echo 0)

  (( now - last >= cooldown ))
}

mark_sent() {
  local file="$1"
  date +%s > "$file" || true
}

TEMP="$(get_cpu_temp)"
TEMP_INT="${TEMP%.*}"

if (( TEMP_INT >= CRITICAL_TEMP )); then
  if should_send "$LAST_CRITICAL_FILE" "$CRITICAL_COOLDOWN"; then
    pwa_send "🚨 *${HOSTNAME}*: критична температура CPU: *${TEMP}°C*"
    mark_sent "$LAST_CRITICAL_FILE"
  fi

  pwa_send "🛑 *${HOSTNAME}*: виконую аварійне вимкнення через *${TEMP}°C*"
  /sbin/shutdown -h now

  exit 0
fi

if (( TEMP_INT >= WARNING_TEMP )); then
  if should_send "$LAST_WARNING_FILE" "$WARNING_COOLDOWN"; then
    pwa_send "⚠️ *${HOSTNAME}*: висока температура CPU: *${TEMP}°C*"
    mark_sent "$LAST_WARNING_FILE"
  fi
fi
