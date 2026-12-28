import { apiGet } from './client'

const DAY_OF_POINTS = 288

export const fetchMetrics = () => apiGet('/api/metrics')
export const fetchUps = () => apiGet('/api/ups')
export const fetchUpsBattery = () => apiGet('/api/ups/battery')
export const fetchSystem = () => apiGet('/api/system')
export const fetchVpnSummary = () => apiGet('/api/vpn/summary')

const history = async (name) => (await apiGet(`/api/${name}/history?limit=${DAY_OF_POINTS}`)).points
export const fetchMetricsHistory = () => history('metrics')
export const fetchUpsHistory = () => history('ups')
