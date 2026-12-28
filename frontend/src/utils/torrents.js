// Everything the page knows about qBittorrent states, by group.
const GROUPS = {
  downloading: {
    states: ['downloading', 'forcedDL', 'metaDL', 'forcedMetaDL'],
    icon: 'pi-download',
    tone: 'border-sky-500/25 bg-sky-500/10 text-sky-200',
    summary: 'Активне завантаження',
    rank: 5
  },
  uploading: {
    states: ['uploading', 'forcedUP'],
    icon: 'pi-upload',
    tone: 'border-emerald-500/20 bg-emerald-500/10 text-emerald-200',
    summary: 'Активна роздача',
    rank: 3
  },
  seeding: {
    states: ['stalledUP'],
    icon: 'pi-share-alt',
    tone: 'border-indigo-500/25 bg-indigo-500/10 text-indigo-200',
    summary: 'Готовий до роздачі',
    rank: 2
  },
  // qBittorrent 5 renamed "paused" to "stopped".
  paused: {
    states: ['pausedDL', 'pausedUP', 'stoppedDL', 'stoppedUP'],
    icon: 'pi-pause-circle',
    tone: 'border-amber-500/20 bg-amber-500/10 text-amber-200',
    summary: 'На паузі',
    rank: 0
  },
  queued: {
    states: ['queuedDL', 'queuedUP', 'stalledDL'],
    icon: 'pi-clock',
    tone: 'border-white/10 bg-white/5 text-white/70',
    summary: 'Очікує',
    rank: 1
  },
  checking: {
    states: ['checkingDL', 'checkingUP', 'checkingResumeData', 'allocating', 'moving'],
    icon: 'pi-spin pi-spinner',
    tone: 'border-sky-400/20 bg-slate-400/10 text-slate-200',
    summary: 'Обробляється',
    rank: 1
  },
  error: {
    states: ['error', 'missingFiles'],
    icon: 'pi-exclamation-triangle',
    tone: 'border-red-500/20 bg-red-500/10 text-red-300',
    summary: 'Проблема',
    rank: 4
  }
}
const UNKNOWN = { icon: 'pi-circle', tone: GROUPS.queued.tone, summary: 'Невідомо', rank: 1 }

const LABELS = {
  downloading: 'Завантаження',
  forcedDL: 'Примусово',
  metaDL: 'Метадані',
  forcedMetaDL: 'Метадані',
  uploading: 'Роздача',
  forcedUP: 'Примусово',
  stalledUP: 'Очікує пірів',
  stalledDL: 'Очікує',
  pausedDL: 'Пауза',
  pausedUP: 'Пауза',
  stoppedDL: 'Пауза',
  stoppedUP: 'Пауза',
  queuedDL: 'У черзі',
  queuedUP: 'У черзі',
  checkingDL: 'Перевірка',
  checkingUP: 'Перевірка',
  checkingResumeData: 'Перевірка',
  allocating: 'Готує місце',
  moving: 'Переміщення',
  error: 'Помилка',
  missingFiles: 'Немає файлів'
}

const groupOf = (state) => Object.keys(GROUPS).find((name) => GROUPS[name].states.includes(state))

export function describeState(state) {
  const group = groupOf(state)
  return { group, label: LABELS[state] ?? state, ...(GROUPS[group] ?? UNKNOWN) }
}

const inGroups =
  (...names) =>
  (torrent) =>
    names.includes(groupOf(torrent.state))

export const FILTERS = [
  { value: 'all', label: 'Усі', match: () => true },
  { value: 'downloading', label: 'Качаються', match: inGroups('downloading') },
  { value: 'uploading', label: 'Роздаються', match: inGroups('uploading', 'seeding') },
  { value: 'paused', label: 'Пауза', match: inGroups('paused') },
  { value: 'queued', label: 'У черзі', match: inGroups('queued') },
  { value: 'checking', label: 'Перевірка', match: inGroups('checking') },
  { value: 'error', label: 'Проблемні', match: inGroups('error') },
  { value: 'completed', label: 'Готові', match: (torrent) => torrent.progress >= 1 }
]

// qBittorrent reports 100 days when it cannot tell.
const ETA_UNKNOWN = 8640000
export const knownEta = (eta) => (eta > 0 && eta < ETA_UNKNOWN ? eta : null)

const SPEED_LIMIT = 1e12 // more than any real speed, so the state always wins

export const SORTS = [
  {
    value: 'activity',
    label: 'Активність',
    key: (t) => describeState(t.state).rank * SPEED_LIMIT + t.dlSpeed + t.upSpeed
  },
  { value: 'name', label: 'Назва', key: (t) => t.name },
  { value: 'progress', label: 'Прогрес', key: (t) => t.progress },
  { value: 'addedOn', label: 'Дата додавання', key: (t) => t.addedOn },
  { value: 'size', label: 'Розмір', key: (t) => t.totalSize || t.size },
  { value: 'downloadSpeed', label: 'Швидкість ↓', key: (t) => t.dlSpeed },
  { value: 'uploadSpeed', label: 'Швидкість ↑', key: (t) => t.upSpeed },
  { value: 'eta', label: 'Залишилось', key: (t) => knownEta(t.eta) ?? Infinity },
  { value: 'ratio', label: 'Рейтинг', key: (t) => t.ratio },
  { value: 'seeds', label: 'Сіди', key: (t) => t.numSeeds }
]

export function selectTorrents(torrents, { search, filter, sort, direction }) {
  const term = search.trim().toLowerCase()
  const { match } = FILTERS.find((item) => item.value === filter)
  const { key } = SORTS.find((item) => item.value === sort)
  const sign = direction === 'asc' ? 1 : -1

  const compare = (a, b) => {
    const [x, y] = [key(a), key(b)]
    if (typeof x === 'string') return x.localeCompare(y, 'uk', { sensitivity: 'base' })
    return x === y ? 0 : x > y ? 1 : -1
  }
  const found = (torrent) =>
    !term ||
    [torrent.name, torrent.category, torrent.savePath].some((text) => text?.toLowerCase().includes(term))

  return torrents.filter((torrent) => match(torrent) && found(torrent)).sort((a, b) => sign * compare(a, b))
}
