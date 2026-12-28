#!/usr/bin/env bash
set -euo pipefail

LOG_TAG="[ups-powercut]"
FLAG_FILE="/run/mykola-ups-powercut"

log() {
  echo "[$(date '+%F %T')] $LOG_TAG $*"
}

require() {
  command -v "$1" >/dev/null 2>&1 || {
    log "missing command: $1"
    exit 1
  }
}

require i2cget
require i2cset

if [[ ! -f "$FLAG_FILE" ]]; then
  log "skip: no flag file"
  exit 0
fi

I2C_BUS="${I2C_BUS:-1}"
UPS_ADDR="${UPS_ADDR:-0x2d}"

UPS_ID="$(i2cget -y "$I2C_BUS" "$UPS_ADDR" 0x00 b 2>/dev/null || true)"
if [[ -z "$UPS_ID" ]]; then
  log "cannot read UPS ID register"
  exit 1
fi

if [[ "${UPS_ID,,}" != "0x0a" ]]; then
  log "unexpected UPS ID: $UPS_ID"
fi

log "flag detected, preparing UPS power cut"

rm -f "$FLAG_FILE"

log "sending UPS power-cut command via reg 0x01 = 0x55"
i2cset -y "$I2C_BUS" "$UPS_ADDR" 0x01 0x55

sleep 2
log "command sent"
