import { onActivated, onBeforeUnmount, onDeactivated, onMounted } from 'vue'

// Calls load right away and then every interval, but only while the component
// is on screen: not in a hidden tab of the app and not in the background.
export function usePolling(load, interval) {
  let timer
  let shown = false
  let running = null

  // A slow answer must not pile up requests.
  function refresh() {
    running ??= Promise.resolve()
      .then(load)
      .catch(console.error)
      .finally(() => (running = null))
    return running
  }

  function update() {
    const wanted = shown && !document.hidden
    if (wanted && !timer) {
      refresh()
      timer = setInterval(refresh, interval)
    } else if (!wanted && timer) {
      clearInterval(timer)
      timer = undefined
    }
  }

  function show() {
    shown = true
    update()
  }

  function hide() {
    shown = false
    update()
  }

  onMounted(() => {
    document.addEventListener('visibilitychange', update)
    show()
  })
  onActivated(show)
  onDeactivated(hide)
  onBeforeUnmount(() => {
    document.removeEventListener('visibilitychange', update)
    hide()
  })

  return refresh
}
