<script setup>
import Knob from 'primevue/knob'

defineProps({
  label: { type: String, required: true },
  value: { type: Number, default: 0 },
  color: { type: String, required: true }
})
</script>

<template>
  <div class="flex flex-col items-center px-1 py-1">
    <div class="eyebrow mb-1">{{ label }}</div>
    <Knob
      :model-value="value"
      :size="84"
      :stroke-width="10"
      :value-template="`${value.toFixed(1)}%`"
      :value-color="color"
      range-color="rgba(255,255,255,0.08)"
      text-color="#ffffff"
      :aria-label="label"
      readonly
    />
  </div>
</template>

<style scoped>
:deep(.p-knob-value) {
  stroke-linecap: round;
}

:deep(.p-knob-text) {
  font-weight: 700;
  font-size: 0.95rem;
}
</style>
