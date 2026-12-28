<script setup>
import { computed } from 'vue'
import { chartRange } from '../../utils/chartRange'
import { formatHourMinute, formatNumber } from '../../utils/formatters'
import ChartRow from '../ChartRow.vue'
import TrendChart from '../TrendChart.vue'

const props = defineProps({ points: { type: Array, required: true } })

const CELLS = [
  { key: 'cell1Mv', label: 'Банка 1', color: '#60A5FA' },
  { key: 'cell2Mv', label: 'Банка 2', color: '#34D399' },
  { key: 'cell3Mv', label: 'Банка 3', color: '#F59E0B' },
  { key: 'cell4Mv', label: 'Банка 4', color: '#F472B6' }
]
const millivolts = (value) => formatNumber(value, 0, ' мВ')

const column = (key) => props.points.map((point) => point[key])
const labels = computed(() => props.points.map((point) => formatHourMinute(point.timestamp)))

// A cell reads 0 when the UPS did not answer: leave a gap instead of a drop.
const cells = computed(() =>
  CELLS.map(({ key, ...cell }) => ({ ...cell, data: column(key).map((value) => value || null) }))
)
const cellRange = computed(() =>
  chartRange(
    cells.value.flatMap((cell) => cell.data),
    { padding: 20, fallback: { min: 3000, max: 4300 } }
  )
)

const charts = computed(() => {
  const battery = column('batteryPercent')
  const delta = column('cellDeltaMv')
  return [
    {
      title: 'Заряд акумулятора',
      subtitle: 'За добу',
      color: '#34D399',
      data: battery,
      range: chartRange(battery, { padding: 3, floor: 0, ceiling: 100, fallback: { min: 0, max: 100 } }),
      formatter: (value) => formatNumber(value, 0, '%')
    },
    {
      title: 'Різниця між банками',
      subtitle: 'За добу',
      color: '#F59E0B',
      data: delta,
      range: chartRange(delta, { padding: 10, floor: 0, fallback: { min: 0, max: 300 } }),
      formatter: millivolts
    }
  ]
})
</script>

<template>
  <div class="space-y-3">
    <h2 class="eyebrow px-1">Історія UPS</h2>
    <TrendChart
      title="Напруга банок"
      subtitle="За добу"
      :labels="labels"
      :series="cells"
      :range="cellRange"
      :formatter="millivolts"
    />
    <ChartRow :labels="labels" :charts="charts" />
  </div>
</template>
