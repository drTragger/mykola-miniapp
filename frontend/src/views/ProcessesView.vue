<script setup>
import { computed, onBeforeUnmount, reactive, ref, watch } from 'vue'
import { fetchProcesses, sendProcessAction } from '../api/processes'
import ErrorBox from '../components/ErrorBox.vue'
import StatTile from '../components/StatTile.vue'
import { usePolling } from '../composables/usePolling'
import { confirmAction } from '../telegram'
import { formatBytes, formatDuration, formatNumber } from '../utils/formatters'

const PAGE_SIZE = 25
const SORTS = [
  { value: 'cpu', label: 'CPU', dir: 'desc' },
  { value: 'memory', label: 'Памʼять', dir: 'desc' },
  { value: 'uptime', label: 'Аптайм', dir: 'desc' },
  { value: 'name', label: 'Імʼя', dir: 'asc' },
  { value: 'pid', label: 'PID', dir: 'asc' }
]
const NEUTRAL = 'border-white/10 bg-white/5 text-white/70'
const STATUSES = {
  running: { label: 'Працює', tone: 'border-green-500/20 bg-green-500/10 text-green-300' },
  sleep: { label: 'Сон', tone: NEUTRAL },
  idle: { label: 'Простоює', tone: NEUTRAL },
  blocked: { label: 'Чекає диск', tone: 'border-orange-500/20 bg-orange-500/10 text-orange-300' },
  stop: { label: 'Призупинений', tone: 'border-yellow-500/20 bg-yellow-500/10 text-yellow-300' },
  zombie: { label: 'Зомбі', tone: 'border-red-500/20 bg-red-500/10 text-red-300' }
}
const ACTIONS = {
  stop: { label: 'Призупинити', tone: 'border-yellow-500/20 bg-yellow-500/10 text-yellow-200' },
  cont: { label: 'Продовжити', tone: 'border-green-500/20 bg-green-500/10 text-green-200' },
  term: { label: 'Завершити', tone: 'border-orange-500/20 bg-orange-500/10 text-orange-200' },
  kill: { label: 'Зупинити примусово', tone: 'border-red-500/20 bg-red-500/10 text-red-200' }
}

const search = ref('')
const query = reactive({ search: '', sort: 'cpu', dir: 'desc', offset: 0 })
const items = ref(null)
const total = ref(0)
const error = ref('')
const busyPid = ref(null)

const page = computed(() => query.offset / PAGE_SIZE + 1)
const pages = computed(() => Math.max(1, Math.ceil(total.value / PAGE_SIZE)))

// Answers can come out of order; only the latest request counts.
let latest = 0
async function load() {
  const request = ++latest
  try {
    const answer = await fetchProcesses({ ...query, limit: PAGE_SIZE })
    if (request !== latest) return
    items.value = answer.items ?? []
    total.value = answer.total
    error.value = ''
  } catch (err) {
    if (request !== latest) return
    console.error(err)
    error.value = err.message
  }
}

usePolling(load, 10000)
defineExpose({ refresh: load })
watch(query, load)

let searchTimer
watch(search, (value) => {
  clearTimeout(searchTimer)
  searchTimer = setTimeout(() => Object.assign(query, { search: value.trim(), offset: 0 }), 400)
})
onBeforeUnmount(() => clearTimeout(searchTimer))

function sortBy({ value, dir }) {
  if (query.sort === value) dir = query.dir === 'desc' ? 'asc' : 'desc'
  Object.assign(query, { sort: value, dir, offset: 0 })
}

function turnPage(step) {
  query.offset += step * PAGE_SIZE
  window.scrollTo(0, 0)
}

const status = (item) => STATUSES[item.status] ?? { label: item.status || '—', tone: NEUTRAL }
const actionsFor = (item) => [item.status === 'stop' ? 'cont' : 'stop', 'term', 'kill']

async function run(item, action) {
  if (!(await confirmAction(`${ACTIONS[action].label} «${item.name}» (PID ${item.pid})?`))) return
  busyPid.value = item.pid
  try {
    await sendProcessAction(item.pid, action)
    await load()
  } catch (err) {
    console.error(err)
    window.alert(err.message)
  } finally {
    busyPid.value = null
  }
}
</script>

<template>
  <section class="space-y-3">
    <div class="card space-y-3 p-4">
      <h2 class="text-lg font-semibold">
        Процеси <span v-if="items" class="text-sm font-normal text-white/50">{{ total }}</span>
      </h2>
      <input
        v-model="search"
        type="search"
        enterkeyhint="search"
        placeholder="Імʼя, команда, користувач..."
        aria-label="Пошук процесів"
        class="tile w-full px-4 py-3 text-sm text-white outline-none placeholder:text-white/40"
        @keydown.enter="$event.target.blur()"
      />
      <div class="flex flex-wrap gap-2">
        <button
          v-for="option in SORTS"
          :key="option.value"
          type="button"
          class="rounded-full border px-3 py-2 text-xs transition"
          :class="
            query.sort === option.value
              ? 'border-primary/30 bg-primary/15 text-primary'
              : 'border-white/10 bg-white/5 text-white/70'
          "
          :aria-pressed="query.sort === option.value"
          @click="sortBy(option)"
        >
          {{ option.label }}
          <span v-if="query.sort === option.value">{{ query.dir === 'desc' ? '↓' : '↑' }}</span>
        </button>
      </div>
    </div>

    <ErrorBox :message="error" />
    <div v-if="!items && !error" class="card animate-pulse p-4 text-sm text-white/60">
      Завантаження процесів...
    </div>
    <div v-else-if="items && !items.length" class="card p-4 text-sm text-white/60">Нічого не знайдено</div>

    <template v-else-if="items">
      <article v-for="item in items" :key="item.pid" class="card p-4">
        <div class="flex flex-wrap items-center gap-2 text-xs">
          <h3 class="text-base font-semibold text-white [overflow-wrap:anywhere]">
            {{ item.name || 'Без імені' }}
          </h3>
          <span class="rounded-full border px-2 py-1" :class="NEUTRAL">PID {{ item.pid }}</span>
          <span class="rounded-full border px-2 py-1" :class="status(item).tone">{{
            status(item).label
          }}</span>
          <span v-if="item.isCritical" class="rounded-full border px-2 py-1" :class="STATUSES.stop.tone"
            >Системний</span
          >
          <span
            v-if="item.serviceName"
            class="rounded-full border border-cyan-500/20 bg-cyan-500/10 px-2 py-1 text-cyan-300"
            >{{ item.serviceName }}</span
          >
        </div>
        <div class="mt-2 line-clamp-2 text-sm text-white/50 [overflow-wrap:anywhere]">
          {{ item.cmdline || item.executable || '—' }}
        </div>

        <div class="mt-3 grid grid-cols-2 gap-2 lg:grid-cols-4">
          <StatTile label="CPU" :value="formatNumber(item.cpuPercent, 1, '%')" />
          <StatTile
            label="Памʼять"
            :value="formatNumber(item.memoryPercent, 1, '%')"
            :note="formatBytes(item.rssBytes)"
          />
          <StatTile label="Користувач" :value="item.user || '—'" :note="`Потоків: ${item.threads}`" />
          <StatTile label="Аптайм" :value="formatDuration(item.uptimeSec)" />
        </div>

        <div v-if="!item.isCritical" class="mt-3 flex flex-wrap gap-2">
          <button
            v-for="action in actionsFor(item)"
            :key="action"
            type="button"
            class="rounded-xl border px-3 py-2.5 text-xs disabled:opacity-50"
            :class="ACTIONS[action].tone"
            :disabled="busyPid === item.pid"
            @click="run(item, action)"
          >
            {{ ACTIONS[action].label }}
          </button>
        </div>
      </article>

      <div class="card flex items-center justify-between gap-3 p-4 text-sm">
        <span class="text-white/60">Сторінка {{ page }} / {{ pages }}</span>
        <div class="flex gap-2">
          <button
            type="button"
            class="tile px-3 py-2.5 disabled:opacity-40"
            :disabled="page <= 1"
            @click="turnPage(-1)"
          >
            Назад
          </button>
          <button
            type="button"
            class="tile px-3 py-2.5 disabled:opacity-40"
            :disabled="page >= pages"
            @click="turnPage(1)"
          >
            Далі
          </button>
        </div>
      </div>
    </template>
  </section>
</template>
