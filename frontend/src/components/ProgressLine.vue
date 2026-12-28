<script setup>
defineProps({
  value: { type: Number, required: true },
  label: { type: String, required: true },
  barClass: { type: String, default: 'bg-primary' }
})

const clamp = (value) => Math.min(100, Math.max(0, value || 0))
</script>

<template>
  <div
    class="h-2 w-full overflow-hidden rounded-full bg-white/10"
    role="progressbar"
    :aria-label="label"
    aria-valuemin="0"
    aria-valuemax="100"
    :aria-valuenow="Math.round(clamp(value))"
  >
    <div
      class="h-full rounded-full transition-all duration-300"
      :class="barClass"
      :style="{ width: `${clamp(value)}%` }"
    ></div>
  </div>
</template>
