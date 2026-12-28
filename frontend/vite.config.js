import { resolve } from 'node:path'
import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  plugins: [vue()],
  build: {
    outDir: resolve(import.meta.dirname, '../internal/web/dist'),
    emptyOutDir: true
  },
  server: {
    // Keep it on this machine: the server trusts local requests when allow_dev_bypass is on.
    host: '127.0.0.1',
    port: 5173,
    proxy: { '/api': process.env.API_URL ?? 'http://127.0.0.1:8090' }
  },
  test: { environment: 'jsdom' }
})
