import { confirmIdentity } from './auth'
import { apiGet, apiPost } from './client'

const BASE = '/api/qbittorrent/torrents'

export const fetchTorrents = async () => (await apiGet(BASE)).torrents
export const fetchTorrentPeers = async (hash) => (await apiGet(`${BASE}/${hash}/peers`)).peers
export const pauseTorrents = (hashes) => apiPost(`${BASE}/pause`, { hashes })
export const resumeTorrents = (hashes) => apiPost(`${BASE}/resume`, { hashes })

export async function deleteTorrents(hashes, deleteFiles) {
  await confirmIdentity()
  await apiPost(`${BASE}/delete`, { hashes, deleteFiles })
}
