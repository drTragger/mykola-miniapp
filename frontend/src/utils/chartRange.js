const STEPS = [1, 2, 5, 10, 20, 50, 100, 200, 500, 1000]

// Picks axis limits a little wider than the data, on round numbers.
export function chartRange(values, { padding, floor = -Infinity, ceiling = Infinity, fallback }) {
  const known = values.filter(Number.isFinite)
  if (!known.length) return fallback

  const low = Math.min(...known)
  const high = Math.max(...known)
  const margin = Math.max(padding, (high - low) * 0.25)
  const span = high - low + 2 * margin
  const stepSize = STEPS.find((step) => span / step <= 6) ?? span / 5
  return {
    min: Math.max(floor, Math.floor((low - margin) / stepSize) * stepSize),
    max: Math.min(ceiling, Math.ceil((high + margin) / stepSize) * stepSize),
    stepSize
  }
}
