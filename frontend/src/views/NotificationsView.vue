<script setup>
defineProps({
  items: { type: Array, required: true },
  loaded: { type: Boolean, default: false },
  error: { type: String, default: '' }
})
const emit = defineEmits(['remove', 'clear'])

const format = new Intl.DateTimeFormat('uk', {
  day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit'
})

function clearAll() {
  if (window.confirm('Видалити всі сповіщення?')) emit('clear')
}
</script>

<template>
  <section class="bg-panel rounded-3xl border border-white/10 shadow-custom p-4">
    <div class="flex items-center justify-between min-h-11">
      <h2 class="font-semibold">Сповіщення</h2>
      <button v-if="items.length" type="button" class="text-sm text-red-300 px-2 py-2.5" @click="clearAll">
        Видалити всі
      </button>
    </div>

    <div v-if="error" role="alert" class="text-sm text-red-300 mb-2">{{ error }}</div>

    <ul v-if="items.length" class="divide-y divide-white/10">
      <li v-for="item in items" :key="item.id" class="flex items-start gap-2 py-3">
        <div class="min-w-0 flex-1">
          <div class="text-sm font-semibold">{{ item.title }}</div>
          <div class="text-sm text-white/70 whitespace-pre-line [overflow-wrap:anywhere]">{{ item.body }}</div>
          <div class="text-xs text-white/40 mt-1">{{ format.format(item.createdAt * 1000) }}</div>
        </div>
        <button
          type="button"
          class="shrink-0 w-11 h-11 rounded-xl text-white/50"
          :aria-label="`Видалити: ${item.title}`"
          @click="emit('remove', item.id)"
        >
          <i class="pi pi-trash"></i>
        </button>
      </li>
    </ul>
    <p v-else-if="loaded" class="py-6 text-center text-sm text-white/50">Сповіщень поки немає</p>
  </section>
</template>
