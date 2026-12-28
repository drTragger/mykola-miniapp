<script setup>
import { ref } from 'vue'
import { login, register } from '../api/auth'
import mykolaImage from '../assets/mykola-1.webp'

const emit = defineEmits(['done'])

const adding = ref(false)
const code = ref('')
const busy = ref(false)
const error = ref('')

async function run(action) {
  if (busy.value) return
  busy.value = true
  error.value = ''
  try {
    await action()
    emit('done')
  } catch (err) {
    console.error(err)
    error.value = err.message || 'Не вдалося увійти'
  } finally {
    busy.value = false
  }
}

function toggle() {
  adding.value = !adding.value
  error.value = ''
}
</script>

<template>
  <div class="min-h-screen flex items-center justify-center px-4">
    <div class="max-w-md w-full bg-panel rounded-3xl border border-white/10 shadow-custom p-6 text-center">
      <img :src="mykolaImage" alt="" class="w-20 h-20 mx-auto rounded-2xl mb-4" />
      <h1 class="text-xl font-semibold mb-5">Mykola Hub</h1>

      <form v-if="adding" class="space-y-3" @submit.prevent="run(() => register(code))">
        <label for="setup-code" class="block text-sm text-white/60">Одноразовий код із сервера</label>
        <input
          id="setup-code"
          v-model="code"
          required
          autocomplete="off"
          autocapitalize="characters"
          spellcheck="false"
          placeholder="XXXX-XXXX-XXXX-XXXX"
          class="w-full rounded-xl bg-white/5 border border-white/10 px-3 py-3 text-base text-center uppercase"
        />
        <button
          type="submit"
          :disabled="busy"
          class="w-full rounded-xl bg-primary text-background px-4 py-3 font-semibold disabled:opacity-50"
        >
          Додати пристрій
        </button>
      </form>

      <button
        v-else
        type="button"
        :disabled="busy"
        class="w-full rounded-xl bg-primary text-background px-4 py-3 font-semibold disabled:opacity-50"
        @click="run(login)"
      >
        Увійти з Face ID
      </button>

      <div v-if="error" role="alert" class="mt-3 text-sm text-red-300">{{ error }}</div>

      <button type="button" class="mt-3 px-3 py-2 text-sm text-white/60" @click="toggle">
        {{ adding ? 'Назад до входу' : 'Додати цей пристрій' }}
      </button>
    </div>
  </div>
</template>
