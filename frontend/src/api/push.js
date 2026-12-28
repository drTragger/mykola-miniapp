import { apiGet, apiPost } from './client'
import { fromBase64Url } from '../utils/base64url'

export const pushSupported = () =>
  'serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window

export async function getSubscription() {
  const registration = await navigator.serviceWorker.getRegistration()
  return (await registration?.pushManager.getSubscription()) ?? null
}

export async function enablePush() {
  // Must come first: iOS only shows the prompt directly after a tap.
  if ((await Notification.requestPermission()) !== 'granted') {
    throw new Error('Сповіщення заборонено. Дозволь їх у налаштуваннях телефону.')
  }
  const { key } = await apiGet('/api/push/key')
  const registration = await navigator.serviceWorker.ready
  const subscription = await registration.pushManager.subscribe({
    userVisibleOnly: true,
    applicationServerKey: fromBase64Url(key)
  })
  await apiPost('/api/push/subscribe', subscription.toJSON())
}

export async function disablePush() {
  const subscription = await getSubscription()
  if (!subscription) return
  await apiPost('/api/push/unsubscribe', { endpoint: subscription.endpoint })
  await subscription.unsubscribe()
}

export const testPush = () => apiPost('/api/push/test', {})
