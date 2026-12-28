<script setup>
defineProps({
  label: { type: String, required: true },
  value: { type: [String, Number], required: true },
  note: { type: String, default: '' }
})
</script>

<template>
  <div class="tile min-w-0 px-3 py-2">
    <div class="text-[10px] uppercase tracking-wide text-white/50">{{ label }}</div>
    <div class="mt-1 text-sm font-medium text-white [overflow-wrap:anywhere]">{{ value }}</div>
    <div v-if="note" class="mt-0.5 text-xs text-white/50">{{ note }}</div>
  </div>
</template>
