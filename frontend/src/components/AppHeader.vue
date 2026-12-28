<script setup>
defineProps({
  subtitleLines: {
    type: Array,
    required: true
  },
  unread: {
    type: Number,
    default: 0
  }
})

defineEmits(['open-notifications'])
</script>

<template>
  <div class="flex items-center justify-between mb-4">
    <div>
      <div class="text-sm font-bold uppercase tracking-wider text-white/60">
        Mykola Hub
      </div>

      <div class="text-sm leading-snug mt-1">
        <div class="text-white/60">
          {{ subtitleLines[0] }}
        </div>

        <div
          v-if="subtitleLines[1]"
          class="text-xs text-white/40 mt-0.5"
        >
          {{ subtitleLines[1] }}
        </div>
      </div>
    </div>

    <button
      type="button"
      class="relative w-11 h-11 rounded-xl border border-white/10 bg-white/5 text-white/80"
      :aria-label="unread ? `Сповіщення, нових: ${unread}` : 'Сповіщення'"
      @click="$emit('open-notifications')"
    >
      <i class="pi pi-bell text-lg"></i>
      <span
        v-if="unread"
        class="absolute -top-1 -right-1 min-w-5 h-5 px-1 rounded-full bg-orange text-background text-xs font-bold leading-5 text-center"
      >{{ unread > 99 ? '99+' : unread }}</span>
    </button>
  </div>
</template>