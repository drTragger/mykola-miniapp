<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import NotificationCard from '../components/NotificationCard.vue'
import { confirmAction } from '../telegram'

const props = defineProps({
  items: { type: Array, required: true },
  hasMore: { type: Boolean, default: false },
  loaded: { type: Boolean, default: false },
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
  newSince: { type: Number, default: 0 }
})
const emit = defineEmits(['remove', 'clear', 'load-more'])

const dayName = new Intl.DateTimeFormat('uk', { weekday: 'long', day: 'numeric', month: 'long' })
const oldDayName = new Intl.DateTimeFormat('uk', { day: 'numeric', month: 'long', year: 'numeric' })

function dayLabel(date) {
  const today = new Date()
  const yesterday = new Date()
  yesterday.setDate(today.getDate() - 1)
  if (date.toDateString() === today.toDateString()) return 'Сьогодні'
  if (date.toDateString() === yesterday.toDateString()) return 'Вчора'
  return (date.getFullYear() === today.getFullYear() ? dayName : oldDayName).format(date)
}

const days = computed(() => {
  const groups = []
  for (const item of props.items) {
    const date = new Date(item.createdAt * 1000)
    const key = date.toDateString()
    if (groups.at(-1)?.key !== key) groups.push({ key, label: dayLabel(date), items: [] })
    groups.at(-1).items.push(item)
  }
  return groups
})

// Fetch the next page shortly before the end of the list becomes visible.
const sentinel = ref(null)
let observer

async function watchEnd() {
  await nextTick()
  observer?.disconnect()
  // Observing again reports the current state, so a short page keeps loading.
  // After an error the button is used instead, to avoid a retry loop.
  if (sentinel.value && !props.error) observer?.observe(sentinel.value)
}

onMounted(() => {
  observer = new IntersectionObserver(([entry]) => entry.isIntersecting && emit('load-more'), {
    rootMargin: '0px 0px 600px 0px'
  })
  watchEnd()
})
onBeforeUnmount(() => observer?.disconnect())
watch(() => [props.items.length, props.hasMore, props.error], watchEnd)

async function clearAll() {
  if (await confirmAction('Видалити всі сповіщення?')) emit('clear')
}
</script>

<template>
  <section>
    <div class="flex items-center justify-between min-h-11">
      <h2 class="text-xl font-bold">Сповіщення</h2>
      <button v-if="items.length" type="button" class="text-sm text-white/60 px-2 py-2.5" @click="clearAll">
        Видалити всі
      </button>
    </div>

    <div v-for="day in days" :key="day.key" class="mt-3">
      <h3 class="mb-2 text-sm text-white/50 first-letter:uppercase">{{ day.label }}</h3>
      <ul class="space-y-2">
        <NotificationCard
          v-for="item in day.items"
          :key="item.id"
          :item="item"
          :is-new="item.id > newSince"
          @remove="emit('remove', $event)"
        />
      </ul>
    </div>

    <div v-if="error" role="alert" class="mt-3 text-center text-sm text-red-300">
      {{ error }}
      <button v-if="hasMore" type="button" class="px-2 py-2.5 underline" @click="emit('load-more')">
        Ще раз
      </button>
    </div>

    <div v-if="hasMore" ref="sentinel" class="h-14 flex items-center justify-center text-white/40">
      <i v-if="loading" class="pi pi-spin pi-spinner" aria-label="Завантаження"></i>
    </div>

    <div v-if="loaded && !items.length" class="py-16 text-center">
      <i class="pi pi-bell text-3xl text-white/25"></i>
      <p class="mt-3 text-white/60">Поки тихо</p>
      <p class="mt-1 text-sm text-white/40">Тут з'являться нові серії, фільми й попередження від Миколи.</p>
    </div>
    <div v-else-if="!loaded && !error" class="py-16 text-center text-white/40">
      <i class="pi pi-spin pi-spinner text-2xl" aria-label="Завантаження"></i>
    </div>
  </section>
</template>
