<script setup>
import Button from 'primevue/button'
import Checkbox from 'primevue/checkbox'
import Tag from 'primevue/tag'
import { computed, ref } from 'vue'
import {
  formatBytes,
  formatDuration,
  formatNumber,
  formatSpeed,
  formatUnixTime
} from '../../utils/formatters'
import { describeState, knownEta } from '../../utils/torrents'
import ProgressLine from '../ProgressLine.vue'
import StatTile from '../StatTile.vue'
import TorrentPeers from './TorrentPeers.vue'

const props = defineProps({
  torrent: { type: Object, required: true },
  busy: { type: Boolean, default: false }
})
defineEmits(['menu'])
const selected = defineModel('selected', { type: Boolean, default: false })

const expanded = ref(false)
const state = computed(() => describeState(props.torrent.state))
const size = computed(() => formatBytes(props.torrent.totalSize || props.torrent.size))
</script>

<template>
  <li class="card overflow-hidden" :class="{ '!border-sky-400/20': expanded }">
    <div class="flex items-start gap-3 p-3 sm:p-4">
      <Checkbox v-model="selected" binary :aria-label="`Вибрати: ${torrent.name}`" />

      <div class="min-w-0 flex-1">
        <div class="flex items-start justify-between gap-3">
          <div class="min-w-0">
            <div class="font-semibold leading-snug text-white [overflow-wrap:anywhere]">
              {{ torrent.name }}
            </div>
            <div class="mt-2 flex flex-wrap gap-2">
              <span
                class="inline-flex items-center gap-1.5 rounded-full border px-2.5 py-1.5 text-xs font-medium leading-none"
                :class="state.tone"
              >
                <i :class="['pi', state.icon]"></i>{{ state.label }}
              </span>
              <Tag v-if="torrent.category" :value="torrent.category" severity="secondary" />
            </div>
          </div>

          <div class="flex shrink-0 items-center">
            <Button
              icon="pi pi-ellipsis-v"
              text
              rounded
              :aria-label="`Дії: ${torrent.name}`"
              :disabled="busy"
              @click="$emit('menu', $event)"
            />
            <Button
              :icon="expanded ? 'pi pi-chevron-up' : 'pi pi-chevron-down'"
              text
              rounded
              :aria-label="`Деталі: ${torrent.name}`"
              :aria-expanded="expanded"
              @click="expanded = !expanded"
            />
          </div>
        </div>

        <div class="mb-1 mt-3 flex items-center justify-between gap-3 text-xs text-white/50">
          <span>{{ formatNumber(torrent.progress * 100, 1, '%') }}</span>
          <span>{{ formatBytes(torrent.downloaded) }} / {{ size }}</span>
        </div>
        <ProgressLine
          :value="torrent.progress * 100"
          label="Прогрес завантаження"
          bar-class="bg-emerald-400"
        />

        <div class="mt-2.5 grid grid-cols-2 gap-2">
          <StatTile
            label="Швидкість"
            :value="`↓ ${formatSpeed(torrent.dlSpeed)}`"
            :note="`↑ ${formatSpeed(torrent.upSpeed)}`"
          />
          <StatTile label="Залишилось" :value="formatDuration(knownEta(torrent.eta))" />
        </div>
      </div>
    </div>

    <div v-if="expanded" class="space-y-4 border-t border-white/10 bg-black/10 p-3 sm:p-4">
      <div class="grid grid-cols-2 gap-2">
        <StatTile label="Стан" :value="state.summary" />
        <StatTile label="Сіди / лічери" :value="`${torrent.numSeeds} / ${torrent.numLeechs}`" />
        <StatTile label="Рейтинг" :value="formatNumber(torrent.ratio, 2)" />
        <StatTile label="Віддано" :value="formatBytes(torrent.uploaded)" />
        <StatTile label="Додано" :value="formatUnixTime(torrent.addedOn)" />
        <StatTile label="Завершено" :value="formatUnixTime(torrent.completedOn)" />
        <StatTile
          class="col-span-2"
          label="Де лежить"
          :value="torrent.contentPath || torrent.savePath || '—'"
        />
      </div>
      <TorrentPeers :hash="torrent.hash" />
    </div>
  </li>
</template>
