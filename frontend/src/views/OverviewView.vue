<script setup>
import { computed, defineAsyncComponent } from 'vue'
import { fetchMetricsHistory, fetchVpnSummary } from '../api/monitoring'
import DonutMetricCard from '../components/DonutMetricCard.vue'
import MetricCard from '../components/MetricCard.vue'
import ProgressLine from '../components/ProgressLine.vue'
import StatusPill from '../components/StatusPill.vue'
import { useResource } from '../composables/useResource'
import {
  formatBytes,
  formatHourMinute,
  formatNumber,
  formatSpeed,
  formatTemperature
} from '../utils/formatters'

// The chart library is large; the numbers above do not have to wait for it.
const ChartRow = defineAsyncComponent(() => import('../components/ChartRow.vue'))

const props = defineProps({ metrics: { type: Object, default: null } })

const { data: vpn, refresh: refreshVpn } = useResource(fetchVpnSummary, 30000)
const { data: history, refresh: refreshHistory } = useResource(fetchMetricsHistory, 60000)

defineExpose({ refresh: () => Promise.all([refreshVpn(), refreshHistory()]) })

const overview = computed(() => props.metrics?.overview ?? {})
const network = computed(() => props.metrics?.network ?? {})

const cards = computed(() => {
  const { cpuTemperatureCelsius, cpuThrottled, ramUsedBytes, ramTotalBytes, diskUsedBytes, diskTotalBytes } =
    overview.value
  return [
    {
      label: 'Температура',
      value: formatTemperature(cpuTemperatureCelsius),
      subvalue: props.metrics ? `Тротлінг: ${cpuThrottled ? 'так' : 'ні'}` : ''
    },
    {
      label: 'RAM / Диск',
      value: `${formatBytes(ramUsedBytes)} / ${formatBytes(ramTotalBytes)}`,
      subvalue: `${formatBytes(diskUsedBytes)} / ${formatBytes(diskTotalBytes)}`
    },
    {
      label: 'Пінг / IP',
      value: network.value.pingMs > 0 ? formatNumber(network.value.pingMs, 1, ' мс') : '—',
      subvalue: network.value.publicIp || '—'
    },
    {
      label: 'Мережа',
      value: `↓ ${formatSpeed(network.value.rxSpeedBps)}\n↑ ${formatSpeed(network.value.txSpeedBps)}`
    }
  ]
})

const services = computed(() => {
  const s = props.metrics?.services
  const list = s
    ? [
        { label: 'Jellyfin', ok: s.jellyfin },
        { label: 'qBittorrent', ok: s.qBittorrent },
        { label: 'Sonarr', ok: s.sonarr },
        { label: 'Radarr', ok: s.radarr },
        { label: 'Prowlarr', ok: s.prowlarr }
      ]
    : []
  return vpn.value ? [...list, { label: 'VPN', ok: vpn.value.vpnOk }] : list
})

const labels = computed(() => (history.value ?? []).map((point) => formatHourMinute(point.timestamp)))

const charts = computed(() => {
  const column = (key) => (history.value ?? []).map((point) => point[key])
  const percent = {
    range: { min: 0, max: 100, stepSize: 25 },
    formatter: (value) => formatNumber(value, 0, '%')
  }
  return [
    { title: 'CPU', subtitle: 'За добу', color: '#7C83FF', data: column('cpuUsagePercent'), ...percent },
    {
      title: 'Температура CPU',
      subtitle: 'За добу',
      color: '#FF8A65',
      data: column('cpuTempCelsius'),
      range: { min: 30, max: 90, stepSize: 15 },
      formatter: (value) => formatNumber(value, 0, '°C')
    },
    { title: 'RAM', subtitle: 'За добу', color: '#31D0AA', data: column('ramUsagePercent'), ...percent },
    {
      title: 'Завантаження',
      subtitle: 'Швидкість отримання за добу',
      color: '#60A5FA',
      data: column('rxSpeedBps'),
      range: { min: 0 },
      formatter: formatSpeed
    },
    {
      title: 'Віддача',
      subtitle: 'Швидкість відправлення за добу',
      color: '#A78BFA',
      data: column('txSpeedBps'),
      range: { min: 0 },
      formatter: formatSpeed
    }
  ]
})
</script>

<template>
  <section class="space-y-3">
    <div class="card grid grid-cols-3 gap-1 px-2 py-3">
      <DonutMetricCard label="CPU" :value="overview.cpuUsagePercent" color="#7C83FF" />
      <DonutMetricCard label="RAM" :value="overview.ramUsagePercent" color="#31D0AA" />
      <DonutMetricCard label="Диск" :value="overview.diskUsagePercent" color="#FF8A65" />
    </div>

    <div class="grid grid-cols-2 gap-3 xl:grid-cols-4">
      <MetricCard v-for="card in cards" :key="card.label" v-bind="card" />
    </div>

    <div v-if="metrics?.disks.length" class="card p-3">
      <h2 class="eyebrow mb-3">Диски</h2>
      <div class="space-y-3">
        <div v-for="disk in metrics.disks" :key="disk.mountpoint" class="tile p-3">
          <div class="mb-2 flex items-start justify-between gap-3">
            <div class="min-w-0">
              <div class="text-sm font-semibold text-white">{{ disk.name }}</div>
              <div class="text-xs text-white/50 [overflow-wrap:anywhere]">
                {{ disk.mountpoint }} · {{ disk.device }} · {{ disk.fstype }}
              </div>
            </div>
            <div class="shrink-0 text-right">
              <div class="text-sm font-semibold text-white">
                {{ formatNumber(disk.usagePercent, 0, '%') }}
              </div>
              <div class="text-xs text-white/50">{{ formatTemperature(disk.temperatureCelsius, 0) }}</div>
            </div>
          </div>
          <ProgressLine :value="disk.usagePercent" :label="`Зайнято: ${disk.name}`" />
          <div class="mt-2 flex items-center justify-between text-xs text-white/60">
            <span>{{ formatBytes(disk.usedBytes) }} / {{ formatBytes(disk.totalBytes) }}</span>
            <span>Вільно: {{ formatBytes(disk.freeBytes) }}</span>
          </div>
        </div>
      </div>
    </div>

    <div v-if="services.length" class="card p-3">
      <h2 class="eyebrow mb-3">Сервіси</h2>
      <div class="flex flex-wrap gap-2">
        <StatusPill v-for="service in services" :key="service.label" v-bind="service" />
      </div>
    </div>

    <div v-if="labels.length" class="space-y-2">
      <h2 class="eyebrow px-1">Історія метрик</h2>
      <ChartRow :labels="labels" :charts="charts" />
    </div>
  </section>
</template>
