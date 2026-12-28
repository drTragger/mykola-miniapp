<script setup>
import { computed } from 'vue'
import ProgressLine from '../ProgressLine.vue'

const props = defineProps({ snapshot: { type: Object, required: true } })

// The usual working range of one lithium cell.
const EMPTY_MV = 3000
const FULL_MV = 4200

const LEVELS = {
  ok: { label: 'Норма', text: 'text-green-300', box: 'border-white/10 bg-white/5' },
  warning: { label: 'Увага', text: 'text-yellow-300', box: 'border-yellow-500/30 bg-yellow-500/5' },
  error: { label: 'Проблема', text: 'text-red-300', box: 'border-red-500/30 bg-red-500/5' }
}

const cells = computed(() =>
  (props.snapshot.cells ?? []).map((cell) => ({
    ...cell,
    percent: ((cell.mv - EMPTY_MV) / (FULL_MV - EMPTY_MV)) * 100,
    style: LEVELS[cell.level] ?? LEVELS.ok
  }))
)

const deltaTone = computed(() => {
  const delta = props.snapshot.cellDeltaMv
  if (delta < 100) return 'border-green-500/20 bg-green-500/10 text-green-300'
  if (delta < 200) return 'border-yellow-500/20 bg-yellow-500/10 text-yellow-300'
  return 'border-red-500/20 bg-red-500/10 text-red-300'
})
</script>

<template>
  <div class="card p-4">
    <div class="mb-4 flex items-center justify-between gap-3">
      <h2 class="eyebrow">Напруга банок</h2>
      <span class="rounded-full border px-3 py-1.5 text-xs font-medium" :class="deltaTone">
        Різниця {{ snapshot.cellDeltaText }}
      </span>
    </div>
    <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
      <div v-for="cell in cells" :key="cell.index" class="rounded-xl border p-3" :class="cell.style.box">
        <div class="mb-2 flex items-center justify-between text-sm">
          <span class="text-white/70">
            Банка {{ cell.index }}
            <span class="text-xs font-medium" :class="cell.style.text">· {{ cell.style.label }}</span>
          </span>
          <span class="font-semibold text-white">{{ cell.mv }} мВ</span>
        </div>
        <ProgressLine :value="cell.percent" :label="`Заряд банки ${cell.index}`" bar-class="bg-sky-400" />
        <div v-if="cell.message && cell.level !== 'ok'" class="mt-2 text-xs text-white/60">
          {{ cell.message }}
        </div>
      </div>
    </div>
  </div>
</template>
