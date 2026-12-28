<script setup>
import { ref } from 'vue'
import { sendPowerAction } from '../api/power'
import { confirmAction } from '../telegram'

const busy = ref(false)
const message = ref('')
const error = ref('')

async function run(action, question, done) {
  message.value = ''
  error.value = ''
  if (!(await confirmAction(question))) return

  busy.value = true
  try {
    await sendPowerAction(action)
    // Stays busy: the host is going down.
    message.value = done
  } catch (err) {
    console.error(err)
    error.value = err.message
    busy.value = false
  }
}

const reboot = () =>
  run('reboot', 'Перезавантажити Миколу?', 'Перезавантаження... Застосунок буде недоступний 1–2 хв.')

const poweroff = () =>
  run(
    'poweroff',
    'Вимкнути Миколу? Увімкнути його можна буде лише вручну.',
    'Вимкнення... Микола більше не відповідатиме.'
  )
</script>

<template>
  <section class="card p-4">
    <h2 class="eyebrow mb-3">Керування живленням</h2>
    <div class="grid grid-cols-2 gap-2">
      <button
        type="button"
        class="rounded-xl border border-yellow-500/20 bg-yellow-500/10 px-3 py-2.5 text-sm text-yellow-300 disabled:opacity-50"
        :disabled="busy"
        @click="reboot"
      >
        🔄 Перезавантажити
      </button>
      <button
        type="button"
        class="rounded-xl border border-red-500/20 bg-red-500/10 px-3 py-2.5 text-sm text-red-300 disabled:opacity-50"
        :disabled="busy"
        @click="poweroff"
      >
        ⏻ Вимкнути
      </button>
    </div>
    <div v-if="message" class="mt-3 text-sm text-green-300">{{ message }}</div>
    <div v-if="error" role="alert" class="mt-3 text-sm text-red-300">{{ error }}</div>
  </section>
</template>
