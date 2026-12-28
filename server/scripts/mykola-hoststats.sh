#!/usr/bin/env bash
# Publishes numbers only root can read, so the web app itself needs no root rights:
#   sda.temp   temperature of the /data disk, from SMART
#   wireguard  "endpoint handshake-unix-time rx-bytes tx-bytes" of the VPN peer, without keys

set -uo pipefail

OUT="${OUT:-/run/mykola-hoststats}"

publish() { # name, content; readers never see a half-written file
  [ -n "$2" ] || return 0
  printf '%s\n' "$2" > "$OUT/.$1.tmp" && chmod 640 "$OUT/.$1.tmp" && mv "$OUT/.$1.tmp" "$OUT/$1"
}

partition="$(findmnt -n -o SOURCE /data)"
if [ -n "$partition" ]; then
  disk="$(lsblk -n -d -o PKNAME "$partition")"
  # -A is one light request: frequent full dumps can hang the USB bridge.
  temperature="$(timeout 10 smartctl -A -d sat "/dev/$disk" | awk '($1 == 190 || $1 == 194) && $10 ~ /^[0-9]+$/ { print $10; exit }')"
  publish "$disk.temp" "$temperature"
fi

publish wireguard "$(timeout 5 wg show wg0 dump | awk 'NR == 2 { print $3, $5, $6, $7 }')"
