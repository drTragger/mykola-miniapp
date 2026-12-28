import { confirmIdentity } from './auth'
import { apiGet, apiPost } from './client'

export const fetchProcesses = (params) => apiGet(`/api/processes?${new URLSearchParams(params)}`)

export async function sendProcessAction(pid, action) {
  await confirmIdentity()
  await apiPost(`/api/processes/${pid}/action`, { action })
}
