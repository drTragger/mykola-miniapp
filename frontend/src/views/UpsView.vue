<script setup>
import { computed } from 'vue'
import { fetchUps, fetchUpsHistory } from '../api/monitoring'
import batteryImage from '../assets/battery.webp'
import ErrorBox from '../components/ErrorBox.vue'
import MetricCard from '../components/MetricCard.vue'
import ProgressLine from '../components/ProgressLine.vue'
import StatTile from '../components/StatTile.vue'
import UpsCells from '../components/ups/UpsCells.vue'
import UpsHistory from '../components/ups/UpsHistory.vue'
import UpsStatus from '../components/ups/UpsStatus.vue'
import { useResource } from '../composables/useResource'
import { formatNumber } from '../utils/formatters'

const { data: ups, error, refresh: refreshUps } = useResource(fetchUps, 10000)
const { data: history, refresh: refreshHistory } = useResource(fetchUpsHistory, 60000)
defineExpose({ refresh: () => Promise.all([refreshUps(), refreshHistory()]) })

// Without a connection the old numbers would only mislead.
const snapshot = computed(() =>
  ups.value?.hasData && ups.value.status.level !== 'offline' ? ups.value.data : null
)

const known = (text) => (text && text !== '—' ? text : '')
const remaining = computed(() => {
  const { timeToChargeText, timeToDischargeText } = snapshot.value
  if (known(timeToChargeText)) return `До повного заряду: ${timeToChargeText}`
  if (known(timeToDischargeText)) return `Вистачить на: ${timeToDischargeText}`
  return ''
})
const capacity = computed(() => {
  const { remainingMAh, fullCapacityMAh } = snapshot.value
  return fullCapacityMAh > 0 ? `${remainingMAh} / ${fullCapacityMAh} мА·год` : `${remainingMAh} мА·год`
})
</script>

<template>
  <section class="space-y-3">
    <ErrorBox :message="error" />
    <div v-if="!ups && !error" class="card animate-pulse p-4 text-sm text-white/60">Завантаження UPS...</div>
    <UpsStatus v-if="ups" :ups="ups" />

    <template v-if="snapshot">
      <div class="card space-y-4 p-4">
        <div class="flex items-center gap-4">
          <img :src="batteryImage" alt="" class="h-16 w-16 shrink-0 object-contain" />
          <div class="min-w-0">
            <div class="eyebrow">UPS HAT (E)</div>
            <div class="text-2xl font-bold text-white sm:text-3xl">{{ snapshot.batteryPercent }}%</div>
            <div class="mt-1 text-sm text-white/50">{{ capacity }}</div>
          </div>
        </div>
        <ProgressLine :value="snapshot.batteryPercent" label="Заряд UPS" bar-class="bg-emerald-400" />
        <div v-if="remaining" class="text-sm text-violet-200">{{ remaining }}</div>
        <div class="flex flex-wrap gap-2 text-xs text-white/70">
          <span
            v-for="text in [snapshot.modeText, snapshot.powerSourceText, snapshot.chargeText]"
            :key="text"
            class="rounded-full border border-white/10 bg-white/5 px-3 py-1.5"
            >{{ text }}</span
          >
        </div>
      </div>

      <div class="grid grid-cols-2 gap-3">
        <MetricCard
          label="Живлення"
          :value="formatNumber(snapshot.vbusVoltageV, 2, ' В')"
          :subvalue="`${formatNumber(snapshot.vbusCurrentA, 2, ' А')} · ${formatNumber(snapshot.vbusPowerW, 1, ' Вт')}`"
        />
        <MetricCard
          label="Батарея"
          :value="formatNumber(snapshot.batteryVoltageV, 2, ' В')"
          :subvalue="formatNumber(snapshot.batteryCurrentA, 2, ' А')"
        />
      </div>

      <UpsCells :snapshot="snapshot" />
    </template>

    <UpsHistory v-if="history?.length" :points="history" />

    <div v-if="snapshot" class="grid grid-cols-2 gap-3">
      <StatTile label="Звʼязок" :value="snapshot.commText || '—'" />
      <StatTile label="Прошивка" :value="snapshot.firmwareText || '—'" />
    </div>
  </section>
</template>
