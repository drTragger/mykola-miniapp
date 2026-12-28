<script setup>
import { onBeforeUnmount, onMounted, ref } from 'vue'
import App from './App.vue'
import LoginView from './views/LoginView.vue'
import { isAuthenticated } from './api/auth'
import { inTelegram } from './telegram'

// Telegram and the dev server authenticate with request headers instead of a session.
const headerAuth = inTelegram || import.meta.env.DEV
const state = ref(headerAuth ? 'app' : 'loading')

async function check() {
  state.value = 'loading'
  try {
    state.value = (await isAuthenticated()) ? 'app' : 'login'
  } catch (error) {
    console.error(error)
    state.value = 'offline'
  }
}

function onAuthRequired() {
  if (!headerAuth) state.value = 'login'
}

onMounted(() => {
  window.addEventListener('auth-required', onAuthRequired)
  if (!headerAuth) check()
})
onBeforeUnmount(() => window.removeEventListener('auth-required', onAuthRequired))
</script>

<template>
  <App v-if="state === 'app'" />
  <LoginView v-else-if="state === 'login'" @done="state = 'app'" />
  <div v-else class="min-h-screen flex flex-col items-center justify-center gap-4 text-white/60">
    <template v-if="state === 'offline'">
      <div>Микола не відповідає</div>
      <button type="button" class="rounded-xl bg-primary/20 text-primary px-4 py-2" @click="check">
        Спробувати ще раз
      </button>
    </template>
    <i v-else class="pi pi-spin pi-spinner text-2xl"></i>
  </div>
</template>
