<script setup>
import { computed } from 'vue'
import { formatDateTime } from '../../utils/formatters'

const props = defineProps({ ups: { type: Object, required: true } })

const LEVELS = {
  ok: { tone: 'border-green-500/20 bg-green-500/10 text-green-300', icon: '✅' },
  info: { tone: 'border-cyan-500/20 bg-cyan-500/10 text-cyan-300', icon: '⚡' },
  warning: { tone: 'border-yellow-500/20 bg-yellow-500/10 text-yellow-300', icon: '⚠️' },
  error: { tone: 'border-red-500/20 bg-red-500/10 text-red-300', icon: '⛔' },
  offline: { tone: 'border-white/15 bg-white/5 text-white/80', icon: '🔌' }
}
const style = (level) => LEVELS[level] ?? LEVELS.warning

const status = computed(() => props.ups.status)
const outdated = computed(() => props.ups.hasData && (props.ups.stale || status.value.level === 'offline'))
</script>

<template>
  <div class="rounded-2xl border px-4 py-3 text-sm" :class="style(status.level).tone">
    <div class="flex items-start gap-2">
      <span aria-hidden="true">{{ style(status.level).icon }}</span>
      <div class="min-w-0">
        <div class="font-semibold">{{ status.title }}</div>
        <div v-if="status.level !== 'ok'" class="mt-1 text-white/70">{{ status.message }}</div>
      </div>
    </div>
    <ul v-if="status.alerts?.length" class="mt-3 space-y-2">
      <li
        v-for="alert in status.alerts"
        :key="alert.code"
        class="rounded-xl border px-3 py-2 text-xs"
        :class="style(alert.level).tone"
      >
        {{ alert.message }}
      </li>
    </ul>
    <div v-if="outdated" class="mt-2 text-xs text-white/60">
      Останні дані: {{ formatDateTime(ups.lastSuccessAt) }}
    </div>
  </div>
</template>
