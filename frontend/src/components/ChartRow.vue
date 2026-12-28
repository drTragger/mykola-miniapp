<script setup>
import TrendChart from './TrendChart.vue'

// charts: [{ title, subtitle, color, data, range, formatter }]
defineProps({
  labels: { type: Array, required: true },
  charts: { type: Array, required: true }
})
</script>

<template>
  <div class="no-scrollbar -mx-4 overflow-x-auto px-4">
    <div class="flex min-w-max gap-4 pr-4">
      <TrendChart
        v-for="{ color, data, ...chart } in charts"
        :key="chart.title"
        class="w-[300px] shrink-0 sm:w-[360px]"
        v-bind="chart"
        :labels="labels"
        :series="[{ label: chart.title, color, data }]"
      />
    </div>
  </div>
</template>
