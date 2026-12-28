<script setup>
import { computed, onMounted, onBeforeUnmount, ref, watch } from 'vue'
import AppHeader from './components/AppHeader.vue'
import DeviceHero from './components/DeviceHero.vue'
import DeviceSettings from './components/DeviceSettings.vue'
import BottomNav from './components/BottomNav.vue'
import OverviewView from './views/OverviewView.vue'
import UpsView from './views/UpsView.vue'
import QBittorrentView from './views/QBittorrentView.vue'
import NotificationsView from './views/NotificationsView.vue'
import { useNotifications } from './composables/useNotifications'
import ProcessesView from './views/ProcessesView.vue'
import SystemDetailsView from './views/SystemDetailsView.vue'
import { fetchMetrics } from './api/metrics'
import { fetchUps } from './api/ups'
import { fetchUpsBattery } from './api/upsBattery'
import { fetchUpsHistory } from './api/upsHistory'
import { fetchSystemDetails } from './api/system'
import { fetchVpnSummary } from './api/vpnSummary'
import { formatCollectedAt, formatUptime } from './utils/formatters'
import { useMetricsHistory } from './composables/useMetricsHistory'
import mykolaImage from './assets/mykola-1.png'

const tg = window.Telegram?.WebApp

const isTelegramApp = Boolean(tg?.initData)

if (isTelegramApp) {
  tg.ready()
  tg.expand()
}

const TABS = ['overview', 'ups', 'qbittorrent', 'processes', 'system', 'notifications']

const activeTab = ref('overview')
const notifications = useNotifications(computed(() => activeTab.value === 'notifications'))
const status = ref('Завантаження...')
const lastUpdated = ref('—')

const metricsIntervalId = ref(null)
const heroBatteryIntervalId = ref(null)
const upsIntervalId = ref(null)

const metrics = ref({
  overview: {},
  network: {},
  services: {}
})

const systemData = ref({
  system: {},
  network: {},
  vpn: {}
})
const systemLoading = ref(false)
const systemError = ref('')

const ups = ref(null)
const upsLoading = ref(false)
const upsError = ref('')

const heroBattery = ref(null)
const heroBatteryLoading = ref(false)

const vpnSummary = ref(null)
const vpnSummaryIntervalId = ref(null)

const batteryPercentHistory = ref([])
const cellDeltaHistory = ref([])
const upsHistoryIntervalId = ref(null)
const cell1History = ref([])
const cell2History = ref([])
const cell3History = ref([])
const cell4History = ref([])

const {
  cpuUsageHistory,
  cpuTempHistory,
  ramUsageHistory,
  rxSpeedHistory,
  txSpeedHistory,
  appendMetrics,
  loadHistory
} = useMetricsHistory()

const user = tg?.initDataUnsafe?.user

const subtitleLines = computed(() => {
  if (!user) {
    return ['Панель моніторингу Raspberry Pi']
  }

  const fullName = `${user.first_name ?? ''} ${user.last_name ?? ''}`.trim()

  return [
    'Панель моніторингу Raspberry Pi',
    fullName || user.username || 'Telegram user'
  ]
})

const heroTitle = computed(() => {
  return systemData.value?.system?.hostname || 'mykola-1'
})

const heroUptime = computed(() => {
  return formatUptime(metrics.value.overview?.uptimeSeconds || 0)
})

const heroBatteryPercent = computed(() => {
  return heroBattery.value?.batteryPercent ?? null
})

const metricsRefreshing = ref(false)

async function loadMetrics() {
  metricsRefreshing.value = true

  try {
    const data = await fetchMetrics()
    metrics.value = data
    appendMetrics(data)
    status.value = 'Онлайн'
    lastUpdated.value = `Оновлено: ${formatCollectedAt(data.collectedAt)}`
  } catch (error) {
    console.error(error)
    status.value = 'Помилка'
  } finally {
    metricsRefreshing.value = false
  }
}

async function loadUps() {
  upsLoading.value = true
  upsError.value = ''

  try {
    ups.value = await fetchUps()
  } catch (error) {
    console.error(error)
    upsError.value = error.message || 'Не вдалося завантажити UPS'
  } finally {
    upsLoading.value = false
  }
}

async function loadHeroBattery() {
  heroBatteryLoading.value = true

  try {
    heroBattery.value = await fetchUpsBattery()
  } catch (error) {
    console.error(error)
  } finally {
    heroBatteryLoading.value = false
  }
}

async function loadUpsHistory() {
  try {
    const points = await fetchUpsHistory(288)

    batteryPercentHistory.value = points.map((point) => ({
      time: point.time,
      value: point.batteryPercent
    }))

    cellDeltaHistory.value = points.map((point) => ({
      time: point.time,
      value: point.cellDeltaMv
    }))

    cell1History.value = points.map((point) => ({
      time: point.time,
      value: point.cell1Mv
    }))

    cell2History.value = points.map((point) => ({
      time: point.time,
      value: point.cell2Mv
    }))

    cell3History.value = points.map((point) => ({
      time: point.time,
      value: point.cell3Mv
    }))

    cell4History.value = points.map((point) => ({
      time: point.time,
      value: point.cell4Mv
    }))
  } catch (error) {
    console.error(error)
  }
}

function startUpsRefresh() {
  stopUpsRefresh()

  upsIntervalId.value = setInterval(() => {
    loadUps()
  }, 10000)
}

function stopUpsRefresh() {
  if (upsIntervalId.value) {
    clearInterval(upsIntervalId.value)
    upsIntervalId.value = null
  }
}

function startUpsHistoryRefresh() {
  stopUpsHistoryRefresh()

  upsHistoryIntervalId.value = setInterval(() => {
    loadUpsHistory()
  }, 60000)
}

function stopUpsHistoryRefresh() {
  if (upsHistoryIntervalId.value) {
    clearInterval(upsHistoryIntervalId.value)
    upsHistoryIntervalId.value = null
  }
}

async function loadSystemDetails() {
  systemLoading.value = true
  systemError.value = ''

  try {
    systemData.value = await fetchSystemDetails()
  } catch (error) {
    console.error(error)
    systemError.value = error.message || 'Не вдалося завантажити системні дані'
  } finally {
    systemLoading.value = false
  }
}

async function loadVpnSummary() {
  try {
    vpnSummary.value = await fetchVpnSummary()
  } catch (error) {
    console.error(error)
  }
}

async function refreshAllData() {
  const tasks = [
    loadMetrics(),
    loadHeroBattery(),
    loadVpnSummary()
  ]

  if (activeTab.value === 'ups') {
    tasks.push(loadUps())
  }

  if (activeTab.value === 'system') {
    tasks.push(loadSystemDetails())
  }

  await Promise.allSettled(tasks)
}

watch(activeTab, async (tab) => {
  if (tab === 'ups') {
    await Promise.all([
      loadUps(),
      loadUpsHistory()
    ])
    startUpsRefresh()
    startUpsHistoryRefresh()
  } else {
    stopUpsRefresh()
    stopUpsHistoryRefresh()
  }

  if (tab === 'system' && !systemLoading.value && !systemData.value?.collectedAt) {
    await loadSystemDetails()
  }
})

// Opened from a notification: "/?tab=..." on a cold start, a message when already open.
function openTab(url) {
  const tab = new URL(url, location.origin).searchParams.get('tab')
  if (TABS.includes(tab)) activeTab.value = tab
}

function onWorkerMessage(event) {
  if (event.data?.type === 'open') openTab(event.data.url)
}

onMounted(() => {
  openTab(location.href)
  if (new URLSearchParams(location.search).has('tab')) {
    history.replaceState(null, '', '/' + location.hash)
  }
  navigator.serviceWorker?.addEventListener('message', onWorkerMessage)

  const topInset = tg?.contentSafeAreaInset?.top
    ?? tg?.safeAreaInset?.top
    ?? 0

  document.documentElement.style.setProperty('--tg-safe-top', `${topInset}px`)
  document.documentElement.style.setProperty(
    '--tg-extra-top',
    topInset > 0 ? '16px' : '0px'
  )

  loadMetrics()
  loadHistory()
  loadHeroBattery()
  loadSystemDetails()
  loadVpnSummary()
  loadUpsHistory()

  metricsIntervalId.value = setInterval(loadMetrics, 5000)
  heroBatteryIntervalId.value = setInterval(loadHeroBattery, 30000)
  vpnSummaryIntervalId.value = setInterval(loadVpnSummary, 30000)
})

onBeforeUnmount(() => {
  navigator.serviceWorker?.removeEventListener('message', onWorkerMessage)

  if (metricsIntervalId.value) {
    clearInterval(metricsIntervalId.value)
  }

  if (heroBatteryIntervalId.value) {
    clearInterval(heroBatteryIntervalId.value)
  }

  if (vpnSummaryIntervalId.value) {
    clearInterval(vpnSummaryIntervalId.value)
  }

  stopUpsRefresh()
  stopUpsHistoryRefresh()
})
</script>

<template>
  <div
    class="app-shell max-w-[920px] mx-auto px-4 pb-32 space-y-4"
  >
    <AppHeader
      :subtitle-lines="subtitleLines"
      :unread="notifications.unread.value"
      @open-notifications="activeTab = 'notifications'"
    />

    <DeviceHero
      v-show="activeTab !== 'notifications'"
      :title="heroTitle"
      :subtitle="lastUpdated"
      :status="status"
      :uptime="heroUptime"
      :hero-image="mykolaImage"
      :battery-percent="heroBatteryPercent"
      :ups-offline="Boolean(heroBattery?.offline)"
      :refreshing="metricsRefreshing"
      @refresh="refreshAllData"
    />

    <KeepAlive>
  <OverviewView
    v-show="activeTab === 'overview'"
    :metrics="metrics"
    :vpn-summary="vpnSummary"
    :cpu-usage-history="cpuUsageHistory"
    :cpu-temp-history="cpuTempHistory"
    :ram-usage-history="ramUsageHistory"
    :rx-speed-history="rxSpeedHistory"
    :tx-speed-history="txSpeedHistory"
  />
</KeepAlive>

<KeepAlive>
  <QBittorrentView
    v-show="activeTab === 'qbittorrent'"
    :active="activeTab === 'qbittorrent'"
  />
</KeepAlive>

<KeepAlive>
  <UpsView
    v-show="activeTab === 'ups'"
    :ups="ups"
    :loading="upsLoading"
    :battery-percent-history="batteryPercentHistory"
    :cell-delta-history="cellDeltaHistory"
    :cell1-history="cell1History"
    :cell2-history="cell2History"
    :cell3-history="cell3History"
    :cell4-history="cell4History"
    :error="upsError"
  />
</KeepAlive>

<KeepAlive>
  <ProcessesView
    v-show="activeTab === 'processes'"
    :active="activeTab === 'processes'"
  />
</KeepAlive>

<KeepAlive>
  <SystemDetailsView
    v-show="activeTab === 'system'"
    :system-data="systemData"
  />
</KeepAlive>

    <NotificationsView
      v-if="activeTab === 'notifications'"
      :items="notifications.items.value"
      :has-more="notifications.hasMore.value"
      :loaded="notifications.loaded.value"
      :loading="notifications.loading.value"
      :error="notifications.error.value"
      :new-since="notifications.newSince.value"
      @load-more="notifications.loadMore"
      @remove="notifications.remove"
      @clear="notifications.clear"
    />

    <DeviceSettings v-if="!isTelegramApp && activeTab === 'system'" />

    <BottomNav v-model="activeTab" />
  </div>
</template>