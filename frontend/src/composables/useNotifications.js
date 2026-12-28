import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { apiDelete, apiGet } from '../api/client'

const SEEN_KEY = 'notifications-seen'

// Read state is per device; the list itself lives on the server.
export function useNotifications(isOpen) {
  const items = ref([])
  const loaded = ref(false)
  const error = ref('')
  const seenId = ref(Number(localStorage.getItem(SEEN_KEY)) || 0)
  const unread = computed(() => items.value.filter((item) => item.id > seenId.value).length)
  let timer

  function markSeen() {
    const newest = items.value[0]?.id ?? 0
    if (isOpen.value && newest > seenId.value) {
      seenId.value = newest
      localStorage.setItem(SEEN_KEY, String(newest))
    }
  }

  async function load() {
    if (document.hidden) return
    try {
      items.value = (await apiGet('/api/notifications')).items
      loaded.value = true
      error.value = ''
      markSeen()
    } catch (err) {
      console.error(err)
      error.value = 'Не вдалося завантажити сповіщення'
    }
  }

  async function change(url) {
    try {
      await apiDelete(url)
    } catch (err) {
      console.error(err)
      await load()
      error.value = 'Не вдалося видалити'
      return
    }
    await load()
  }

  const remove = (id) => change(`/api/notifications/${id}`)
  const clear = () => change(`/api/notifications?upTo=${items.value[0].id}`)

  function onMessage(event) {
    if (event.data?.type === 'notifications-changed') load()
  }

  watch(isOpen, (open) => {
    if (open) load()
  })

  onMounted(() => {
    load()
    timer = setInterval(load, 30000)
    document.addEventListener('visibilitychange', load)
    navigator.serviceWorker?.addEventListener('message', onMessage)
  })
  onBeforeUnmount(() => {
    clearInterval(timer)
    document.removeEventListener('visibilitychange', load)
    navigator.serviceWorker?.removeEventListener('message', onMessage)
  })

  return { items, loaded, error, unread, remove, clear }
}
