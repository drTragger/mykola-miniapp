<script setup>
import Button from 'primevue/button'
import InputText from 'primevue/inputtext'
import Menu from 'primevue/menu'
import { computed, reactive, ref, shallowRef, useTemplateRef } from 'vue'
import { deleteTorrents, fetchTorrents, pauseTorrents, resumeTorrents } from '../api/qbittorrent'
import ErrorBox from '../components/ErrorBox.vue'
import DeleteTorrentsDialog from '../components/torrents/DeleteTorrentsDialog.vue'
import TorrentCard from '../components/torrents/TorrentCard.vue'
import { useResource } from '../composables/useResource'
import { describeState, FILTERS, selectTorrents, SORTS } from '../utils/torrents'

const { data: torrents, error: loadError, refresh } = useResource(fetchTorrents, 10000)
defineExpose({ refresh })

const query = reactive({ search: '', filter: 'all', sort: 'activity', direction: 'desc' })
const visible = computed(() => selectTorrents(torrents.value ?? [], query))

const counts = computed(() => {
  const count = (filter) =>
    (torrents.value ?? []).filter(FILTERS.find((f) => f.value === filter).match).length
  return { all: count('all'), active: count('downloading') + count('uploading'), paused: count('paused') }
})

const selectedHashes = ref(new Set())
// Only what is on screen: an action must not touch torrents hidden by the filter.
const selected = computed(() => visible.value.filter((torrent) => selectedHashes.value.has(torrent.hash)))

function select(hash, on) {
  if (on) selectedHashes.value.add(hash)
  else selectedHashes.value.delete(hash)
}

const busy = ref(false)
const actionError = ref('')

async function run(action, list, ...args) {
  busy.value = true
  actionError.value = ''
  try {
    await action(
      list.map((torrent) => torrent.hash),
      ...args
    )
    list.forEach((torrent) => select(torrent.hash, false))
    await refresh()
    return true
  } catch (err) {
    console.error(err)
    actionError.value = err.message
    return false
  } finally {
    busy.value = false
  }
}

const deleting = shallowRef([])

function askDelete(list) {
  actionError.value = ''
  deleting.value = list
}

async function confirmDelete(withFiles) {
  if (await run(deleteTorrents, deleting.value, withFiles)) deleting.value = []
}

const menu = useTemplateRef('menu')
const menuTorrent = shallowRef(null)

const menuItems = computed(() => {
  const torrent = menuTorrent.value
  if (!torrent) return []
  const paused = describeState(torrent.state).group === 'paused'
  return [
    paused
      ? { label: 'Продовжити', icon: 'pi pi-play', command: () => run(resumeTorrents, [torrent]) }
      : { label: 'Пауза', icon: 'pi pi-pause', command: () => run(pauseTorrents, [torrent]) },
    { label: 'Видалити', icon: 'pi pi-trash', command: () => askDelete([torrent]) }
  ]
})

function openMenu(event, torrent) {
  menuTorrent.value = torrent
  menu.value.toggle(event)
}
</script>

<template>
  <section class="space-y-3">
    <div class="card space-y-3 p-4">
      <div class="grid grid-cols-3 gap-2">
        <div class="tile px-3 py-2">
          <div class="text-[10px] uppercase tracking-wide text-white/50">Усі</div>
          <div class="mt-1 text-lg font-semibold text-white">{{ counts.all }}</div>
        </div>
        <div class="rounded-xl border border-emerald-500/15 bg-emerald-500/10 px-3 py-2 text-emerald-200">
          <div class="text-[10px] uppercase tracking-wide opacity-70">Активні</div>
          <div class="mt-1 text-lg font-semibold">{{ counts.active }}</div>
        </div>
        <div class="rounded-xl border border-amber-500/15 bg-amber-500/10 px-3 py-2 text-amber-200">
          <div class="text-[10px] uppercase tracking-wide opacity-70">Пауза</div>
          <div class="mt-1 text-lg font-semibold">{{ counts.paused }}</div>
        </div>
      </div>

      <InputText
        v-model="query.search"
        type="search"
        enterkeyhint="search"
        placeholder="Пошук торентів"
        aria-label="Пошук торентів"
        fluid
        @keydown.enter="$event.target.blur()"
      />

      <div class="no-scrollbar flex gap-2 overflow-x-auto pb-1">
        <button
          v-for="option in FILTERS"
          :key="option.value"
          type="button"
          class="shrink-0 rounded-full border px-3 py-1.5 text-xs transition"
          :class="
            query.filter === option.value
              ? 'border-sky-400/30 bg-sky-400/15 text-sky-200'
              : 'border-white/10 bg-white/5 text-white/70'
          "
          :aria-pressed="query.filter === option.value"
          @click="query.filter = option.value"
        >
          {{ option.label }}
        </button>
      </div>

      <div class="grid grid-cols-2 gap-2">
        <label class="tile px-3 py-2">
          <span class="mb-1 block text-[10px] uppercase tracking-wide text-white/50">Сортування</span>
          <select v-model="query.sort" class="w-full bg-transparent text-sm text-white outline-none">
            <option v-for="option in SORTS" :key="option.value" :value="option.value" class="bg-slate-900">
              {{ option.label }}
            </option>
          </select>
        </label>
        <label class="tile px-3 py-2">
          <span class="mb-1 block text-[10px] uppercase tracking-wide text-white/50">Порядок</span>
          <select v-model="query.direction" class="w-full bg-transparent text-sm text-white outline-none">
            <option value="desc" class="bg-slate-900">Спадання</option>
            <option value="asc" class="bg-slate-900">Зростання</option>
          </select>
        </label>
      </div>
    </div>

    <div v-if="selected.length" class="card flex flex-wrap items-center gap-2 p-3">
      <div class="mr-1 text-xs text-white/60">Вибрано: {{ selected.length }}</div>
      <Button
        icon="pi pi-pause"
        severity="warn"
        aria-label="Поставити вибрані на паузу"
        :disabled="busy"
        @click="run(pauseTorrents, selected)"
      />
      <Button
        icon="pi pi-play"
        severity="success"
        aria-label="Продовжити вибрані"
        :disabled="busy"
        @click="run(resumeTorrents, selected)"
      />
      <Button
        icon="pi pi-trash"
        severity="danger"
        aria-label="Видалити вибрані"
        :disabled="busy"
        @click="askDelete(selected)"
      />
    </div>

    <ErrorBox :message="actionError || loadError" />

    <div v-if="!torrents && !loadError" class="card animate-pulse p-4 text-sm text-white/60">
      Завантаження торентів...
    </div>
    <div v-else-if="torrents && !visible.length" class="card p-4 text-sm text-white/60">
      Торентів не знайдено
    </div>
    <ul v-else class="space-y-3">
      <TorrentCard
        v-for="torrent in visible"
        :key="torrent.hash"
        :torrent="torrent"
        :busy="busy"
        :selected="selectedHashes.has(torrent.hash)"
        @update:selected="select(torrent.hash, $event)"
        @menu="openMenu($event, torrent)"
      />
    </ul>

    <Menu ref="menu" :model="menuItems" popup />
    <DeleteTorrentsDialog v-model="deleting" :busy="busy" :error="actionError" @confirm="confirmDelete" />
  </section>
</template>
