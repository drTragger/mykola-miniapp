import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { apiDelete, apiGet } from '../api/client'

const SEEN_KEY = 'notifications-seen'

// The list lives on the server and is loaded page by page. While the page is
// closed only a small unread counter is polled. Read state is per device.
export function useNotifications(isOpen) {
  const items = ref([])
  const hasMore = ref(false)
  const loaded = ref(false)
  const loading = ref(false)
  const error = ref('')
  const unread = ref(0)
  // Entries above this id get the "new" mark until the page is reopened.
  const newSince = ref(0)
  let seenId = Number(localStorage.getItem(SEEN_KEY)) || 0
  // Bumped on reload, so a page requested before it is not appended to the new list.
  let generation = 0
  let timer

  function markSeen() {
    const newest = items.value[0]?.id ?? 0
    if (newest > seenId) {
      seenId = newest
      localStorage.setItem(SEEN_KEY, String(newest))
    }
    unread.value = 0
  }

  // Puts new entries on top and keeps the pages already scrolled through.
  async function loadNewest() {
    const page = await apiGet('/api/notifications')
    const newest = items.value[0]?.id ?? 0
    const fresh = page.items.filter((item) => item.id > newest)
    const gap = fresh.length === page.items.length && page.hasMore

    if (!loaded.value || gap) {
      items.value = page.items
      hasMore.value = page.hasMore
    } else if (fresh.length) {
      items.value = [...fresh, ...items.value]
    }
    loaded.value = true
    markSeen()
  }

  async function refresh() {
    if (document.hidden) return
    try {
      const { count, latestId } = await apiGet(`/api/notifications/unread?after=${seenId}`)
      if (!isOpen.value) {
        unread.value = count
      } else if (!loaded.value || latestId > (items.value[0]?.id ?? 0)) {
        await loadNewest()
      }
      error.value = ''
    } catch (err) {
      console.error(err)
      error.value = 'Не вдалося завантажити сповіщення'
    }
  }

  async function loadMore() {
    if (loading.value || !hasMore.value) return
    loading.value = true
    error.value = ''
    const started = generation
    try {
      const page = await apiGet(`/api/notifications?before=${items.value.at(-1).id}`)
      if (started !== generation) return
      items.value = [...items.value, ...page.items]
      hasMore.value = page.hasMore
    } catch (err) {
      console.error(err)
      error.value = 'Не вдалося завантажити старіші сповіщення'
    } finally {
      loading.value = false
    }
  }

  async function reload() {
    generation++
    loaded.value = false
    items.value = []
    hasMore.value = false
    await refresh()
  }

  async function remove(id) {
    try {
      await apiDelete(`/api/notifications/${id}`)
      // Without a last item there is no cursor for the next page.
      if (items.value.length === 1 && hasMore.value) return reload()
      items.value = items.value.filter((item) => item.id !== id)
    } catch (err) {
      console.error(err)
      error.value = 'Не вдалося видалити'
    }
  }

  async function clear() {
    try {
      await apiDelete(`/api/notifications?upTo=${items.value[0].id}`)
      await reload()
    } catch (err) {
      console.error(err)
      error.value = 'Не вдалося видалити'
    }
  }

  function onMessage(event) {
    if (event.data?.type === 'notifications-changed') refresh()
  }

  watch(isOpen, (open) => {
    if (!open) return
    newSince.value = seenId
    window.scrollTo(0, 0)
    reload()
  })

  onMounted(() => {
    if (!isOpen.value) refresh()
    timer = setInterval(refresh, 30000)
    document.addEventListener('visibilitychange', refresh)
    navigator.serviceWorker?.addEventListener('message', onMessage)
  })
  onBeforeUnmount(() => {
    clearInterval(timer)
    document.removeEventListener('visibilitychange', refresh)
    navigator.serviceWorker?.removeEventListener('message', onMessage)
  })

  return { items, hasMore, loaded, loading, error, unread, newSince, loadMore, remove, clear }
}
