import { describe, expect, it } from 'vitest'
import { chartRange } from '../src/utils/chartRange'
import {
  formatBytes,
  formatDuration,
  formatNumber,
  formatSpeed,
  formatTemperature
} from '../src/utils/formatters'
import { describeState, FILTERS, knownEta, selectTorrents } from '../src/utils/torrents'

describe('formatters', () => {
  it('formats sizes', () => {
    expect(formatBytes(0)).toBe('0 B')
    expect(formatBytes(1536)).toBe('1.50 KiB')
    expect(formatBytes(642 * 1024 ** 3)).toBe('642.0 GiB')
    expect(formatSpeed(2048)).toBe('2.00 KiB/s')
  })

  it('shows a dash for missing values', () => {
    for (const text of [
      formatBytes(undefined),
      formatSpeed(null),
      formatNumber(NaN),
      formatDuration(null),
      formatTemperature(0)
    ]) {
      expect(text).toBe('—')
    }
  })

  it('formats durations', () => {
    expect(formatDuration(59)).toBe('0хв')
    expect(formatDuration(3700)).toBe('1г 1хв')
    expect(formatDuration(90061)).toBe('1д 1г 1хв')
  })
})

describe('chartRange', () => {
  const options = { padding: 3, floor: 0, ceiling: 100, fallback: { min: 0, max: 100 } }

  it('stays inside the limits and contains the data', () => {
    const { min, max, stepSize } = chartRange([98, 100, 99], options)
    expect(min).toBeLessThan(98)
    expect(max).toBe(100)
    expect((max - min) / stepSize).toBeLessThanOrEqual(7)
  })

  it('falls back without data and ignores gaps', () => {
    expect(chartRange([null, undefined], options)).toEqual(options.fallback)
    expect(chartRange([null, 50], options).min).toBeGreaterThan(40)
  })
})

describe('torrents', () => {
  const torrent = (name, state, extra = {}) => ({
    name,
    state,
    category: 'films',
    savePath: '/data',
    progress: 0.5,
    dlSpeed: 0,
    upSpeed: 0,
    eta: 0,
    ...extra
  })
  const list = [
    torrent('paused', 'stoppedUP', { progress: 1 }),
    torrent('fast upload', 'uploading', { upSpeed: 9e9, progress: 1 }),
    torrent('downloading', 'downloading', { dlSpeed: 1, eta: 60 }),
    torrent('broken', 'missingFiles', { eta: 8640000 })
  ]
  const names = (query) =>
    selectTorrents(list, { search: '', filter: 'all', sort: 'activity', direction: 'desc', ...query }).map(
      (item) => item.name
    )

  it('knows the pause states of qBittorrent 4 and 5', () => {
    expect(describeState('pausedDL').group).toBe('paused')
    expect(describeState('stoppedDL').group).toBe('paused')
    expect(describeState('something new')).toMatchObject({ group: undefined, label: 'something new' })
  })

  it('sorts by activity: state first, then speed', () => {
    expect(names()).toEqual(['downloading', 'broken', 'fast upload', 'paused'])
  })

  it('filters, searches and sorts by name', () => {
    expect(names({ filter: 'completed', sort: 'name', direction: 'asc' })).toEqual(['fast upload', 'paused'])
    expect(names({ search: ' BROK ' })).toEqual(['broken'])
    for (const { value } of FILTERS) expect(() => names({ filter: value })).not.toThrow()
  })

  it('puts an unknown remaining time last', () => {
    expect(knownEta(8640000)).toBeNull()
    expect(names({ sort: 'eta', direction: 'asc' })[0]).toBe('downloading')
  })
})
