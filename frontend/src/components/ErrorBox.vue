<script setup>
defineProps({ message: { type: String, default: '' } })
</script>

<template>
  <div
    v-if="message"
    role="alert"
    class="rounded-2xl border border-red-500/20 bg-red-500/10 px-4 py-3 text-sm text-red-300"
  >
    {{ message }}
  </div>
</template>
