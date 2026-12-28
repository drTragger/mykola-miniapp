const NO_DATA = '—'
const isNumber = (value) => typeof value === 'number' && Number.isFinite(value)

export function formatNumber(value, digits = 1, unit = '') {
  return isNumber(value) ? `${value.toFixed(digits)}${unit}` : NO_DATA
}

// Sensors report 0 when they cannot be read.
export function formatTemperature(value, digits = 1) {
  return value > 0 ? formatNumber(value, digits, '°C') : NO_DATA
}

export function formatBytes(bytes) {
  if (!isNumber(bytes) || bytes < 0) return NO_DATA
  const units = ['B', 'KiB', 'MiB', 'GiB', 'TiB', 'PiB']
  let value = bytes
  let unit = 0
  while (value >= 1024 && unit < units.length - 1) {
    value /= 1024
    unit++
  }
  const digits = unit === 0 ? 0 : value >= 10 ? 1 : 2
  return `${value.toFixed(digits)} ${units[unit]}`
}

export const formatSpeed = (bytes) => (isNumber(bytes) ? `${formatBytes(bytes)}/s` : NO_DATA)

export function formatDuration(seconds) {
  if (!isNumber(seconds) || seconds < 0) return NO_DATA
  const days = Math.floor(seconds / 86400)
  const hours = Math.floor((seconds % 86400) / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  return [days && `${days}д`, hours && `${hours}г`, `${minutes}хв`].filter(Boolean).join(' ')
}

const dateTime = new Intl.DateTimeFormat('uk', { dateStyle: 'short', timeStyle: 'short' })
const clock = new Intl.DateTimeFormat('uk', { timeStyle: 'medium' })

export const formatUnixTime = (seconds) => (seconds > 0 ? dateTime.format(seconds * 1000) : NO_DATA)
export const formatDateTime = (value) => (value ? dateTime.format(new Date(value)) : NO_DATA)
export const formatClock = (value) => (value ? clock.format(new Date(value)) : NO_DATA)

const hourMinute = new Intl.DateTimeFormat('uk', { hour: '2-digit', minute: '2-digit' })
export const formatHourMinute = (seconds) => hourMinute.format(seconds * 1000)
