import { confirmIdentity } from './auth'
import { apiPost } from './client'

export async function sendPowerAction(action) {
  await confirmIdentity()
  await apiPost('/api/power', { action })
}
