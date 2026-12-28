<script setup>
import Tag from 'primevue/tag'
import { fetchTorrentPeers } from '../../api/qbittorrent'
import { useResource } from '../../composables/useResource'
import { formatBytes, formatNumber, formatSpeed } from '../../utils/formatters'
import ErrorBox from '../ErrorBox.vue'

const props = defineProps({ hash: { type: String, required: true } })

const { data: peers, error } = useResource(() => fetchTorrentPeers(props.hash), 12000)

const CONNECTIONS = { µTP: 'uTP', BT: 'TCP' }
</script>

<template>
  <div class="space-y-2">
    <h3 class="eyebrow">Піри{{ peers?.length ? `: ${peers.length}` : '' }}</h3>
    <ErrorBox :message="error" />
    <div v-if="!peers && !error" class="tile px-3 py-3 text-sm text-white/50">Завантаження пірів...</div>
    <div v-else-if="peers && !peers.length" class="tile px-3 py-3 text-sm text-white/50">
      Немає активних пірів
    </div>

    <ul v-else-if="peers" class="max-h-[420px] space-y-2 overflow-y-auto">
      <li v-for="peer in peers" :key="`${peer.ip}:${peer.port}`" class="tile p-3">
        <div class="flex items-start justify-between gap-3">
          <div class="min-w-0">
            <div class="text-sm font-medium text-white [overflow-wrap:anywhere]">
              {{ peer.ip }}:{{ peer.port }}
            </div>
            <div class="mt-2 flex flex-wrap gap-2">
              <Tag v-if="peer.country" :value="peer.country" severity="secondary" />
              <Tag
                v-if="peer.connection"
                :value="CONNECTIONS[peer.connection] ?? peer.connection"
                severity="info"
              />
              <Tag v-if="peer.client" :value="peer.client" severity="secondary" />
            </div>
          </div>
          <div class="shrink-0 text-xs text-white/50">{{ formatNumber(peer.progress * 100, 0, '%') }}</div>
        </div>
        <div class="mt-3 grid grid-cols-2 gap-x-3 gap-y-1 text-xs text-white/70">
          <span>↓ {{ formatSpeed(peer.dlRate) }}</span>
          <span>↑ {{ formatSpeed(peer.ulRate) }}</span>
          <span>Отримано {{ formatBytes(peer.downloaded) }}</span>
          <span>Віддано {{ formatBytes(peer.uploaded) }}</span>
        </div>
      </li>
    </ul>
  </div>
</template>
