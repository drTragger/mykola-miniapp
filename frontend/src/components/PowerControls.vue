<script setup>
import { ref } from 'vue'
import { sendPowerAction } from '../api/power'
import { login } from '../api/auth'

const tg = window.Telegram?.WebApp

const busy = ref(false)
const message = ref('')
const error = ref('')

function confirmAction(text) {
  return new Promise((resolve) => {
    if (tg?.showConfirm) {
      tg.showConfirm(text, (ok) => resolve(Boolean(ok)))
    } else {
      resolve(window.confirm(text))
    }
  })
}

async function run(action, confirmText, doneText) {
  if (busy.value) return

  message.value = ''
  error.value = ''

  if (!(await confirmAction(confirmText))) return

  busy.value = true
  try {
    // Outside Telegram the server wants a fresh Face ID check for power actions.
    if (!tg?.initData && !import.meta.env.DEV) await login()
    await sendPowerAction(action)
    message.value = doneText
  } catch (err) {
    console.error(err)
    error.value = err.message || 'Не вдалося виконати команду'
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
  <div class="rounded-2xl border border-white/10 bg-white/[0.03] p-3 mt-3">
    <div class="text-xs text-white/40 mb-3">Керування живленням</div>

    <div class="grid grid-cols-2 gap-2">
      <button
        type="button"
        class="rounded-xl border border-yellow-500/20 bg-yellow-500/10 px-3 py-2 text-sm text-yellow-300 disabled:opacity-50"
        :disabled="busy"
        @click="reboot"
      >
        🔄 Перезавантажити
      </button>
      <button
        type="button"
        class="rounded-xl border border-red-500/20 bg-red-500/10 px-3 py-2 text-sm text-red-300 disabled:opacity-50"
        :disabled="busy"
        @click="poweroff"
      >
        ⏻ Вимкнути
      </button>
    </div>

    <div v-if="message" class="mt-3 text-sm text-green-300">{{ message }}</div>
    <div v-if="error" class="mt-3 text-sm text-red-300">{{ error }}</div>
  </div>
</template>
