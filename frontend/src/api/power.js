import { apiPost } from './client'

export async function sendPowerAction(action) {
  const data = await apiPost('/api/power', { action })

  if (!data.ok) {
    throw new Error(data.error || 'Power request failed')
  }

  return data
}
