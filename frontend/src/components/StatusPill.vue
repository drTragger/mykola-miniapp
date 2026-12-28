<script setup>
defineProps({
  label: { type: String, required: true },
  ok: { type: Boolean, default: false }
})
</script>

<template>
  <div
    class="inline-flex items-center gap-2 rounded-full border px-3 py-1.5 text-xs"
    :class="
      ok
        ? 'border-green-500/20 bg-green-500/10 text-green-300'
        : 'border-red-500/20 bg-red-500/10 text-red-300'
    "
  >
    <span class="h-2 w-2 shrink-0 rounded-full" :class="ok ? 'bg-green-400' : 'bg-red-400'"></span>
    <span class="font-medium">{{ label }}</span>
  </div>
</template>
