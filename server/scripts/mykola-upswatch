#!/usr/bin/env bash
set -euo pipefail

CONF="/etc/mykola-upswatch.conf"
[ -f "$CONF" ] && source "$CONF" || { echo "Config $CONF not found"; exit 1; }

require() { command -v "$1" >/dev/null 2>&1 || { echo "Missing $1"; exit 1; }; }
require i2cget
require curl
require awk

I2C_BUS="${I2C_BUS:-1}"
UPS_ADDR="${UPS_ADDR:-0x2d}"
SAMPLE_SEC="${SAMPLE_SEC:-15}"
LOW_PCT="${LOW_PCT:-15}"
CRIT_PCT="${CRIT_PCT:-7}"
LOW_HOLDOFF_SEC="${LOW_HOLDOFF_SEC:-120}"
SHUTDOWN_DELAY_SEC="${SHUTDOWN_DELAY_SEC:-60}"
ALERT_COOLDOWN_MIN="${ALERT_COOLDOWN_MIN:-30}"
MIN_VBUS_MV="${MIN_VBUS_MV:-5000}"
DISCHARGE_ITHRESH_MA="${DISCHARGE_ITHRESH_MA:-150}"
CELL_IMBALANCE_WARN_MV="${CELL_IMBALANCE_WARN_MV:-180}"
CELL_IMBALANCE_COOLDOWN_SEC="${CELL_IMBALANCE_COOLDOWN_SEC:-3600}"
# Per-cell protection: a weak cell can hit BMS cutoff while total BAT_PCT is still high.
CELL_LOW_MV="${CELL_LOW_MV:-3300}"
CELL_CRIT_MV="${CELL_CRIT_MV:-3200}"
CELL_CRIT_HOLD_SEC="${CELL_CRIT_HOLD_SEC:-30}"

LOG_TAG="[upswatch]"

log() {
  echo "[$(date '+%F %T')] $LOG_TAG $*"
}

# Push to the Mykola PWA. The header file (root only) holds "Authorization: Bearer <token>".
PWA_HOOK_URL="${PWA_HOOK_URL:-http://127.0.0.1:8090/api/hooks/ups}"
PWA_HEADER_FILE="${PWA_HEADER_FILE:-/etc/mykola-pwa.header}"

pwa_send() {
  [ -r "$PWA_HEADER_FILE" ] || return 0
  curl -sS -f -o /dev/null -X POST "$PWA_HOOK_URL" -H "@$PWA_HEADER_FILE" \
    --data-urlencode "text=$1" "${@:2}" || true
}

notify() {
  local text="$1"

  # "⛔" means poweroff follows: wait for the push, but never longer than 5 s.
  # Everything else goes in the background and retries while the app is starting.
  case "$text" in
    "⛔"*) pwa_send "$text" --max-time 5 ;;
    *) pwa_send "$text" --max-time 10 --retry 5 --retry-delay 5 --retry-connrefused & ;;
  esac
}

LAST_I2C_ALERT_TS=0
LAST_ALERT_TS=0
LAST_BALANCE_ALERT_TS=0
LAST_BALANCE_DELTA_MV=0

# Survives a restart of the service but not a reboot, so a restart repeats no alerts,
# while "power is back" still arrives when the host boots after an outage.
STATE_FILE="${STATE_FILE:-/run/mykola-upswatch.state}"

save_state() {
  echo "$VBUS_PRESENT $LAST_BALANCE_ALERT_TS $LAST_BALANCE_DELTA_MV" > "$STATE_FILE" || true
}

load_state() {
  local vbus ts delta
  read -r vbus ts delta 2>/dev/null < "$STATE_FILE" || return 0
  [[ "$vbus $ts $delta" =~ ^[01]\ [0-9]+\ [0-9]+$ ]] || return 0
  prev_vbus_present=$vbus
  LAST_BALANCE_ALERT_TS=$ts
  LAST_BALANCE_DELTA_MV=$delta
}

i2c_alert_ok() {
  local now
  now=$(date +%s)
  if (( now - LAST_I2C_ALERT_TS >= ALERT_COOLDOWN_MIN * 60 )); then
    LAST_I2C_ALERT_TS=$now
    return 0
  fi
  return 1
}

alert_ok() {
  local now
  now=$(date +%s)
  if (( now - LAST_ALERT_TS >= ALERT_COOLDOWN_MIN * 60 )); then
    LAST_ALERT_TS=$now
    return 0
  fi
  return 1
}

balance_alert_ok() {
  local now delta_mv
  now=$(date +%s)
  delta_mv="$1"

  local time_ok=0 delta_ok=0
  (( now - LAST_BALANCE_ALERT_TS >= CELL_IMBALANCE_COOLDOWN_SEC )) && time_ok=1
  if (( LAST_BALANCE_DELTA_MV == 0 )) || (( delta_mv - LAST_BALANCE_DELTA_MV >= 20 )); then
    delta_ok=1
  fi

  if (( time_ok == 1 && delta_ok == 1 )); then
    LAST_BALANCE_ALERT_TS=$now
    LAST_BALANCE_DELTA_MV=$delta_mv
    return 0
  fi
  return 1
}

i2c_read_byte() {
  local reg="$1"
  i2cget -y "$I2C_BUS" "$UPS_ADDR" "$reg" b
}

i2c_read_u16_le() {
  local reg_lo="$1"
  local reg_hi="$2"
  local lo hi
  lo=$(i2c_read_byte "$reg_lo")
  hi=$(i2c_read_byte "$reg_hi")
  lo=$((16#${lo#0x}))
  hi=$((16#${hi#0x}))
  echo $(( (hi << 8) | lo ))
}

i2c_read_s16_le() {
  local reg_lo="$1"
  local reg_hi="$2"
  local v
  v=$(i2c_read_u16_le "$reg_lo" "$reg_hi")
  if (( v >= 32768 )); then
    echo $((v - 65536))
  else
    echo "$v"
  fi
}

fmt_minutes() {
  local mins="$1"
  awk -v m="$mins" '
    BEGIN{
      if (m <= 0 || m >= 65535) { print "—"; exit }
      d=int(m/1440)
      h=int((m%1440)/60)
      mm=int(m%60)
      if (d > 0) printf("%d д %d год %d хв", d, h, mm);
      else if (h > 0) printf("%d год %d хв", h, mm);
      else printf("%d хв", mm);
    }'
}

charge_phase_text() {
  local phase="$1"
  case "$phase" in
    0) echo "standby" ;;
    1) echo "trickle charge" ;;
    2) echo "constant current" ;;
    3) echo "constant voltage" ;;
    4) echo "charging pending" ;;
    5) echo "full state" ;;
    6) echo "charge timeout" ;;
    *) echo "unknown" ;;
  esac
}

read_metrics() {
  UPS_ID=$(i2c_read_byte 0x00)
  COMM_REG=$(i2c_read_byte 0x03)
  CHG_REG=$(i2c_read_byte 0x02)

  VBUS_MV=$(i2c_read_u16_le 0x10 0x11)
  VBUS_MA=$(i2c_read_u16_le 0x12 0x13)
  VBUS_MW=$(i2c_read_u16_le 0x14 0x15)

  BAT_MV=$(i2c_read_u16_le 0x20 0x21)
  BAT_MA=$(i2c_read_s16_le 0x22 0x23)
  BAT_PCT=$(i2c_read_u16_le 0x24 0x25)
  REMAIN_MAH=$(i2c_read_u16_le 0x26 0x27)
  REMAIN_DISCH_MIN=$(i2c_read_u16_le 0x28 0x29)
  REMAIN_CHARGE_MIN=$(i2c_read_u16_le 0x2a 0x2b)
  FULL_MAH=$(i2c_read_u16_le 0x2c 0x2d)

  CELL1_MV=$(i2c_read_u16_le 0x30 0x31)
  CELL2_MV=$(i2c_read_u16_le 0x32 0x33)
  CELL3_MV=$(i2c_read_u16_le 0x34 0x35)
  CELL4_MV=$(i2c_read_u16_le 0x36 0x37)

  VBUS_V=$(awk -v x="$VBUS_MV" 'BEGIN{printf "%.3f", x/1000}')
  VBUS_A=$(awk -v x="$VBUS_MA" 'BEGIN{printf "%.3f", x/1000}')
  VBUS_W=$(awk -v x="$VBUS_MW" 'BEGIN{printf "%.3f", x/1000}')
  BAT_V=$(awk -v x="$BAT_MV" 'BEGIN{printf "%.3f", x/1000}')
  BAT_A=$(awk -v x="$BAT_MA" 'BEGIN{printf "%.3f", x/1000}')

  CHG_VAL=$((16#${CHG_REG#0x}))
  COMM_VAL=$((16#${COMM_REG#0x}))
  UPS_ID_VAL=$((16#${UPS_ID#0x}))

  CHARGING=$(( (CHG_VAL >> 7) & 1 ))
  FAST_CHARGING=$(( (CHG_VAL >> 6) & 1 ))
  VBUS_FROM_REG=$(( (CHG_VAL >> 5) & 1 ))
  CHG_PHASE=$(( CHG_VAL & 0x07 ))

  BQ4050_OK=$(( COMM_VAL & 0x01 ))
  IP2368_OK=$(( (COMM_VAL >> 1) & 0x01 ))

  VBUS_PRESENT=0
  if (( VBUS_MV >= MIN_VBUS_MV || VBUS_FROM_REG == 1 )); then
    VBUS_PRESENT=1
  fi

  DISCHARGING=0
  if (( BAT_MA <= -DISCHARGE_ITHRESH_MA )); then
    DISCHARGING=1
  fi

  # Real power loss: battery discharging AND no external power. With VBUS present the
  # battery may briefly feed the load at full charge; that is not an outage.
  ON_BATTERY=0
  if (( DISCHARGING == 1 && VBUS_PRESENT == 0 )); then
    ON_BATTERY=1
  fi

  CHARGE_PHASE_TEXT="$(charge_phase_text "$CHG_PHASE")"

  CELL_MIN_MV="$CELL1_MV"
  CELL_MAX_MV="$CELL1_MV"
  for cell in "$CELL2_MV" "$CELL3_MV" "$CELL4_MV"; do
    if (( cell < CELL_MIN_MV )); then CELL_MIN_MV="$cell"; fi
    if (( cell > CELL_MAX_MV )); then CELL_MAX_MV="$cell"; fi
  done
  CELL_DELTA_MV=$((CELL_MAX_MV - CELL_MIN_MV))
}

prev_on_battery=0
prev_vbus_present=0
low_since=0
cell_crit_since=0
LAST_CELL_LOW_TS=0
LAST_LOW_SENT_FOR=-1
[ -r "$STATE_FILE" ] && load_state

log "started (bus=$I2C_BUS addr=$UPS_ADDR)"

while :; do
  if ! read_metrics; then
    log "UPS not responding (I2C error)"
    if i2c_alert_ok; then
      notify "⚠️ *UPS не відповідає по I2C*. Можливо завис контролер."
    fi
    sleep "$SAMPLE_SEC"
    continue
  fi

  now=$(date +%s)

  if (( UPS_ID_VAL != 10 )); then
    log "unexpected UPS id=$UPS_ID"
  fi

  if (( CELL_DELTA_MV >= CELL_IMBALANCE_WARN_MV )); then
    if balance_alert_ok "$CELL_DELTA_MV"; then
      notify "⚠️ *UPS battery imbalance*: Δ=${CELL_DELTA_MV} mV."
      log "cell imbalance alert delta=${CELL_DELTA_MV}mV"
    fi
  fi

  if (( ON_BATTERY == 1 && prev_on_battery == 0 )); then
    notify "🔋 *Перехід на батарею*: ${BAT_PCT}% • $(fmt_minutes "$REMAIN_DISCH_MIN")"
    log "transition to battery pct=${BAT_PCT}"
  fi

  if (( VBUS_PRESENT == 1 && prev_vbus_present == 0 )); then
    notify "✅ *Зовнішнє живлення повернулося*: ${BAT_PCT}%"
    log "external power restored pct=${BAT_PCT}"
    low_since=0
    LAST_LOW_SENT_FOR=-1
  fi

  if (( DISCHARGING == 1 && BAT_PCT <= LOW_PCT )); then
    if (( low_since == 0 )); then
      low_since=$now
    fi

    hold=$((now - low_since))
    if (( hold >= LOW_HOLDOFF_SEC )); then
      if (( LAST_LOW_SENT_FOR != BAT_PCT )) && alert_ok; then
        notify "⚠️ *Низький заряд UPS*: ${BAT_PCT}% • $(fmt_minutes "$REMAIN_DISCH_MIN")"
        log "low alert pct=${BAT_PCT} hold=${hold}s"
        LAST_LOW_SENT_FOR=$BAT_PCT
      fi
    fi
  else
    low_since=0
    LAST_LOW_SENT_FOR=-1
  fi

  # Weakest cell too low while discharging -> clean shutdown before BMS cuts power.
  # CELL_MIN_MV >= 1000 ignores bogus zero/garbage I2C reads.
  if (( DISCHARGING == 1 && CELL_MIN_MV >= 1000 && CELL_MIN_MV <= CELL_CRIT_MV )); then
    if (( cell_crit_since == 0 )); then
      cell_crit_since=$now
    fi
    if (( now - cell_crit_since >= CELL_CRIT_HOLD_SEC )); then
      notify "⛔ *Критична комірка UPS*: ${CELL_MIN_MV} мВ (заряд ${BAT_PCT}%, Δ=${CELL_DELTA_MV} мВ) → вимикаю"
      log "cell critical min=${CELL_MIN_MV}mV pct=${BAT_PCT} delta=${CELL_DELTA_MV}mV; creating UPS power-cut flag and powering off"
      touch /run/mykola-ups-powercut
      /bin/systemctl poweroff
      exit 0
    fi
  else
    cell_crit_since=0
  fi

  if (( DISCHARGING == 1 && CELL_MIN_MV >= 1000 && CELL_MIN_MV <= CELL_LOW_MV )); then
    if (( now - LAST_CELL_LOW_TS >= ALERT_COOLDOWN_MIN * 60 )); then
      LAST_CELL_LOW_TS=$now
      notify "⚠️ *Низька напруга комірки UPS*: ${CELL_MIN_MV} мВ (заряд ${BAT_PCT}%, Δ=${CELL_DELTA_MV} мВ)"
      log "cell low alert min=${CELL_MIN_MV}mV pct=${BAT_PCT}"
    fi
  fi

  if (( DISCHARGING == 1 && BAT_PCT <= CRIT_PCT )); then
    notify "⛔ *Критичний заряд*: ${BAT_PCT}% → вимикаю"
    log "creating UPS power-cut flag and powering off"
    touch /run/mykola-ups-powercut
    /bin/systemctl poweroff
    exit 0
  fi

  prev_on_battery="$ON_BATTERY"
  prev_vbus_present="$VBUS_PRESENT"
  save_state
  sleep "$SAMPLE_SEC"
done
