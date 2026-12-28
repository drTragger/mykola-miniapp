// Push only: the dashboard shows live data, so nothing is cached for offline use.
self.addEventListener('install', () => self.skipWaiting())
self.addEventListener('activate', (event) => event.waitUntil(self.clients.claim()))

self.addEventListener('push', (event) => {
  let data = {}
  try {
    data = event.data?.json() ?? {}
  } catch {
    // iOS revokes push permission if a push shows nothing, so always fall through.
  }
  // Let an open app refresh its list right away.
  event.waitUntil(
    self.clients
      .matchAll({ type: 'window' })
      .then((clients) => clients.forEach((client) => client.postMessage({ type: 'notifications-changed' })))
  )
  event.waitUntil(
    self.registration.showNotification(data.title || 'Mykola Hub', {
      body: data.body || '',
      icon: '/icon-192.png',
      tag: data.tag,
      data: { url: data.url || '/' }
    })
  )
})

self.addEventListener('notificationclick', (event) => {
  event.notification.close()
  const url = event.notification.data?.url || '/'

  event.waitUntil(
    (async () => {
      const [client] = await self.clients.matchAll({ type: 'window' })
      if (!client) return self.clients.openWindow(url)
      client.postMessage({ type: 'open', url })
      return client.focus()
    })()
  )
})
