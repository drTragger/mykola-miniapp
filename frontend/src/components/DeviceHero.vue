<script setup>
import Button from 'primevue/button'
import { computed } from 'vue'
import mykolaImage from '../assets/mykola-1.webp'
import StatusPill from './StatusPill.vue'

const props = defineProps({
  title: { type: String, required: true },
  subtitle: { type: String, default: '' },
  online: { type: Boolean, default: false },
  loaded: { type: Boolean, default: false },
  uptime: { type: String, default: '—' },
  batteryPercent: { type: Number, default: null },
  upsOffline: { type: Boolean, default: false },
  refreshing: { type: Boolean, default: false }
})
defineEmits(['refresh'])

const batteryClass = computed(() => {
  if (props.batteryPercent > 60) return 'border-green-500/25 bg-green-500/15 text-green-300'
  if (props.batteryPercent > 30) return 'border-yellow-500/25 bg-yellow-500/15 text-yellow-200'
  return 'border-red-500/25 bg-red-500/15 text-red-300'
})
</script>

<template>
  <section
    class="relative flex flex-col gap-4 overflow-hidden rounded-3xl border border-white/10 bg-white/[0.02] p-4 sm:flex-row sm:items-center sm:justify-between sm:p-5"
  >
    <Button
      :icon="refreshing ? 'pi pi-spin pi-spinner' : 'pi pi-refresh'"
      size="small"
      text
      rounded
      aria-label="Оновити"
      class="!absolute right-3 top-3 z-10"
      @click="$emit('refresh')"
    />

    <div class="flex min-w-0 items-center gap-3 pr-10 sm:gap-4">
      <img
        :src="mykolaImage"
        alt=""
        class="h-14 w-14 shrink-0 rounded-xl border border-white/10 object-cover sm:h-16 sm:w-16"
      />
      <div class="min-w-0">
        <div class="eyebrow mb-1">Mykola Hub</div>
        <h1 class="truncate text-xl font-bold text-white sm:text-2xl">{{ title }}</h1>
        <p class="mt-1 truncate text-xs text-white/50">{{ subtitle }}</p>
      </div>
    </div>

    <div class="flex flex-wrap gap-2 pr-10 text-xs sm:justify-end">
      <div class="rounded-full border border-white/10 bg-white/5 px-3 py-1.5 text-white/70">
        ⏱ {{ uptime }}
      </div>
      <div v-if="upsOffline" class="rounded-full border border-white/10 bg-white/5 px-3 py-1.5 text-white/50">
        🔌 UPS вимкнено
      </div>
      <div
        v-if="batteryPercent !== null"
        class="rounded-full border px-3 py-1.5 font-semibold"
        :class="batteryClass"
      >
        🔋 {{ batteryPercent }}%
      </div>
      <StatusPill v-if="loaded" :label="online ? 'Онлайн' : 'Немає зв’язку'" :ok="online" />
    </div>
  </section>
</template>
