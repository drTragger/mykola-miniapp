import Aura from '@primeuix/themes/aura'
import PrimeVue from 'primevue/config'
import { createApp } from 'vue'
import 'primeicons/primeicons.css'
import './index.css'
import Root from './Root.vue'

// After an update an open page still asks for the previous build's files.
window.addEventListener('vite:preloadError', () => location.reload())

createApp(Root)
  .use(PrimeVue, {
    ripple: true,
    // <html> always has this class: the design exists only in dark.
    theme: { preset: Aura, options: { darkModeSelector: '.dark' } }
  })
  .mount('#app')

if ('serviceWorker' in navigator && import.meta.env.PROD) {
  navigator.serviceWorker.register('/sw.js').catch(console.error)
}
