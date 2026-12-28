<script setup>
import { computed, defineAsyncComponent, onBeforeUnmount, onMounted, ref, useTemplateRef } from 'vue'
import { fetchMetrics, fetchSystem, fetchUpsBattery } from './api/monitoring'
import AppHeader from './components/AppHeader.vue'
import BottomNav from './components/BottomNav.vue'
import DeviceHero from './components/DeviceHero.vue'
import { useNotifications } from './composables/useNotifications'
import { useResource } from './composables/useResource'
import { telegram } from './telegram'
import { formatClock, formatDuration } from './utils/formatters'
import NotificationsView from './views/NotificationsView.vue'
import OverviewView from './views/OverviewView.vue'

const VIEWS = {
  overview: OverviewView,
  ups: defineAsyncComponent(() => import('./views/UpsView.vue')),
  qbittorrent: defineAsyncComponent(() => import('./views/TorrentsView.vue')),
  processes: defineAsyncComponent(() => import('./views/ProcessesView.vue')),
  system: defineAsyncComponent(() => import('./views/SystemView.vue'))
}
const NOTIFICATIONS = 'notifications'

const activeTab = ref('overview')
const view = useTemplateRef('view')
const notifications = useNotifications(computed(() => activeTab.value === NOTIFICATIONS))

const { data: metrics, error: metricsError, refresh: refreshMetrics } = useResource(fetchMetrics, 5000)
const { data: battery, refresh: refreshBattery } = useResource(fetchUpsBattery, 30000)
const hostname = ref('mykola-1')
const refreshing = ref(false)

const uptime = computed(() => formatDuration(metrics.value?.overview.uptimeSeconds))
const updatedAt = computed(() =>
  metrics.value
    ? `Оновлено: ${formatClock(metrics.value.collectedAt)}`
    : metricsError.value || 'Завантаження...'
)

async function refreshAll() {
  refreshing.value = true
  await Promise.all([refreshMetrics(), refreshBattery(), view.value?.refresh?.()])
  refreshing.value = false
}

// Opened from a notification: "/?tab=..." on a cold start, a message when already open.
function openTab(url) {
  const tab = new URL(url, location.origin).searchParams.get('tab')
  if (tab in VIEWS || tab === NOTIFICATIONS) activeTab.value = tab
}

function onWorkerMessage(event) {
  if (event.data?.type === 'open') openTab(event.data.url)
}

function fitTelegram() {
  telegram.ready()
  telegram.expand()
  const top = telegram.contentSafeAreaInset?.top ?? telegram.safeAreaInset?.top ?? 0
  const { style } = document.documentElement
  style.setProperty('--tg-safe-top', `${top}px`)
  style.setProperty('--tg-extra-top', top > 0 ? '16px' : '0px')
}

onMounted(() => {
  if (telegram) fitTelegram()
  if (new URLSearchParams(location.search).has('tab')) {
    openTab(location.href)
    history.replaceState(null, '', '/' + location.hash)
  }
  navigator.serviceWorker?.addEventListener('message', onWorkerMessage)
  fetchSystem()
    .then(({ system }) => (hostname.value = system.hostname || hostname.value))
    .catch(console.error)
})
onBeforeUnmount(() => navigator.serviceWorker?.removeEventListener('message', onWorkerMessage))
</script>

<template>
  <div class="app-shell mx-auto max-w-[920px] space-y-4 px-4 pb-32">
    <AppHeader :unread="notifications.unread.value" @open-notifications="activeTab = NOTIFICATIONS" />

    <DeviceHero
      v-if="activeTab !== NOTIFICATIONS"
      :title="hostname"
      :subtitle="updatedAt"
      :online="!metricsError"
      :loaded="Boolean(metrics || metricsError)"
      :uptime="uptime"
      :battery-percent="battery?.batteryPercent ?? null"
      :ups-offline="Boolean(battery?.offline)"
      :refreshing="refreshing"
      @refresh="refreshAll"
    />

    <!-- KeepAlive keeps filters and scrolled lists; hidden views stop polling.
         The key matters: with v-if all views would otherwise share one cache entry. -->
    <KeepAlive>
      <component
        :is="VIEWS[activeTab]"
        v-if="activeTab !== NOTIFICATIONS"
        :key="activeTab"
        ref="view"
        v-bind="activeTab === 'overview' ? { metrics } : {}"
      />
    </KeepAlive>

    <NotificationsView
      v-if="activeTab === NOTIFICATIONS"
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

    <BottomNav v-model="activeTab" />
  </div>
</template>
