import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createApp, h, KeepAlive, nextTick, ref } from 'vue'
import { apiPost } from '../src/api/client'
import { usePolling } from '../src/composables/usePolling'

let hidden = false
Object.defineProperty(document, 'hidden', { get: () => hidden })

function setHidden(value) {
  hidden = value
  document.dispatchEvent(new Event('visibilitychange'))
}

describe('usePolling', () => {
  let app
  let load
  let shown

  beforeEach(() => {
    vi.useFakeTimers()
    hidden = false
    load = vi.fn(async () => {})
    shown = ref(true)
    const Child = { setup: () => (usePolling(load, 1000), () => h('p')) }
    app = createApp(() => h(KeepAlive, () => (shown.value ? h(Child) : null)))
    app.mount(document.createElement('div'))
  })
  afterEach(() => {
    app.unmount()
    vi.useRealTimers()
  })

  it('loads at once and then regularly', async () => {
    await vi.advanceTimersByTimeAsync(2500)
    expect(load).toHaveBeenCalledTimes(3)
  })

  it('stops in the background and catches up on return', async () => {
    await vi.advanceTimersByTimeAsync(0)
    setHidden(true)
    await vi.advanceTimersByTimeAsync(5000)
    expect(load).toHaveBeenCalledTimes(1)
    setHidden(false)
    await vi.advanceTimersByTimeAsync(0)
    expect(load).toHaveBeenCalledTimes(2)
  })

  it('stops while its tab is closed, also when the app is shown again', async () => {
    await vi.advanceTimersByTimeAsync(0)
    shown.value = false
    await nextTick()
    setHidden(true)
    setHidden(false)
    await vi.advanceTimersByTimeAsync(5000)
    expect(load).toHaveBeenCalledTimes(1)
    shown.value = true
    await nextTick()
    await vi.advanceTimersByTimeAsync(0)
    expect(load).toHaveBeenCalledTimes(2)
  })

  it('does not pile up slow requests or keep running after unmount', async () => {
    load.mockImplementation(() => new Promise((resolve) => setTimeout(resolve, 3500)))
    await vi.advanceTimersByTimeAsync(4100)
    expect(load).toHaveBeenCalledTimes(2)
    app.unmount()
    await vi.advanceTimersByTimeAsync(9000)
    expect(load).toHaveBeenCalledTimes(2)
  })
})

describe('api client', () => {
  const answer = (status, body) => vi.stubGlobal('fetch', async () => new Response(body, { status }))
  afterEach(() => vi.unstubAllGlobals())

  it('shows the reason the server gives', async () => {
    answer(409, '{"error":"процес критичний"}')
    await expect(apiPost('/x')).rejects.toMatchObject({ message: 'процес критичний', status: 409 })
  })

  it('copes with a page instead of JSON and with no network', async () => {
    answer(502, '<html>')
    await expect(apiPost('/x')).rejects.toThrow('502')
    vi.stubGlobal('fetch', async () => {
      throw new TypeError('failed')
    })
    await expect(apiPost('/x')).rejects.toThrow('Немає зв’язку')
  })

  it('asks to sign in when the session has ended', async () => {
    const onAuth = vi.fn()
    window.addEventListener('auth-required', onAuth, { once: true })
    answer(401, '{"error":"x"}')
    await expect(apiPost('/x')).rejects.toThrow()
    expect(onAuth).toHaveBeenCalled()
  })
})
