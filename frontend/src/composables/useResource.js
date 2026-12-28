import { ref, shallowRef } from 'vue'
import { usePolling } from './usePolling'

// Keeps the latest answer of fetcher. After an error the previous data stays.
export function useResource(fetcher, interval) {
  const data = shallowRef(null)
  const error = ref('')

  const refresh = usePolling(async () => {
    try {
      data.value = await fetcher()
      error.value = ''
    } catch (err) {
      console.error(err)
      error.value = err.message
    }
  }, interval)

  return { data, error, refresh }
}
