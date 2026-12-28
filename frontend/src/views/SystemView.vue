<script setup>
import { computed } from 'vue'
import { fetchSystem } from '../api/monitoring'
import DetailRows from '../components/DetailRows.vue'
import DeviceSettings from '../components/DeviceSettings.vue'
import ErrorBox from '../components/ErrorBox.vue'
import PowerControls from '../components/PowerControls.vue'
import StatusPill from '../components/StatusPill.vue'
import { useResource } from '../composables/useResource'
import { inTelegram } from '../telegram'
import { formatNumber, formatUnixTime } from '../utils/formatters'

const VPN_INTERFACE = 'wg0'

const { data, error, refresh } = useResource(fetchSystem, 15000)
defineExpose({ refresh })

const yesNo = (ok) => (ok ? { value: 'Так', tone: 'text-green-300' } : { value: 'Ні', tone: 'text-red-300' })

const hostRows = computed(() => {
  const { system } = data.value
  return [
    { label: 'Хост', value: system.hostname },
    { label: 'ОС', value: `${system.platform} ${system.platformVersion}` },
    { label: 'Ядро', value: system.kernelVersion },
    { label: 'Архітектура', value: system.architecture },
    { label: 'Процеси', value: system.processes },
    { label: 'Час запуску', value: formatUnixTime(system.bootTimeUnix) }
  ]
})

const cpuRows = computed(() => {
  const { system } = data.value
  return [
    { label: 'Модель', value: system.cpuModel },
    {
      label: 'Частота',
      value: system.cpuFrequencyMHz ? formatNumber(system.cpuFrequencyMHz, 0, ' МГц') : ''
    },
    { label: 'Логічних ядер', value: system.logicalCpuCount },
    {
      label: 'Навантаження 1 / 5 / 15 хв',
      value: [system.load1, system.load5, system.load15].map((load) => formatNumber(load, 2)).join(' / ')
    }
  ]
})

const networkRows = computed(() => {
  const { network } = data.value
  return [
    { label: 'Локальний IP', value: network.localIpv4 },
    { label: 'Публічний IP', value: network.publicIp },
    { label: 'Пінг', value: network.pingMs > 0 ? formatNumber(network.pingMs, 1, ' мс') : '' },
    { label: 'Отримано всього', value: network.rxTotalHuman },
    { label: 'Відправлено всього', value: network.txTotalHuman },
    { label: 'Швидкість ↓', value: network.rxSpeedHuman },
    { label: 'Швидкість ↑', value: network.txSpeedHuman }
  ]
})

const vpnSections = computed(() => {
  const { vpn } = data.value
  const { qbit } = vpn
  return [
    {
      title: 'WireGuard',
      rows: [
        { label: 'IP', value: vpn.wgIp },
        { label: 'Сервер', value: vpn.endpoint },
        { label: 'Останній зв’язок', value: vpn.lastHandshakeAgo },
        { label: 'Отримано', value: vpn.rx },
        { label: 'Відправлено', value: vpn.tx }
      ]
    },
    {
      title: 'qBittorrent',
      rows: [
        { label: 'Працює', ...yesNo(qbit.serviceOk) },
        { label: 'Користувач', value: qbit.user },
        {
          label: 'Інтерфейс',
          value: qbit.binding,
          tone: qbit.binding === VPN_INTERFACE ? 'text-green-300' : 'text-red-300'
        },
        { label: 'Web UI', value: qbit.webui }
      ]
    },
    {
      title: 'Маршрути',
      rows: [
        { label: 'Правило ip rule', ...yesNo(vpn.ruleOk) },
        { label: `Маршрут через ${VPN_INTERFACE}`, ...yesNo(vpn.routeOk) },
        { label: 'Таблиця', value: vpn.routeTable }
      ]
    }
  ]
})

const CONNECTIONS = { ssh: 'SSH', local: 'Локально', terminal: 'Термінал' }

const users = computed(() =>
  (data.value.users ?? []).map((user) => ({
    key: `${user.username}-${user.tty}-${user.loginAt}`,
    name: user.username,
    connection: CONNECTIONS[user.connectionType?.toLowerCase()] ?? 'Невідомо',
    rows: [
      { label: 'Термінал', value: user.tty },
      { label: 'IP', value: user.remoteIp },
      { label: 'Локація', value: user.location },
      { label: 'Вхід', value: user.loginAt },
      { label: 'Без дій', value: user.idle }
    ]
  }))
)
</script>

<template>
  <section class="space-y-4">
    <ErrorBox :message="error" />
    <div v-if="!data && !error" class="card animate-pulse p-4 text-sm text-white/60">Завантаження...</div>

    <template v-if="data">
      <div v-if="users.length" class="card p-4">
        <h2 class="eyebrow mb-3">Активні користувачі: {{ users.length }}</h2>
        <div class="grid grid-cols-1 gap-3 lg:grid-cols-2">
          <div v-for="user in users" :key="user.key" class="tile p-3">
            <div class="mb-3 flex items-center justify-between gap-3">
              <span class="truncate text-sm font-semibold text-white">{{ user.name }}</span>
              <span
                class="shrink-0 rounded-full border border-cyan-500/20 bg-cyan-500/10 px-2.5 py-1 text-xs text-cyan-300"
                >{{ user.connection }}</span
              >
            </div>
            <DetailRows :rows="user.rows" />
          </div>
        </div>
      </div>

      <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
        <div class="card p-4">
          <h2 class="eyebrow mb-3">Система</h2>
          <DetailRows :rows="hostRows" />
        </div>
        <div class="card p-4">
          <h2 class="eyebrow mb-3">Процесор</h2>
          <DetailRows :rows="cpuRows" />
        </div>
        <div class="card p-4 lg:col-span-2">
          <h2 class="eyebrow mb-3">Мережа</h2>
          <DetailRows :rows="networkRows" />
        </div>
      </div>

      <div class="card p-4">
        <div class="mb-4 flex items-center justify-between gap-3">
          <h2 class="eyebrow">VPN</h2>
          <StatusPill :label="data.vpn.ok ? 'Активний' : 'Неактивний'" :ok="data.vpn.ok" />
        </div>
        <div class="grid grid-cols-1 gap-3 lg:grid-cols-3">
          <div v-for="section in vpnSections" :key="section.title" class="tile p-3">
            <h3 class="mb-3 text-xs text-white/50">{{ section.title }}</h3>
            <DetailRows :rows="section.rows" />
          </div>
        </div>
      </div>
    </template>

    <PowerControls />
    <DeviceSettings v-if="!inTelegram" />
  </section>
</template>
