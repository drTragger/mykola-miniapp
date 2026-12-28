<script setup>
import { onMounted, ref } from 'vue'
import { logout } from '../api/auth'
import { disablePush, enablePush, getSubscription, pushSupported, testPush } from '../api/push'

const supported = pushSupported()
const enabled = ref(false)
const busy = ref(false)
const message = ref('')
const error = ref('')

async function run(action, done = '') {
  if (busy.value) return
  busy.value = true
  message.value = ''
  error.value = ''
  try {
    await action()
    message.value = done
  } catch (err) {
    console.error(err)
    error.value = err.message || 'Щось пішло не так'
  } finally {
    if (supported) enabled.value = Boolean(await getSubscription().catch(() => null))
    busy.value = false
  }
}

async function signOut() {
  // Otherwise a signed-out phone would keep receiving download names.
  if (supported) await disablePush()
  await logout()
  window.dispatchEvent(new Event('auth-required'))
}

onMounted(async () => {
  if (supported) enabled.value = Boolean(await getSubscription().catch(() => null))
})

const button = 'rounded-xl border border-white/10 bg-white/5 px-3 py-2.5 text-sm disabled:opacity-50'
</script>

<template>
  <section class="bg-panel rounded-3xl border border-white/10 shadow-custom p-4 space-y-3">
    <h2 class="font-semibold">Цей пристрій</h2>

    <p v-if="!supported" class="text-sm text-white/60">
      Щоб отримувати сповіщення на iPhone, додай застосунок на початковий екран і відкрий його звідти.
    </p>
    <template v-else>
      <p class="text-sm text-white/60">
        {{ enabled ? 'Сповіщення на цьому пристрої увімкнено.' : 'Завантаження, нові серії й фільми, запити та стан UPS.' }}
      </p>
      <div class="flex flex-wrap gap-2">
        <button v-if="!enabled" type="button" :class="button" :disabled="busy" @click="run(enablePush, 'Готово')">
          Увімкнути сповіщення
        </button>
        <template v-else>
          <button type="button" :class="button" :disabled="busy" @click="run(testPush, 'Надіслано')">
            Надіслати тестове
          </button>
          <button type="button" :class="button" :disabled="busy" @click="run(disablePush)">
            Вимкнути сповіщення
          </button>
        </template>
      </div>
    </template>

    <button type="button" :class="button" :disabled="busy" @click="run(signOut)">Вийти</button>

    <div v-if="message" class="text-sm text-green-300">{{ message }}</div>
    <div v-if="error" role="alert" class="text-sm text-red-300">{{ error }}</div>
  </section>
</template>
