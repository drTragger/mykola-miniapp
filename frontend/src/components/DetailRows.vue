<script setup>
// rows: [{ label, value, tone }], tone is an optional text colour class.
defineProps({ rows: { type: Array, required: true } })
</script>

<template>
  <dl class="space-y-2 text-sm">
    <div
      v-for="row in rows"
      :key="row.label"
      class="flex items-start justify-between gap-3 border-b border-white/5 pb-2 last:border-b-0 last:pb-0"
    >
      <dt class="shrink-0 text-white/50">{{ row.label }}</dt>
      <dd class="text-right [overflow-wrap:anywhere]" :class="row.tone ?? 'text-white'">
        {{ row.value || '—' }}
      </dd>
    </div>
  </dl>
</template>
