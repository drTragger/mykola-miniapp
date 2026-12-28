<script setup>
import {
  CategoryScale,
  Chart,
  Filler,
  Legend,
  LinearScale,
  LineController,
  LineElement,
  PointElement,
  Tooltip
} from 'chart.js'
import { computed, onBeforeUnmount, onMounted, useTemplateRef, watch } from 'vue'

Chart.register(CategoryScale, Filler, Legend, LinearScale, LineController, LineElement, PointElement, Tooltip)

const props = defineProps({
  title: { type: String, required: true },
  subtitle: { type: String, default: '' },
  labels: { type: Array, required: true },
  // [{ label, color, data }]; several lines get a legend, a single one is filled.
  series: { type: Array, required: true },
  // { min, max, stepSize }; without it the axis follows the data.
  range: { type: Object, default: () => ({}) },
  formatter: { type: Function, default: String }
})

const canvas = useTemplateRef('canvas')
let chart

const several = computed(() => props.series.length > 1)

const data = computed(() => ({
  labels: props.labels,
  datasets: props.series.map(({ label, color, data: values }) => ({
    label,
    data: values,
    borderColor: color,
    backgroundColor: `${color}1a`,
    fill: !several.value,
    tension: 0.35,
    borderWidth: 2,
    pointRadius: 0,
    pointHoverRadius: 3,
    pointHitRadius: 10
  }))
}))

const ticks = { color: 'rgba(255,255,255,0.45)', font: { size: 10 } }

const options = computed(() => ({
  responsive: true,
  maintainAspectRatio: false,
  animation: false,
  plugins: {
    legend: {
      display: several.value,
      labels: { color: 'rgba(255,255,255,0.7)', boxWidth: 8, boxHeight: 8, usePointStyle: true }
    },
    tooltip: {
      displayColors: several.value,
      callbacks: {
        label: ({ dataset, parsed }) =>
          (several.value ? `${dataset.label}: ` : '') + props.formatter(parsed.y)
      }
    }
  },
  scales: {
    x: {
      ticks: { ...ticks, maxRotation: 0, maxTicksLimit: 5 },
      grid: { display: false },
      border: { display: false }
    },
    y: {
      min: props.range.min,
      max: props.range.max,
      ticks: { ...ticks, stepSize: props.range.stepSize, callback: (value) => props.formatter(value) },
      grid: { color: 'rgba(255,255,255,0.06)' },
      border: { display: false }
    }
  }
}))

onMounted(() => {
  chart = new Chart(canvas.value, { type: 'line', data: data.value, options: options.value })
})
onBeforeUnmount(() => chart?.destroy())

watch([data, options], () => {
  chart.data = data.value
  chart.options = options.value
  chart.update()
})
</script>

<template>
  <div class="card overflow-hidden p-3">
    <div class="eyebrow mb-1">{{ title }}</div>
    <div class="mb-2 text-xs text-white/50">{{ subtitle }}</div>
    <div class="relative" :class="several ? 'h-[220px] sm:h-[260px]' : 'h-[145px] sm:h-[165px]'">
      <canvas ref="canvas" role="img" :aria-label="title"></canvas>
    </div>
  </div>
</template>
