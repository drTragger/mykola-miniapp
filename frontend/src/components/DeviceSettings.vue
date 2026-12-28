<script setup>
import { onMounted, ref } from 'vue'
import { fetchDevices, logout, logoutOthers, removeDevice } from '../api/auth'
import { disablePush, enablePush, getSubscription, pushSupported, testPush } from '../api/push'
import { formatUnixTime } from '../utils/formatters'

const supported = pushSupported()
const pushEnabled = ref(false)
const devices = ref([])
const busy = ref(false)
const message = ref('')
const error = ref('')

async function loadPushState() {
  if (supported) pushEnabled.value = Boolean(await getSubscription().catch(() => null))
}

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
    await loadPushState()
    busy.value = false
  }
}

const showLogin = () => window.dispatchEvent(new Event('auth-required'))

async function signOut() {
  // Otherwise a signed-out phone would keep receiving download names.
  if (supported) await disablePush()
  await logout()
  showLogin()
}

async function loadDevices() {
  devices.value = await fetchDevices()
}

const deviceName = (device) => device.name || 'Пристрій'

function remove(device) {
  const warning = device.current ? ' Ти вийдеш із застосунку на цьому пристрої.' : ''
  if (!window.confirm(`Видалити passkey «${deviceName(device)}»?${warning}`)) return
  run(async () => {
    await removeDevice(device.id)
    if (device.current) return showLogin()
    await loadDevices()
  }, 'Passkey видалено')
}

function signOutOthers() {
  if (!window.confirm('Вийти на всіх інших пристроях?')) return
  run(logoutOthers, 'На інших пристроях доведеться увійти знову')
}

onMounted(() => {
  loadPushState()
  loadDevices().catch((err) => {
    console.error(err)
    error.value = err.message
  })
})

const button = 'rounded-xl border border-white/10 bg-white/5 px-3 py-2.5 text-sm disabled:opacity-50'
</script>

<template>
  <section class="card space-y-5 p-4">
    <div class="space-y-3">
      <h2 class="font-semibold">Сповіщення</h2>
      <p v-if="!supported" class="text-sm text-white/60">
        Щоб отримувати сповіщення на iPhone, додай застосунок на початковий екран і відкрий його звідти.
      </p>
      <template v-else>
        <p class="text-sm text-white/60">
          {{
            pushEnabled
              ? 'Сповіщення на цьому пристрої увімкнено.'
              : 'Завантаження, нові серії й фільми, запити та стан UPS.'
          }}
        </p>
        <div class="flex flex-wrap gap-2">
          <button
            v-if="!pushEnabled"
            type="button"
            :class="button"
            :disabled="busy"
            @click="run(enablePush, 'Готово')"
          >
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
    </div>

    <div class="space-y-3">
      <h2 class="font-semibold">Вхід</h2>
      <ul v-if="devices.length" class="space-y-2">
        <li v-for="device in devices" :key="device.id" class="tile flex items-center gap-3 py-1 pl-3 pr-1">
          <div class="min-w-0 flex-1 text-sm">
            <div>
              {{ deviceName(device) }}
              <span v-if="device.current" class="text-xs text-green-300">· цей вхід</span>
            </div>
            <div class="text-xs text-white/50">
              Додано {{ formatUnixTime(device.createdAt)
              }}<template v-if="device.lastUsedAt">, вхід {{ formatUnixTime(device.lastUsedAt) }}</template>
            </div>
          </div>
          <button
            v-if="devices.length > 1"
            type="button"
            class="h-11 w-11 shrink-0 text-white/50"
            :aria-label="`Видалити passkey: ${deviceName(device)}`"
            :disabled="busy"
            @click="remove(device)"
          >
            <i class="pi pi-trash text-sm"></i>
          </button>
          <div v-else class="h-11"></div>
        </li>
      </ul>
      <div class="flex flex-wrap gap-2">
        <button type="button" :class="button" :disabled="busy" @click="signOutOthers">
          Вийти на інших пристроях
        </button>
        <button type="button" :class="button" :disabled="busy" @click="run(signOut)">Вийти</button>
      </div>
    </div>

    <div v-if="message" class="text-sm text-green-300">{{ message }}</div>
    <div v-if="error" role="alert" class="text-sm text-red-300">{{ error }}</div>
  </section>
</template>
