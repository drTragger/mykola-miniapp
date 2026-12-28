<script setup>
defineProps({
  label: { type: String, required: true },
  value: { type: String, required: true },
  subvalue: { type: String, default: '' }
})
</script>

<template>
  <div class="card flex min-h-[92px] flex-col p-3">
    <div class="eyebrow">{{ label }}</div>
    <div class="mt-1 whitespace-pre-line text-lg font-semibold leading-tight text-white sm:text-xl">
      {{ value }}
    </div>
    <div v-if="subvalue" class="mt-1 text-xs leading-snug text-white/50 sm:text-sm">{{ subvalue }}</div>
  </div>
</template>
