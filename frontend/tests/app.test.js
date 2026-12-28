import { afterEach, expect, it, vi } from 'vitest'
import PrimeVue from 'primevue/config'
import { createApp } from 'vue'
import App from '../src/App.vue'

afterEach(() => vi.unstubAllGlobals())

// Without data every view still opens and says what is wrong.
it('switches between all tabs and back', async () => {
  vi.stubGlobal('fetch', async () => new Response('{"error":"сервер відпочиває"}', { status: 500 }))
  vi.stubGlobal('scrollTo', () => {})
  vi.stubGlobal(
    'IntersectionObserver',
    class {
      observe() {}
      disconnect() {}
    }
  )
  vi.spyOn(console, 'error').mockImplementation(() => {})
  const onError = vi.fn()

  const root = document.createElement('div')
  const app = createApp(App).use(PrimeVue)
  app.config.errorHandler = onError
  app.mount(root)

  const open = (label) =>
    [...root.querySelectorAll('nav button')].find((b) => b.textContent === label).click()
  const landmarks = [
    ['UPS', 'сервер відпочиває'],
    ['Торенти', 'Сортування'],
    ['Процеси', 'Аптайм'],
    ['Система', 'Керування живленням'],
    ['Огляд', 'Температура'],
    ['Торенти', 'Сортування']
  ]
  for (const [label, text] of landmarks) {
    open(label)
    await vi.waitFor(
      () => expect(root.querySelector('section:last-of-type').textContent).toContain(text),
      5000
    )
  }
  root.querySelector('header button').click()
  await vi.waitFor(() => expect(root.textContent).toContain('Не вдалося завантажити сповіщення'))
  expect(onError).not.toHaveBeenCalled()
  app.unmount()
})
